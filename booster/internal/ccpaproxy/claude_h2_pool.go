package ccpaproxy

import (
	"context"
	"crypto/tls"
	"fmt"
	"math"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

const MaxWarmPoolSize = 16

// H2PoolSummary exposes warm-pool telemetry matching BypassQuota v4.3.
type H2PoolSummary struct {
	MaxIdle               int     `json:"maxIdle"`
	ReadyCount            int     `json:"readyCount"`
	WarmingCount          int     `json:"warmingCount"`
	HitsTotal             uint64  `json:"hitsTotal"`
	MissesTotal           uint64  `json:"missesTotal"`
	HitPct                float64 `json:"hitPct"`
	WarmedTotal           uint64  `json:"warmedTotal"`
	EvictedTotal          uint64  `json:"evictedTotal"`
	WarmErrorsTotal       uint64  `json:"warmErrorsTotal"`
	ZeroLingerResetsTotal uint64  `json:"zeroLingerResetsTotal"`
	HandshakeMsSavedTotal int64   `json:"handshakeMsSavedTotal"`
	LastHandshakeMs       int64   `json:"lastHandshakeMs"`
}

// DedicatedH2Session owns an isolated single-connection `*http.Transport` + underlying socket so
// cancelling an HTTP/2 stream (`RST_STREAM(CANCEL=0x8)`) and destroying the socket 15ms later
// NEVER impacts concurrent `/swarm`, `/boost`, or `/teamwork` streams.
type DedicatedH2Session struct {
	Client           *http.Client
	Transport        *http.Transport
	FromPool         bool
	HandshakeMs      int64
	HandshakeMsSaved int64
	createdAt        time.Time

	connMu   sync.Mutex
	tcpConns []*net.TCPConn
	rawConns []net.Conn
	closed   bool
}

// Destroy closes the dedicated HTTP/2 transport and any underlying TCP/TLS connections immediately.
func (s *DedicatedH2Session) Destroy() {
	_ = s.DestroyWithReset(false)
}

// DestroyWithReset tears down the dedicated HTTP/2 session; when zeroLinger is true, it sets SO_LINGER=0
// on tracked TCP sockets before closing so the OS kernel emits an immediate TCP RST with zero TLS/TCP flush delay.
func (s *DedicatedH2Session) DestroyWithReset(zeroLinger bool) int {
	if s == nil {
		return 0
	}
	s.connMu.Lock()
	if s.closed {
		s.connMu.Unlock()
		return 0
	}
	s.closed = true
	tcps := s.tcpConns
	s.tcpConns = nil
	conns := s.rawConns
	s.rawConns = nil
	s.connMu.Unlock()

	resets := 0
	if zeroLinger {
		for _, tc := range tcps {
			_ = tc.SetLinger(0)
			_ = tc.Close()
			resets++
		}
	}
	if s.Transport != nil {
		s.Transport.CloseIdleConnections()
	}
	for _, c := range conns {
		if zeroLinger {
			if tc, ok := c.(*net.TCPConn); ok {
				_ = tc.SetLinger(0)
			}
		}
		_ = c.Close()
	}
	if !zeroLinger {
		for _, tc := range tcps {
			_ = tc.Close()
		}
	}
	return resets
}

func (s *DedicatedH2Session) isAlive(maxAge time.Duration) bool {
	if s == nil || s.Client == nil || s.Transport == nil {
		return false
	}
	s.connMu.Lock()
	closed := s.closed
	s.connMu.Unlock()
	if closed {
		return false
	}
	if maxAge > 0 && time.Since(s.createdAt) >= maxAge {
		return false
	}
	return true
}

// H2WarmPoolOptions configures `H2WarmPool`.
type H2WarmPoolOptions struct {
	UpstreamURL        string
	InsecureSkipVerify bool
	ConnectTimeout     time.Duration
	MaxIdle            int
	MaxAge             time.Duration
	PrewarmOnStart     bool
}

// H2WarmPool maintains pre-warmed TLS+ALPN(`h2`) dedicated sessions for 0ms Claude stream acquisition.
type H2WarmPool struct {
	upstreamURL        string
	scheme             string
	hostPort           string
	serverName         string
	insecureSkipVerify bool
	connectTimeout     time.Duration
	maxAge             time.Duration

	mu               sync.Mutex
	maxIdle          int
	idle             []*DedicatedH2Session
	warming          int
	closed           bool
	backoffUntil     time.Time
	consecFailures   int
	hitsTotal        uint64
	missesTotal      uint64
	warmedTotal           uint64
	evictedTotal          uint64
	warmErrorsTotal       uint64
	zeroLingerResetsTotal uint64
	handshakeSavedMs      int64
	lastHandshakeMs  int64

	stopCh chan struct{}
}

// NewH2WarmPool constructs an HTTP/2 pre-warmed session pool targeting `UpstreamURL`.
func NewH2WarmPool(opts H2WarmPoolOptions) *H2WarmPool {
	rawURL := strings.TrimSpace(opts.UpstreamURL)
	if rawURL == "" {
		rawURL = DefaultUpstreamBaseURL
	}
	u, err := url.Parse(rawURL)
	scheme := "https"
	hostPort := "daily-cloudcode-pa.googleapis.com:443"
	serverName := "daily-cloudcode-pa.googleapis.com"
	if err == nil && u != nil && u.Host != "" {
		scheme = strings.ToLower(u.Scheme)
		serverName = u.Hostname()
		port := u.Port()
		if port == "" {
			if scheme == "http" {
				port = "80"
			} else {
				port = "443"
			}
		}
		hostPort = net.JoinHostPort(serverName, port)
	}
	connTimeout := opts.ConnectTimeout
	if connTimeout <= 0 {
		connTimeout = 15 * time.Second
	}
	maxAge := opts.MaxAge
	if maxAge < 15*time.Second {
		maxAge = 90 * time.Second
	}
	maxIdle := opts.MaxIdle
	if maxIdle < 0 {
		maxIdle = 0
	}
	if maxIdle > MaxWarmPoolSize {
		maxIdle = MaxWarmPoolSize
	}

	p := &H2WarmPool{
		upstreamURL:        strings.TrimRight(rawURL, "/"),
		scheme:             scheme,
		hostPort:           hostPort,
		serverName:         serverName,
		insecureSkipVerify: opts.InsecureSkipVerify,
		connectTimeout:     connTimeout,
		maxAge:             maxAge,
		maxIdle:            maxIdle,
		stopCh:             make(chan struct{}),
	}
	if opts.PrewarmOnStart && maxIdle > 0 {
		p.Start()
	}
	return p
}

// Start launches background pool maintenance and speculative pre-warming.
func (p *H2WarmPool) Start() {
	if p == nil {
		return
	}
	p.mu.Lock()
	if p.closed || p.maxIdle <= 0 {
		p.mu.Unlock()
		return
	}
	p.mu.Unlock()
	p.replenish()
}

// SetMaxIdle updates the warm pool size at runtime and trims or replenishes idle connections.
func (p *H2WarmPool) SetMaxIdle(n int) {
	if p == nil {
		return
	}
	if n < 0 {
		n = 0
	}
	if n > MaxWarmPoolSize {
		n = MaxWarmPoolSize
	}
	var toDestroy []*DedicatedH2Session
	p.mu.Lock()
	p.maxIdle = n
	for len(p.idle) > p.maxIdle {
		s := p.idle[0]
		p.idle = p.idle[1:]
		p.evictedTotal++
		toDestroy = append(toDestroy, s)
	}
	closed := p.closed
	p.mu.Unlock()
	for _, s := range toDestroy {
		s.Destroy()
	}
	if !closed && n > 0 {
		p.replenish()
	}
}

func (p *H2WarmPool) buildDedicatedSession(prewarmHandshake bool) (*DedicatedH2Session, error) {
	started := time.Now()
	sess := &DedicatedH2Session{
		createdAt: started,
	}

	dialer := &net.Dialer{
		Timeout:   p.connectTimeout,
		KeepAlive: 15 * time.Second,
	}

	var preDialedTLS *tls.Conn
	var preDialedMu sync.Mutex

	if prewarmHandshake && p.scheme == "https" {
		ctx, cancel := context.WithTimeout(context.Background(), p.connectTimeout)
		rawConn, err := dialer.DialContext(ctx, "tcp", p.hostPort)
		cancel()
		if err != nil {
			return nil, err
		}
		if tc, ok := rawConn.(*net.TCPConn); ok {
			_ = tc.SetNoDelay(true)
			_ = tc.SetKeepAlive(true)
			_ = tc.SetKeepAlivePeriod(15 * time.Second)
			sess.connMu.Lock()
			sess.tcpConns = append(sess.tcpConns, tc)
			sess.connMu.Unlock()
		}
		tlsCfg := &tls.Config{
			ServerName:         p.serverName,
			NextProtos:         []string{"h2", "http/1.1"},
			InsecureSkipVerify: p.insecureSkipVerify,
		}
		tlsConn := tls.Client(rawConn, tlsCfg)
		hCtx, hCancel := context.WithTimeout(context.Background(), p.connectTimeout)
		hErr := tlsConn.HandshakeContext(hCtx)
		hCancel()
		if hErr != nil {
			_ = rawConn.Close()
			return nil, hErr
		}
		sess.connMu.Lock()
		sess.rawConns = append(sess.rawConns, tlsConn)
		sess.connMu.Unlock()
		preDialedTLS = tlsConn
	}

	tr := &http.Transport{
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          1,
		MaxIdleConnsPerHost:   1,
		IdleConnTimeout:       120 * time.Second,
		ResponseHeaderTimeout: DefaultResponseHeaderTimeout,
		DisableCompression:    true,
		TLSClientConfig: &tls.Config{
			ServerName:         p.serverName,
			InsecureSkipVerify: p.insecureSkipVerify,
		},
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			c, err := dialer.DialContext(ctx, network, addr)
			if err != nil {
				return nil, err
			}
			if tc, ok := c.(*net.TCPConn); ok {
				_ = tc.SetNoDelay(true)
				_ = tc.SetKeepAlive(true)
				_ = tc.SetKeepAlivePeriod(15 * time.Second)
			}
			sess.connMu.Lock()
			if tc, ok := c.(*net.TCPConn); ok {
				sess.tcpConns = append(sess.tcpConns, tc)
			}
			sess.rawConns = append(sess.rawConns, c)
			sess.connMu.Unlock()
			return c, nil
		},
	}

	if preDialedTLS != nil {
		// If TLS negotiated HTTP/2 ("h2"), Go's http.Transport requires `DialTLSContext` ONLY when HTTP2 transport is wired,
		// OR we can wire `golang.org/x/net/http2` via stdlib `ForceAttemptHTTP2`! Note: in Go stdlib `net/http`, setting a
		// non-nil `DialTLSContext` disables the built-in `h2` bundle unless `HTTP2` / `TLSNextProto` is configured by stdlib!
		// Let's check: when `preDialedTLS.ConnectionState().NegotiatedProtocol == "h2"`, how does stdlib `http.Transport` use it?
		// Wait: in Go 1.25 stdlib `net/http/transport.go`, `ForceAttemptHTTP2: true` configures `h2Transport` EVEN WHEN `DialTLSContext` is set,
		// AND `h2Transport.dialTLSWithContext` invokes `t1.DialTLSContext` and verifies `tc.ConnectionState().NegotiatedProtocol == "h2"`!
		tr.DialTLSContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			preDialedMu.Lock()
			conn := preDialedTLS
			preDialedTLS = nil
			preDialedMu.Unlock()
			if conn != nil {
				return conn, nil
			}
			rawC, err := dialer.DialContext(ctx, network, addr)
			if err != nil {
				return nil, err
			}
			if tc, ok := rawC.(*net.TCPConn); ok {
				_ = tc.SetNoDelay(true)
				_ = tc.SetKeepAlive(true)
				_ = tc.SetKeepAlivePeriod(15 * time.Second)
				sess.connMu.Lock()
				sess.tcpConns = append(sess.tcpConns, tc)
				sess.connMu.Unlock()
			}
			tlsC := tls.Client(rawC, &tls.Config{
				ServerName:         p.serverName,
				NextProtos:         []string{"h2", "http/1.1"},
				InsecureSkipVerify: p.insecureSkipVerify,
			})
			if err := tlsC.HandshakeContext(ctx); err != nil {
				_ = rawC.Close()
				return nil, err
			}
			sess.connMu.Lock()
			sess.rawConns = append(sess.rawConns, tlsC)
			sess.connMu.Unlock()
			return tlsC, nil
		}
	}

	sess.Transport = tr
	sess.Client = &http.Client{
		Transport: tr,
		Timeout:   0,
	}
	sess.HandshakeMs = time.Since(started).Milliseconds()
	return sess, nil
}

func (p *H2WarmPool) replenish() {
	if p == nil {
		return
	}
	p.mu.Lock()
	if p.closed || p.maxIdle <= 0 || time.Now().Before(p.backoffUntil) {
		p.mu.Unlock()
		return
	}
	toSpawn := 0
	for len(p.idle)+p.warming < p.maxIdle {
		p.warming++
		toSpawn++
	}
	p.mu.Unlock()

	for i := 0; i < toSpawn; i++ {
		go p.warmOne()
	}
}

func (p *H2WarmPool) warmOne() {
	defer func() {
		p.mu.Lock()
		if p.warming > 0 {
			p.warming--
		}
		p.mu.Unlock()
	}()

	sess, err := p.buildDedicatedSession(true)
	p.mu.Lock()
	if err != nil {
		p.warmErrorsTotal++
		p.consecFailures++
		exp := p.consecFailures
		if exp > 5 {
			exp = 5
		}
		backoff := time.Duration(math.Pow(2, float64(exp))) * time.Second
		if backoff > 30*time.Second {
			backoff = 30 * time.Second
		}
		p.backoffUntil = time.Now().Add(backoff)
		p.mu.Unlock()
		return
	}
	if p.closed || len(p.idle) >= p.maxIdle {
		p.mu.Unlock()
		sess.Destroy()
		return
	}
	p.consecFailures = 0
	p.backoffUntil = time.Time{}
	p.warmedTotal++
	p.lastHandshakeMs = sess.HandshakeMs
	p.idle = append(p.idle, sess)
	p.mu.Unlock()
}

// Acquire pops a pre-warmed dedicated HTTP/2 session in <1ms (or dials a fresh dedicated session on pool miss) and triggers async replenishment.
func (p *H2WarmPool) Acquire() (*DedicatedH2Session, error) {
	if p == nil {
		return nil, fmt.Errorf("nil H2WarmPool")
	}
	for {
		p.mu.Lock()
		if len(p.idle) == 0 {
			p.missesTotal++
			maxIdle := p.maxIdle
			closed := p.closed
			p.mu.Unlock()

			sess, err := p.buildDedicatedSession(p.scheme == "https")
			if err != nil {
				return nil, err
			}
			p.mu.Lock()
			p.lastHandshakeMs = sess.HandshakeMs
			p.mu.Unlock()
			if !closed && maxIdle > 0 {
				go p.replenish()
			}
			sess.FromPool = false
			sess.HandshakeMsSaved = 0
			return sess, nil
		}

		idx := len(p.idle) - 1
		sess := p.idle[idx]
		p.idle = p.idle[:idx]
		if !sess.isAlive(p.maxAge) {
			p.evictedTotal++
			p.mu.Unlock()
			sess.Destroy()
			continue
		}
		p.hitsTotal++
		saved := sess.HandshakeMs
		if saved <= 0 {
			saved = p.lastHandshakeMs
		}
		p.handshakeSavedMs += saved
		maxIdle := p.maxIdle
		closed := p.closed
		p.mu.Unlock()

		if !closed && maxIdle > 0 {
			go p.replenish()
		}
		sess.FromPool = true
		sess.HandshakeMsSaved = saved
		return sess, nil
	}
}

// Release returns an unused clean session (e.g. when a pre-stream non-cut check finished cleanly) or destroys it if full/expired.
func (p *H2WarmPool) Release(sess *DedicatedH2Session, hardDestroy bool) {
	if sess == nil {
		return
	}
	if hardDestroy {
		resets := sess.DestroyWithReset(true)
		if p != nil && resets > 0 {
			p.mu.Lock()
			p.zeroLingerResetsTotal += uint64(resets)
			p.mu.Unlock()
		}
		return
	}
	if p == nil || !sess.isAlive(p.maxAge) {
		sess.Destroy()
		return
	}
	p.mu.Lock()
	if p.closed || len(p.idle) >= p.maxIdle {
		p.mu.Unlock()
		sess.Destroy()
		return
	}
	p.idle = append(p.idle, sess)
	p.mu.Unlock()
}

// Summary returns live warm-pool counters and hit rate.
func (p *H2WarmPool) Summary() H2PoolSummary {
	if p == nil {
		return H2PoolSummary{}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	ready := 0
	for _, s := range p.idle {
		if s.isAlive(p.maxAge) {
			ready++
		}
	}
	total := p.hitsTotal + p.missesTotal
	hitPct := 0.0
	if total > 0 {
		hitPct = math.Round((float64(p.hitsTotal)*1000.0)/float64(total)) / 10.0
	}
	return H2PoolSummary{
		MaxIdle:               p.maxIdle,
		ReadyCount:            ready,
		WarmingCount:          p.warming,
		HitsTotal:             p.hitsTotal,
		MissesTotal:           p.missesTotal,
		HitPct:                hitPct,
		WarmedTotal:           p.warmedTotal,
		EvictedTotal:          p.evictedTotal,
		WarmErrorsTotal:       p.warmErrorsTotal,
		ZeroLingerResetsTotal: p.zeroLingerResetsTotal,
		HandshakeMsSavedTotal: p.handshakeSavedMs,
		LastHandshakeMs:       p.lastHandshakeMs,
	}
}

// Close shuts down the warm pool and destroys all idle sessions.
func (p *H2WarmPool) Close() {
	if p == nil {
		return
	}
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.closed = true
	idle := p.idle
	p.idle = nil
	close(p.stopCh)
	p.mu.Unlock()
	for _, s := range idle {
		s.Destroy()
	}
}
