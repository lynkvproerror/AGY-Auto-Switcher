package browserscan

import (
	"bufio"
	"context"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type cdpResponse struct {
	ID     int64           `json:"id"`
	Result json.RawMessage `json:"result"`
	Error  *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

type cdpClient struct {
	addr    string
	wsPath  string
	conn    net.Conn
	reader  *bufio.Reader
	writeMu sync.Mutex
	pendMu  sync.Mutex
	pending map[int64]chan cdpResponse
	nextID  atomic.Int64
	closed  atomic.Bool
}

func isBlockedHostDebugPort(hostPort string) bool {
	trimmed := strings.TrimSpace(hostPort)
	if trimmed == "" {
		return false
	}
	port := trimmed
	if _, p, err := net.SplitHostPort(trimmed); err == nil {
		port = p
	} else if idx := strings.LastIndex(trimmed, ":"); idx >= 0 {
		port = trimmed[idx+1:]
	}
	return strings.TrimSpace(port) == "9222"
}

func dialCDPClient(ctx context.Context, hostPort string, wsPath string) (*cdpClient, error) {
	if isBlockedHostDebugPort(hostPort) {
		return nil, errors.New("refusing to dial reserved host browser DevTools port 9222")
	}
	var d net.Dialer
	conn, err := d.DialContext(ctx, "tcp", hostPort)
	if err != nil {
		return nil, err
	}

	var keyBytes [16]byte
	_, _ = rand.Read(keyBytes[:])
	secKey := base64.StdEncoding.EncodeToString(keyBytes[:])

	if dl, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(dl)
	} else {
		_ = conn.SetDeadline(time.Now().Add(25 * time.Second))
	}

	req := fmt.Sprintf(
		"GET %s HTTP/1.1\r\nHost: %s\r\nUpgrade: websocket\r\nConnection: Upgrade\r\nSec-WebSocket-Version: 13\r\nSec-WebSocket-Key: %s\r\n\r\n",
		wsPath, hostPort, secKey,
	)
	if _, err := conn.Write([]byte(req)); err != nil {
		_ = conn.Close()
		return nil, err
	}

	br := bufio.NewReaderSize(conn, 256*1024)
	statusLine, err := br.ReadString('\n')
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	if !strings.Contains(statusLine, "101") {
		_ = conn.Close()
		return nil, fmt.Errorf("CDP WebSocket handshake rejected: %s", strings.TrimSpace(statusLine))
	}

	sum := sha1.Sum([]byte(secKey + "258EAFA5-E914-47DA-95CA-C5AB0DC85B11"))
	wantAccept := base64.StdEncoding.EncodeToString(sum[:])
	gotAccept := ""
	for {
		line, hErr := br.ReadString('\n')
		if hErr != nil {
			_ = conn.Close()
			return nil, hErr
		}
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			break
		}
		if k, v, ok := strings.Cut(trimmed, ":"); ok && strings.EqualFold(strings.TrimSpace(k), "Sec-WebSocket-Accept") {
			gotAccept = strings.TrimSpace(v)
		}
	}
	if gotAccept != "" && gotAccept != wantAccept {
		_ = conn.Close()
		return nil, errors.New("CDP WebSocket Sec-WebSocket-Accept mismatch")
	}

	_ = conn.SetDeadline(time.Time{})
	c := &cdpClient{
		addr:    hostPort,
		wsPath:  wsPath,
		conn:    conn,
		reader:  br,
		pending: make(map[int64]chan cdpResponse),
	}
	go c.readLoop()
	return c, nil
}

func (c *cdpClient) isAlive() bool {
	return c != nil && !c.closed.Load()
}

func (c *cdpClient) close() {
	if c == nil || c.closed.Swap(true) {
		return
	}
	_ = c.conn.Close()
	c.pendMu.Lock()
	for id, ch := range c.pending {
		close(ch)
		delete(c.pending, id)
	}
	c.pendMu.Unlock()
}

func (c *cdpClient) readLoop() {
	defer c.close()
	var fragBuf []byte
	for {
		opcode, fin, payload, err := readServerWSFrame(c.reader)
		if err != nil {
			return
		}
		switch opcode {
		case 0x8: // Close
			return
		case 0x9: // Ping -> reply Pong
			_ = c.writeFrame(0xA, payload)
			continue
		case 0xA: // Pong
			continue
		case 0x1, 0x2:
			if fin && len(fragBuf) == 0 {
				c.dispatchMessage(payload)
			} else {
				fragBuf = append(fragBuf, payload...)
				if fin {
					c.dispatchMessage(fragBuf)
					fragBuf = nil
				}
			}
		case 0x0:
			fragBuf = append(fragBuf, payload...)
			if fin {
				c.dispatchMessage(fragBuf)
				fragBuf = nil
			}
		}
	}
}

func (c *cdpClient) dispatchMessage(raw []byte) {
	var resp cdpResponse
	if json.Unmarshal(raw, &resp) != nil || resp.ID == 0 {
		return
	}
	c.pendMu.Lock()
	ch, ok := c.pending[resp.ID]
	if ok {
		delete(c.pending, resp.ID)
	}
	c.pendMu.Unlock()
	if ok {
		ch <- resp
	}
}

func (c *cdpClient) writeFrame(opcode byte, payload []byte) error {
	c.writeMu.Lock()
	defer c.writeMu.Unlock()
	if c.closed.Load() {
		return errors.New("cdp connection closed")
	}

	var hdr []byte
	hdr = append(hdr, 0x80|(opcode&0x0F))
	n := len(payload)
	switch {
	case n < 126:
		hdr = append(hdr, 0x80|byte(n))
	case n <= 65535:
		hdr = append(hdr, 0x80|126, byte(n>>8), byte(n))
	default:
		hdr = append(hdr, 0x80|127, 0, 0, 0, 0, byte(n>>24), byte(n>>16), byte(n>>8), byte(n))
	}

	var mask [4]byte
	_, _ = rand.Read(mask[:])
	hdr = append(hdr, mask[:]...)

	masked := make([]byte, n)
	for i := range payload {
		masked[i] = payload[i] ^ mask[i%4]
	}

	_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	defer c.conn.SetWriteDeadline(time.Time{})
	if _, err := c.conn.Write(hdr); err != nil {
		return err
	}
	_, err := c.conn.Write(masked)
	return err
}

func (c *cdpClient) call(ctx context.Context, method string, sessionID string, params map[string]any, out any) error {
	if !c.isAlive() {
		return errors.New("cdp connection not active")
	}
	id := c.nextID.Add(1)
	reqObj := map[string]any{
		"id":     id,
		"method": method,
	}
	if sessionID != "" {
		reqObj["sessionId"] = sessionID
	}
	if params != nil {
		reqObj["params"] = params
	}
	raw, err := json.Marshal(reqObj)
	if err != nil {
		return err
	}

	ch := make(chan cdpResponse, 1)
	c.pendMu.Lock()
	c.pending[id] = ch
	c.pendMu.Unlock()

	if err := c.writeFrame(0x1, raw); err != nil {
		c.pendMu.Lock()
		delete(c.pending, id)
		c.pendMu.Unlock()
		c.close()
		return err
	}

	select {
	case <-ctx.Done():
		c.pendMu.Lock()
		delete(c.pending, id)
		c.pendMu.Unlock()
		return ctx.Err()
	case resp, ok := <-ch:
		if !ok {
			return errors.New("cdp connection closed while awaiting response")
		}
		if resp.Error != nil {
			return fmt.Errorf("cdp error (%d): %s", resp.Error.Code, resp.Error.Message)
		}
		if out != nil && len(resp.Result) > 0 {
			return json.Unmarshal(resp.Result, out)
		}
		return nil
	}
}

func readServerWSFrame(r *bufio.Reader) (opcode byte, fin bool, payload []byte, err error) {
	hdr := make([]byte, 2)
	if _, err = io.ReadFull(r, hdr); err != nil {
		return 0, false, nil, err
	}
	fin = (hdr[0] & 0x80) != 0
	opcode = hdr[0] & 0x0F
	masked := (hdr[1] & 0x80) != 0
	length := uint64(hdr[1] & 0x7F)
	switch length {
	case 126:
		ext := make([]byte, 2)
		if _, err = io.ReadFull(r, ext); err != nil {
			return 0, false, nil, err
		}
		length = uint64(binary.BigEndian.Uint16(ext))
	case 127:
		ext := make([]byte, 8)
		if _, err = io.ReadFull(r, ext); err != nil {
			return 0, false, nil, err
		}
		length = binary.BigEndian.Uint64(ext)
	}
	if length > 32*1024*1024 {
		return 0, false, nil, errors.New("cdp frame exceeds 32MiB safety limit")
	}
	var maskKey [4]byte
	if masked {
		if _, err = io.ReadFull(r, maskKey[:]); err != nil {
			return 0, false, nil, err
		}
	}
	payload = make([]byte, length)
	if _, err = io.ReadFull(r, payload); err != nil {
		return 0, false, nil, err
	}
	if masked {
		for i := range payload {
			payload[i] ^= maskKey[i%4]
		}
	}
	return opcode, fin, payload, nil
}
