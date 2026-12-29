package ccpaproxy

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

func isContextOverflowResponse(resp *http.Response) bool {
	if resp == nil {
		return false
	}
	if resp.StatusCode != http.StatusBadRequest && resp.StatusCode != http.StatusRequestEntityTooLarge {
		return false
	}
	sample, _ := peekResponseBody(resp, 16*1024)
	if len(sample) == 0 {
		return false
	}
	low := strings.ToLower(string(sample))
	return strings.Contains(low, "input token count exceeds") ||
		strings.Contains(low, "maximum number of tokens") ||
		strings.Contains(low, "prompt is too long") ||
		strings.Contains(low, "context_length_exceeded") ||
		strings.Contains(low, "too many tokens") ||
		strings.Contains(low, "exceeds the maximum context")
}

type turnMeta struct {
	raw      json.RawMessage
	role     string
	hasFC    bool
	hasFR    bool
	byteSize int
}

type atomicTurnGroup struct {
	turns    []turnMeta
	byteSize int
}

func inspectTurnMeta(raw json.RawMessage) turnMeta {
	var parsed struct {
		Role  string `json:"role"`
		Parts []struct {
			FunctionCall     json.RawMessage `json:"functionCall"`
			FunctionResponse json.RawMessage `json:"functionResponse"`
		} `json:"parts"`
	}
	role := "user"
	hasFC := false
	hasFR := false
	if json.Unmarshal(raw, &parsed) == nil {
		if strings.TrimSpace(parsed.Role) != "" {
			role = strings.TrimSpace(parsed.Role)
		}
		for _, pt := range parsed.Parts {
			if len(pt.FunctionCall) > 0 && string(bytes.TrimSpace(pt.FunctionCall)) != "null" {
				hasFC = true
			}
			if len(pt.FunctionResponse) > 0 && string(bytes.TrimSpace(pt.FunctionResponse)) != "null" {
				hasFR = true
			}
		}
	}
	return turnMeta{
		raw:      raw,
		role:     role,
		hasFC:    hasFC,
		hasFR:    hasFR,
		byteSize: len(raw),
	}
}

func groupAtomicRawTurns(rawContents []json.RawMessage) []atomicTurnGroup {
	metas := make([]turnMeta, len(rawContents))
	for i, r := range rawContents {
		metas[i] = inspectTurnMeta(r)
	}
	var groups []atomicTurnGroup
	for i := 0; i < len(metas); {
		grp := atomicTurnGroup{
			turns:    []turnMeta{metas[i]},
			byteSize: metas[i].byteSize,
		}
		if metas[i].role == "model" && metas[i].hasFC {
			for i+1 < len(metas) && metas[i+1].hasFR {
				i++
				grp.turns = append(grp.turns, metas[i])
				grp.byteSize += metas[i].byteSize
			}
		}
		groups = append(groups, grp)
		i++
	}
	return groups
}

func trimLongUTF8String(s string, maxChars int) (string, bool) {
	if len(s) <= maxChars || maxChars < 256 {
		return s, false
	}
	runes := []rune(s)
	if len(runes) <= maxChars {
		return s, false
	}
	headLen := (maxChars * 65) / 100
	tailLen := maxChars - headLen - 96
	if tailLen < 80 {
		tailLen = 80
	}
	if headLen+tailLen+32 >= len(runes) {
		return s, false
	}
	omitted := len(runes) - headLen - tailLen
	trimmed := fmt.Sprintf(
		"%s\n...[Booster Context Guard trimmed %d chars from historical turn]...\n%s",
		string(runes[:headLen]),
		omitted,
		string(runes[len(runes)-tailLen:]),
	)
	return trimmed, true
}

func marshalNoEscapeHTML(v any) ([]byte, error) {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return bytes.TrimRight(buf.Bytes(), "\r\n"), nil
}

func slimMiddleTurnRaw(tm turnMeta, maxPartChars int) turnMeta {
	if tm.byteSize <= maxPartChars+256 {
		return tm
	}
	var msgMap map[string]json.RawMessage
	if json.Unmarshal(tm.raw, &msgMap) != nil || msgMap == nil {
		return tm
	}
	rawParts, ok := msgMap["parts"]
	if !ok {
		return tm
	}
	var parts []map[string]json.RawMessage
	if json.Unmarshal(rawParts, &parts) != nil {
		return tm
	}
	changed := false
	for idx, pt := range parts {
		if pt == nil {
			continue
		}
		if _, isThought := pt["thought"]; isThought {
			continue
		}
		if _, isFC := pt["functionCall"]; isFC {
			continue
		}
		for _, inlineKey := range []string{"inlineData", "inline_data"} {
			if inlineRaw, hasInline := pt[inlineKey]; hasInline && len(inlineRaw) > maxPartChars {
				mimeType := "application/octet-stream"
				var inlineMeta struct {
					MimeType  string `json:"mimeType"`
					MimeType2 string `json:"mime_type"`
				}
				if json.Unmarshal(inlineRaw, &inlineMeta) == nil {
					if strings.TrimSpace(inlineMeta.MimeType) != "" {
						mimeType = strings.TrimSpace(inlineMeta.MimeType)
					} else if strings.TrimSpace(inlineMeta.MimeType2) != "" {
						mimeType = strings.TrimSpace(inlineMeta.MimeType2)
					}
				}
				placeholder := fmt.Sprintf("[Booster Context Guard omitted historical inline media (%s, %d bytes) to fit model context window.]", mimeType, len(inlineRaw))
				if enc, err := json.Marshal(placeholder); err == nil {
					parts[idx] = map[string]json.RawMessage{"text": enc}
					changed = true
				}
			}
		}
		if frRaw, hasFR := pt["functionResponse"]; hasFR && len(frRaw) > maxPartChars {
			var frMap map[string]json.RawMessage
			if json.Unmarshal(frRaw, &frMap) == nil && frMap != nil {
				if respRaw, hasResp := frMap["response"]; hasResp && len(respRaw) > maxPartChars {
					var respStr string
					if json.Unmarshal(respRaw, &respStr) == nil {
						if tr, okTr := trimLongUTF8String(respStr, maxPartChars); okTr {
							if enc, err := json.Marshal(tr); err == nil {
								frMap["response"] = enc
								if encFR, err2 := json.Marshal(frMap); err2 == nil {
									parts[idx]["functionResponse"] = encFR
									changed = true
								}
							}
						}
					} else {
						if tr, okTr := trimLongUTF8String(string(respRaw), maxPartChars); okTr {
							if encObj, err := json.Marshal(map[string]string{"output": tr}); err == nil {
								frMap["response"] = encObj
								if encFR, err2 := json.Marshal(frMap); err2 == nil {
									parts[idx]["functionResponse"] = encFR
									changed = true
								}
							}
						}
					}
				}
			}
			continue
		}
		if txtRaw, hasTxt := pt["text"]; hasTxt && len(txtRaw) > maxPartChars {
			var txtStr string
			if json.Unmarshal(txtRaw, &txtStr) == nil {
				if tr, okTr := trimLongUTF8String(txtStr, maxPartChars); okTr {
					if enc, err := json.Marshal(tr); err == nil {
						parts[idx]["text"] = enc
						changed = true
					}
				}
			}
		}
	}
	if !changed {
		return tm
	}
	encParts, err := marshalNoEscapeHTML(parts)
	if err != nil {
		return tm
	}
	msgMap["parts"] = encParts
	encMsg, err := marshalNoEscapeHTML(msgMap)
	if err != nil || len(encMsg) >= len(tm.raw) {
		return tm
	}
	tm.raw = encMsg
	tm.byteSize = len(encMsg)
	return tm
}

func makeRoleTextRawMessage(role string, text string) json.RawMessage {
	obj := struct {
		Role  string `json:"role"`
		Parts []struct {
			Text string `json:"text"`
		} `json:"parts"`
	}{
		Role: role,
		Parts: []struct {
			Text string `json:"text"`
		}{{Text: text}},
	}
	b, _ := marshalNoEscapeHTML(obj)
	return b
}

// CompactEnvelopeForContextOverflow compacts oversized middle turns of a plain or gzipped CCPA
// generation envelope when upstream rejects the request with HTTP 400 token-count exceeded.
// Keeps turn 0 and recent tail atomic turn groups byte-for-byte intact via json.RawMessage
// so thoughtSignature and functionCall <-> functionResponse pairings never break.
func CompactEnvelopeForContextOverflow(rawBody []byte, isGzip bool, ratio float64, aggressive bool) ([]byte, bool, bool) {
	if len(rawBody) == 0 {
		return rawBody, isGzip, false
	}
	plain := rawBody
	if isGzip {
		zr, err := gzip.NewReader(bytes.NewReader(rawBody))
		if err != nil {
			return rawBody, isGzip, false
		}
		dec, rErr := io.ReadAll(io.LimitReader(zr, maxBufferedRequestBytes))
		_ = zr.Close()
		if rErr != nil {
			return rawBody, isGzip, false
		}
		plain = dec
	}

	var top map[string]json.RawMessage
	if json.Unmarshal(plain, &top) != nil || top == nil {
		return rawBody, isGzip, false
	}

	hasNestedRequest := false
	reqMap := top
	if nestedRaw, ok := top["request"]; ok && len(bytes.TrimSpace(nestedRaw)) > 2 {
		var nested map[string]json.RawMessage
		if json.Unmarshal(nestedRaw, &nested) == nil && nested != nil {
			reqMap = nested
			hasNestedRequest = true
		}
	}

	contentsRaw, ok := reqMap["contents"]
	if !ok {
		return rawBody, isGzip, false
	}
	var rawContents []json.RawMessage
	if json.Unmarshal(contentsRaw, &rawContents) != nil || len(rawContents) < 4 {
		return rawBody, isGzip, false
	}

	groups := groupAtomicRawTurns(rawContents)
	if len(groups) <= 2 {
		return rawBody, isGzip, false
	}

	if ratio <= 0 || ratio >= 0.95 {
		ratio = 0.45
	}
	targetMaxBytes := int(float64(len(plain)) * ratio)
	if targetMaxBytes < 12_000 {
		targetMaxBytes = 12_000
	}

	keepTail := 5
	if aggressive {
		keepTail = 3
	}
	if keepTail >= len(groups) {
		keepTail = len(groups) - 1
	}
	if keepTail < 2 {
		keepTail = 2
		if keepTail >= len(groups) {
			keepTail = 1
		}
	}

	middleEnd := len(groups) - keepTail
	maxPartChars := 2400
	if aggressive {
		maxPartChars = 900
	}

	origContentsBytes := 0
	for _, g := range groups {
		origContentsBytes += g.byteSize
	}
	overheadBytes := len(plain) - origContentsBytes
	if overheadBytes < 0 {
		overheadBytes = 0
	}

	curContentsBytes := 0
	for gIdx := range groups {
		if gIdx >= 1 && gIdx < middleEnd {
			newSize := 0
			for tIdx := range groups[gIdx].turns {
				groups[gIdx].turns[tIdx] = slimMiddleTurnRaw(groups[gIdx].turns[tIdx], maxPartChars)
				newSize += groups[gIdx].turns[tIdx].byteSize
			}
			groups[gIdx].byteSize = newSize
		}
		curContentsBytes += groups[gIdx].byteSize
	}

	dropUntil := 1
	foldedMessages := 0
	for dropUntil < middleEnd && (overheadBytes+curContentsBytes+512) > targetMaxBytes {
		curContentsBytes -= groups[dropUntil].byteSize
		foldedMessages += len(groups[dropUntil].turns)
		dropUntil++
	}

	if (overheadBytes+curContentsBytes+512) > targetMaxBytes && len(groups) > 3 {
		safeSlimLimit := len(groups) - 2
		for gIdx := dropUntil; gIdx < safeSlimLimit && (overheadBytes+curContentsBytes+512) > targetMaxBytes; gIdx++ {
			before := groups[gIdx].byteSize
			newSize := 0
			for tIdx := range groups[gIdx].turns {
				groups[gIdx].turns[tIdx] = slimMiddleTurnRaw(groups[gIdx].turns[tIdx], 700)
				newSize += groups[gIdx].turns[tIdx].byteSize
			}
			groups[gIdx].byteSize = newSize
			curContentsBytes -= (before - newSize)
		}
	}

	// Emergency inline-media fallback: if historical tail turns (e.g. reading an MP3 or huge PNG right before /compact)
	// still exceed targetMaxBytes, slim oversized parts in all historical groups except the final user request group.
	if (overheadBytes+curContentsBytes+512) > targetMaxBytes && len(groups) >= 2 {
		tailLimit := len(groups) - 1
		for gIdx := dropUntil; gIdx < tailLimit && (overheadBytes+curContentsBytes+512) > targetMaxBytes; gIdx++ {
			before := groups[gIdx].byteSize
			newSize := 0
			for tIdx := range groups[gIdx].turns {
				groups[gIdx].turns[tIdx] = slimMiddleTurnRaw(groups[gIdx].turns[tIdx], 1200)
				newSize += groups[gIdx].turns[tIdx].byteSize
			}
			groups[gIdx].byteSize = newSize
			curContentsBytes -= (before - newSize)
		}
	}

	var rebuilt []json.RawMessage
	for _, tm := range groups[0].turns {
		rebuilt = append(rebuilt, tm.raw)
	}

	if dropUntil > 1 {
		prevRole := groups[0].turns[len(groups[0].turns)-1].role
		nextRole := groups[dropUntil].turns[0].role
		marker := fmt.Sprintf("[Booster Context Guard: compacted %d earlier messages to fit within model input token limit.]", foldedMessages)
		if prevRole == "user" && nextRole == "user" {
			rebuilt = append(rebuilt, makeRoleTextRawMessage("model", marker))
		} else if prevRole == "user" && nextRole == "model" {
			rebuilt = append(
				rebuilt,
				makeRoleTextRawMessage("model", "Acknowledged prior context."),
				makeRoleTextRawMessage("user", marker),
			)
		} else if prevRole == "model" && nextRole == "model" {
			rebuilt = append(rebuilt, makeRoleTextRawMessage("user", marker))
		} else {
			rebuilt = append(
				rebuilt,
				makeRoleTextRawMessage("user", marker),
				makeRoleTextRawMessage("model", "Acknowledged."),
			)
		}
	}

	for gIdx := dropUntil; gIdx < len(groups); gIdx++ {
		for _, tm := range groups[gIdx].turns {
			rebuilt = append(rebuilt, tm.raw)
		}
	}
	if len(rebuilt) > 0 && inspectTurnMeta(rebuilt[len(rebuilt)-1]).role == "model" {
		rebuilt = append(rebuilt, makeRoleTextRawMessage("user", "Continue with the current task."))
	}

	encContents, err := marshalNoEscapeHTML(rebuilt)
	if err != nil {
		return rawBody, isGzip, false
	}
	reqMap["contents"] = encContents
	if hasNestedRequest {
		encReq, err := marshalNoEscapeHTML(reqMap)
		if err != nil {
			return rawBody, isGzip, false
		}
		top["request"] = encReq
	}
	rewritten, err := marshalNoEscapeHTML(top)
	if err != nil || len(rewritten) >= len(plain) {
		return rawBody, isGzip, false
	}

	if !isGzip {
		return rewritten, false, true
	}
	var gzBuf bytes.Buffer
	zw := gzip.NewWriter(&gzBuf)
	if _, wErr := zw.Write(rewritten); wErr != nil {
		_ = zw.Close()
		return rewritten, false, true
	}
	if cErr := zw.Close(); cErr != nil {
		return rewritten, false, true
	}
	return gzBuf.Bytes(), true, true
}

// AutoCompactTriggerFloorTokens exceeds Antigravity language_server.exe's native ~512,000-token CheckpointConfig.ContextWindow
// so that whenever proxy-side context-overflow compaction rescues a turn, language_server.exe automatically triggers
// native <CONTEXT_SUMMARY> compaction before the next turn.
const AutoCompactTriggerFloorTokens = 550_000

// EstimateSavedBytesTokens converts UTF-8 code/text bytes stripped by lossless reread deduplication or overflow compaction
// into an estimated prompt token delta (~3.5 bytes/token across mixed Go/JSON/English/Vietnamese codebases).
func EstimateSavedBytesTokens(savedBytes int) int {
	if savedBytes <= 0 {
		return 0
	}
	return (savedBytes*2 + 6) / 7
}

func isBase64DataByte(b byte) bool {
	return (b >= 'A' && b <= 'Z') ||
		(b >= 'a' && b <= 'z') ||
		(b >= '0' && b <= '9') ||
		b == '+' || b == '/' || b == '=' || b == '-' || b == '_'
}

// EstimateEnvelopePromptTokens estimates the true uncompacted prompt token count of a CCPA JSON request envelope
// in O(N) without JSON unmarshaling allocations, charging long base64 inlineData blobs at realistic multimodal
// vision/audio token cost rather than inflating them as raw ASCII text.
func EstimateEnvelopePromptTokens(plainBody []byte) int {
	n := len(plainBody)
	if n == 0 {
		return 0
	}
	hasInline := bytes.Contains(plainBody, []byte(`"inlineData"`)) || bytes.Contains(plainBody, []byte(`"inline_data"`))
	asciiBytes := 0
	utf8MultiLead := 0
	mediaTokens := 0

	for i := 0; i < n; {
		if hasInline && plainBody[i] == '"' && i+2048 < n && isBase64DataByte(plainBody[i+1]) {
			j := i + 1
			for j < n && isBase64DataByte(plainBody[j]) {
				j++
			}
			runLen := j - (i + 1)
			if j < n && plainBody[j] == '"' && runLen >= 2048 {
				estMedia := 258 + runLen/16384
				if estMedia > 4096 {
					estMedia = 4096
				}
				mediaTokens += estMedia
				i = j + 1
				continue
			}
		}
		b := plainBody[i]
		if b < 0x80 {
			asciiBytes++
			i++
		} else if b >= 0xC0 {
			utf8MultiLead++
			if b < 0xE0 {
				i += 2
			} else if b < 0xF0 {
				i += 3
			} else {
				i += 4
			}
		} else {
			i++
		}
	}

	textTokens := (asciiBytes*2 + 6) / 7 + (utf8MultiLead*4 + 4) / 5
	tot := textTokens + mediaTokens
	if tot <= 0 && n > 0 {
		return 1
	}
	return tot
}
