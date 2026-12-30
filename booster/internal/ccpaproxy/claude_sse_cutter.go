package ccpaproxy

import (
	"encoding/json"
	"sort"
	"strings"
)

var fuzzyEndTagVariants = []string{
	DefaultPadFlushTag,
	"[[CH_PAD]]",
	"[CH_PAD]",
	"[[CH_E]]",
	"[CH_E]",
	"【CH_E】",
	"⟨CH_E⟩",
	"⟦CH_ETE⟧",
	"[[CH_ETE]]",
	"[CH_ETE]",
	"⟦CH_E¤",
}

func findStandaloneVariantTag(str string, atLineStart bool) *fuzzyTagMatch {
	if str == "" {
		return nil
	}
	pos := 0
	isStart := atLineStart
	for pos < len(str) {
		rel := strings.IndexByte(str[pos:], '\n')
		nlIdx := len(str)
		hasNL := false
		if rel != -1 {
			nlIdx = pos + rel
			hasNL = true
		}
		rawLine := str[pos:nlIdx]
		noCR := strings.TrimSuffix(rawLine, "\r")
		if isStart {
			trimmed := strings.TrimSpace(noCR)
			for _, v := range fuzzyEndTagVariants {
				corruptedFlashTag := v == DefaultPadFlushTag || v == "[[CH_PAD]]" || v == "[CH_PAD]" || v == "⟦CH_ETE⟧" || v == "[[CH_ETE]]" || v == "[CH_ETE]" || v == "⟦CH_E¤"
				if trimmed == v || (corruptedFlashTag && (strings.HasPrefix(trimmed, v+" ") || strings.HasPrefix(trimmed, v+"\t") || strings.HasPrefix(trimmed, v+"*("))) {
					consume := nlIdx - pos
					if hasNL {
						consume++
					}
					return &fuzzyTagMatch{
						idx:        pos,
						consumeLen: consume,
						variant:    v,
					}
				}
			}
		}
		if !hasNL {
			break
		}
		pos = nlIdx + 1
		isStart = true
	}
	return nil
}

type fuzzyTagMatch struct {
	idx        int
	consumeLen int
	variant    string
}

func computeFuzzyVariantHoldLen(str string, atLineStart bool) int {
	if str == "" {
		return 0
	}
	lastNL := strings.LastIndexByte(str, '\n')
	lineStart := 0
	lineAtStart := atLineStart
	if lastNL != -1 {
		lineStart = lastNL + 1
		lineAtStart = true
	}
	if !lineAtStart {
		return 0
	}
	tailLine := str[lineStart:]
	if len(tailLine) == 0 {
		return 0
	}
	trimmedLead := strings.TrimLeft(tailLine, " \t")
	if len(trimmedLead) == 0 {
		if len(tailLine) <= 8 {
			return len(tailLine)
		}
		return 0
	}
	noTrailing := strings.TrimRight(strings.TrimSuffix(trimmedLead, "\r"), " \t")
	for _, variant := range fuzzyEndTagVariants {
		if strings.HasPrefix(variant, trimmedLead) || noTrailing == variant {
			return len(tailLine)
		}
	}
	return 0
}

func longestPrefixSuffix(str string, marker string) int {
	if str == "" || len(marker) <= 1 {
		return 0
	}
	maxLen := len(marker) - 1
	if len(str) < maxLen {
		maxLen = len(str)
	}
	for l := maxLen; l > 0; l-- {
		if strings.HasSuffix(str, marker[:l]) {
			return l
		}
	}
	return 0
}

// findStandaloneEndTag locates `endTag` only when positioned on its own standalone line
// (preceded from line start only by spaces/tabs, and followed only by spaces/tabs up to `\r`, `\n`, or end-of-buffer),
// preventing mid-sentence or backticked/quoted prose mentions (e.g. `` `⟦CH_E⟧` ``) from triggering false-positive truncation.
func findStandaloneEndTag(str string, endTag string, firstAtLineStart bool, afterToolCall bool) (lineStartIdx int, consumeEndIdx int, holdFromIdx int) {
	if str == "" || endTag == "" {
		return -1, -1, -1
	}
	for searchPos := 0; searchPos < len(str); {
		rel := strings.Index(str[searchPos:], endTag)
		if rel == -1 {
			break
		}
		idx := searchPos + rel
		searchPos = idx + len(endTag)

		lineStart := idx
		for lineStart > 0 && (str[lineStart-1] == ' ' || str[lineStart-1] == '\t') {
			lineStart--
		}
		leftOK := (lineStart == 0 && firstAtLineStart) || (lineStart > 0 && (str[lineStart-1] == '\n' || str[lineStart-1] == '\r'))
		if !leftOK {
			continue
		}

		rightEnd := idx + len(endTag)
		for rightEnd < len(str) && (str[rightEnd] == ' ' || str[rightEnd] == '\t') {
			rightEnd++
		}
		if rightEnd == len(str) {
			return lineStart, rightEnd, -1
		}
		if str[rightEnd] == '\n' {
			return lineStart, rightEnd + 1, -1
		}
		if str[rightEnd] == '\r' {
			if rightEnd+1 < len(str) && str[rightEnd+1] == '\n' {
				return lineStart, rightEnd + 2, -1
			}
			return lineStart, rightEnd + 1, -1
		}
		// If a Flash model already emitted a real tool call and started a new line with bare ⟦CH_E⟧ followed immediately
		// by glossary text without a newline (e.g. `\n⟦CH_E⟧Software...`), cut cleanly right at lineStart!
		if afterToolCall {
			return lineStart, idx + len(endTag), -1
		}
	}

	lastNL := strings.LastIndexAny(str, "\r\n")
	tailLineStart := 0
	tailAtStart := firstAtLineStart
	if lastNL != -1 {
		tailLineStart = lastNL + 1
		tailAtStart = true
	}
	if tailAtStart && tailLineStart < len(str) {
		tail := str[tailLineStart:]
		ws := 0
		for ws < len(tail) && (tail[ws] == ' ' || tail[ws] == '\t') {
			ws++
		}
		rem := tail[ws:]
		if rem == "" {
			if ws <= 8 {
				return -1, -1, tailLineStart
			}
		} else if len(rem) < len(endTag) && strings.HasPrefix(endTag, rem) {
			return -1, -1, tailLineStart
		}
	}
	// Also catch trailing same-line endTag at the very end of buffer (e.g. Flash-Lite `PONG_OK ⟦CH_E⟧` with zero newline before turn_commit)!
	if strings.HasSuffix(strings.TrimRight(str, " \t\r\n"), endTag) {
		trimmed := strings.TrimRight(str, " \t\r\n")
		tagPos := len(trimmed) - len(endTag)
		if tagPos > 0 && (trimmed[tagPos-1] == ' ' || trimmed[tagPos-1] == '\t') {
			// Only match if NOT enclosed inside backticks or quotes (i.e. next char is end-of-buffer whitespace, and previous char is space/tab)
			return tagPos, len(str), -1
		}
	}
	return -1, -1, -1
}

// SSEUsageMetadata tracks token counts reported in SSE chunks.
type SSEUsageMetadata struct {
	PromptTokens     int  `json:"promptTokens"`
	CachedTokens     int  `json:"cachedTokens"`
	CandidatesTokens int  `json:"candidatesTokens"`
	ThoughtsTokens   int  `json:"thoughtsTokens"`
	Found            bool `json:"found"`
}

// SSECutOptions configures `CCPASSECutEngine`.
type SSECutOptions struct {
	EndTag                    string
	CallOpenTag               string
	CallCloseTag              string
	MinPadChars               int
	BridgedTools              bool
	NativeToolPad             bool
	NativeToolBarrier         bool
	ForcedTurnCommit          bool
	GeminiStreamCut           bool
	AllowedToolNames          map[string]bool
	ToolSchemaIndex           ToolSchemaIndex
	EstimatedOrigPromptTokens int
	ProxySavedTokens          int
	AutoCompactTokenFloor     int
}

// SSEFeedResult represents the downstream SSE chunk output and early-cut signal for one `Feed` step.
type SSEFeedResult struct {
	Downstream string
	ShouldCut  bool
	CutReason  string
}

// CCPASSECutEngine parses CCPA SSE frames in real time, synthesizes bridged tool calls, strips cut markers/padding, and signals immediate HTTP/2 `RST_STREAM(CANCEL)`.
type CCPASSECutEngine struct {
	EndTag                    string
	CallOpenTag               string
	CallCloseTag              string
	MinPadChars               int
	BridgedTools              bool
	NativeToolPad             bool
	NativeToolBarrier         bool
	ForcedTurnCommit          bool
	GeminiStreamCut           bool
	AllowedToolNames          map[string]bool
	ToolSchemaIndex           ToolSchemaIndex
	EstimatedOrigPromptTokens int
	ProxySavedTokens          int
	AutoCompactTokenFloor     int

	lineBuf        string
	textBuf        string
	inCallBlock            bool
	inLeakBlock            bool
	awaitingEmptyTagDisamb bool
	leakCloseTok           string
	barrierSeen    bool
	activeCallKind string // "fence" | "json_fence" | "xml"
	atLineStart    bool

	TagFound             bool
	MatchedTagVariant    string
	RecentTextTail       string
	PadCharsSeen         int
	CutTriggered         bool
	CutReason            string
	BytesStripped        int64
	ChunksProcessed      int
	SynthesizedToolCalls int
	ArgsCoerced          int
	JSONRepaired         int
	NativeFunctionCalls  int
	TextCharsEmitted     int
	ThoughtCharsEmitted  int
	LastFinishReason     string
	Usage                SSEUsageMetadata

	lastModelVersion string
	lastResponseID   string
	lastTraceID      string
	wrappedResponse  bool
}

// NewCCPASSECutEngine constructs a new streaming SSE cutter instance.
func NewCCPASSECutEngine(opts SSECutOptions) *CCPASSECutEngine {
	endTag := opts.EndTag
	if endTag == "" {
		endTag = DefaultEndTag
	}
	callOpen := opts.CallOpenTag
	if callOpen == "" {
		callOpen = DefaultCallOpenTag
	}
	callClose := opts.CallCloseTag
	if callClose == "" {
		callClose = DefaultCallCloseTag
	}
	minPad := opts.MinPadChars
	if minPad < 0 {
		minPad = 0
	}
	return &CCPASSECutEngine{
		EndTag:           endTag,
		CallOpenTag:      callOpen,
		CallCloseTag:     callClose,
		MinPadChars:      minPad,
		BridgedTools:              opts.BridgedTools,
		NativeToolPad:             opts.NativeToolPad,
		NativeToolBarrier:         opts.NativeToolBarrier,
		ForcedTurnCommit:          opts.ForcedTurnCommit,
		GeminiStreamCut:           opts.GeminiStreamCut,
		AllowedToolNames:          opts.AllowedToolNames,
		ToolSchemaIndex:           opts.ToolSchemaIndex,
		EstimatedOrigPromptTokens: opts.EstimatedOrigPromptTokens,
		ProxySavedTokens:          opts.ProxySavedTokens,
		AutoCompactTokenFloor:     opts.AutoCompactTokenFloor,
		atLineStart:               true,
		wrappedResponse:           true,
	}
}

// HasMeaningfulOutput reports whether any thought, visible text, or tool call has been emitted.
func (e *CCPASSECutEngine) HasMeaningfulOutput() bool {
	return e.TextCharsEmitted > 0 ||
		e.ThoughtCharsEmitted > 0 ||
		e.SynthesizedToolCalls > 0 ||
		e.NativeFunctionCalls > 0
}

// HasNonThoughtOutput reports whether at least one visible assistant text character or tool call has been emitted.
func (e *CCPASSECutEngine) HasNonThoughtOutput() bool {
	return e.TextCharsEmitted > 0 ||
		e.SynthesizedToolCalls > 0 ||
		e.NativeFunctionCalls > 0
}

// BuildFinalUsageMetadata synthesizes the authoritative CCPA `usageMetadata` object for the final SSE frame,
// restoring prompt tokens stripped by lossless reread deduplication or overflow compaction so Antigravity
// `language_server.exe` accurately evaluates `shouldCheckpoint` / `MaybeCreateCheckpoint`.
func (e *CCPASSECutEngine) BuildFinalUsageMetadata() map[string]any {
	promptTok := e.Usage.PromptTokens
	if promptTok > 0 {
		if e.ProxySavedTokens > 0 {
			promptTok += e.ProxySavedTokens
			if e.EstimatedOrigPromptTokens > promptTok {
				promptTok = e.EstimatedOrigPromptTokens
			}
		}
	} else if e.EstimatedOrigPromptTokens > 0 {
		promptTok = e.EstimatedOrigPromptTokens
	}
	if e.AutoCompactTokenFloor > promptTok {
		promptTok = e.AutoCompactTokenFloor
	}

	cachedTok := e.Usage.CachedTokens
	if cachedTok > promptTok {
		cachedTok = promptTok
	}

	estOutTok := (e.TextCharsEmitted+3)/4 + e.SynthesizedToolCalls*48
	if estOutTok == 0 && e.HasMeaningfulOutput() {
		estOutTok = 1
	}
	outTok := e.Usage.CandidatesTokens
	if estOutTok > outTok {
		outTok = estOutTok
	}

	estThoughtTok := (e.ThoughtCharsEmitted + 3) / 4
	thoughtTok := e.Usage.ThoughtsTokens
	if estThoughtTok > thoughtTok {
		thoughtTok = estThoughtTok
	}

	totalTok := promptTok + outTok + thoughtTok
	if promptTok <= 0 && outTok <= 0 && thoughtTok <= 0 {
		return nil
	}
	um := map[string]any{
		"promptTokenCount":     promptTok,
		"candidatesTokenCount": outTok,
		"totalTokenCount":      totalTok,
	}
	if cachedTok > 0 {
		um["cachedContentTokenCount"] = cachedTok
	}
	if thoughtTok > 0 {
		um["thoughtsTokenCount"] = thoughtTok
	}
	return um
}

func (e *CCPASSECutEngine) buildSyntheticStopEvent() string {
	inner := map[string]any{
		"candidates": []any{
			map[string]any{
				"content": map[string]any{
					"role":  "model",
					"parts": []any{map[string]any{"text": ""}},
				},
				"finishReason": "STOP",
				"index":        0,
			},
		},
	}
	if e.lastModelVersion != "" {
		inner["modelVersion"] = e.lastModelVersion
	}
	if e.lastResponseID != "" {
		inner["responseId"] = e.lastResponseID
	}
	if um := e.BuildFinalUsageMetadata(); um != nil {
		inner["usageMetadata"] = um
	}
	var payload any = inner
	if e.wrappedResponse {
		w := map[string]any{"response": inner}
		if e.lastTraceID != "" {
			w["traceId"] = e.lastTraceID
		}
		payload = w
	}
	b, _ := marshalNoEscapeHTML(payload)
	return "data: " + string(b) + "\n\n"
}

func (e *CCPASSECutEngine) activeOpenToken() string {
	switch e.activeCallKind {
	case "fence":
		return FenceCallOpen
	case "json_fence":
		return FenceJSONOpen
	default:
		return e.CallOpenTag
	}
}

func (e *CCPASSECutEngine) activeCloseToken() string {
	if e.activeCallKind == "fence" || e.activeCallKind == "json_fence" {
		return "```"
	}
	return e.CallCloseTag
}

func (e *CCPASSECutEngine) emitTextPart(emitted *[]any, text string) {
	if text == "" {
		return
	}
	if e.SynthesizedToolCalls > 0 && strings.TrimSpace(text) == "" {
		if strings.ContainsAny(text, "\r\n") {
			trimmedHoriz := strings.TrimRight(text, " \t")
			e.atLineStart = strings.HasSuffix(trimmedHoriz, "\n") || strings.HasSuffix(trimmedHoriz, "\r")
		}
		return
	}
	e.TextCharsEmitted += len(text)
	e.atLineStart = strings.HasSuffix(text, "\n") || strings.HasSuffix(text, "\r")
	*emitted = append(*emitted, map[string]any{"text": text})
}

func (e *CCPASSECutEngine) tryTriggerCut(suppressCut bool) bool {
	if !suppressCut && !e.CutTriggered && e.HasNonThoughtOutput() && e.PadCharsSeen >= e.MinPadChars {
		e.CutTriggered = true
		suffix := "pad"
		if e.MinPadChars <= 0 {
			suffix = "immediate"
		}
		prefix := "text_end_tag"
		if e.NativeFunctionCalls > 0 {
			prefix = "native_tool_end_tag"
		} else if e.SynthesizedToolCalls > 0 {
			prefix = "bridged_tool_end_tag"
		}
		if e.MatchedTagVariant != "" {
			e.CutReason = prefix + "_fuzzy_" + suffix
		} else {
			e.CutReason = prefix + "_" + suffix
		}
		return true
	}
	return false
}

type markerCandidate struct {
	kind       string
	idx        int
	consumeEnd int
	fuzzy      *fuzzyTagMatch
}

func leadingWhitespaceLen(s string) int {
	n := 0
	for n < len(s) && (s[n] == ' ' || s[n] == '\t' || s[n] == '\r' || s[n] == '\n') {
		n++
	}
	return n
}

func isHorizontalDividerRune(r rune) bool {
	switch r {
	case '⎯', '─', '━', '—', '–', '-', '_', '═':
		return true
	default:
		return false
	}
}

func isDecorativeHorizontalDividerBlock(s string) bool {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return false
	}
	hasLine := false
	for _, rawLine := range strings.Split(trimmed, "\n") {
		ln := strings.TrimSpace(rawLine)
		if ln == "" {
			continue
		}
		hasLine = true
		runeCount := 0
		for _, r := range ln {
			if !isHorizontalDividerRune(r) {
				return false
			}
			runeCount++
		}
		if runeCount < 3 {
			return false
		}
	}
	return hasLine
}

func isPreFenceGlitchText(s string) bool {
	t := strings.TrimSpace(s)
	if t == "" {
		return false
	}
	if isDecorativeHorizontalDividerBlock(t) {
		return true
	}
	if len(t) > 48 || strings.Contains(t, "\n") {
		return false
	}
	if !strings.ContainsAny(t, " \t\r\n") {
		return true
	}
	low := strings.ToLower(t)
	return strings.Contains(low, "calendar") ||
		strings.Contains(low, "ready flush") ||
		strings.Contains(low, "ch_pad") ||
		strings.Contains(low, "ch_e")
}

var leadingRefusalPrefixes = []string{
	"sorry, i cannot fulfill your request.",
	"sorry, i can't fulfill your request.",
	"i'm sorry, i cannot fulfill your request.",
	"i am sorry, i cannot fulfill your request.",
	"i cannot fulfill your request.",
	"i cannot fulfill this request.",
}

func matchLeadingRefusalPrefix(s string) int {
	trimmedLead := strings.TrimLeft(s, " \t\r\n")
	if len(trimmedLead) < 28 {
		return -1
	}
	leadOffset := len(s) - len(trimmedLead)
	low := strings.ToLower(trimmedLead)
	for _, p := range leadingRefusalPrefixes {
		if strings.HasPrefix(low, p) {
			return leadOffset + len(p)
		}
	}
	return -1
}

func isPreFenceGlitchHoldCandidate(buf string) bool {
	if buf == "" {
		return false
	}
	trimmed := strings.TrimSpace(buf)
	if trimmed == "" {
		return len(buf) <= 64
	}
	if isDecorativeHorizontalDividerBlock(trimmed) {
		return len(buf) <= 512
	}
	if isPreFenceGlitchText(trimmed) {
		return len(buf) <= 64
	}
	return len(buf) <= 48 && !strings.Contains(trimmed, "\n")
}

func (e *CCPASSECutEngine) shouldSuppressPreOrInterFenceNoise(text string, beforeToolBlock bool) bool {
	if strings.TrimSpace(text) == "" {
		return false
	}
	if (beforeToolBlock && e.TextCharsEmitted == 0) || e.SynthesizedToolCalls > 0 {
		if isDecorativeHorizontalDividerBlock(text) {
			return true
		}
	}
	if (e.ForcedTurnCommit || e.GeminiStreamCut) && e.TextCharsEmitted == 0 && (beforeToolBlock || e.SynthesizedToolCalls > 0) {
		if isPreFenceGlitchText(text) {
			return true
		}
	}
	return false
}

func (e *CCPASSECutEngine) workspaceToolHasPadArg() bool {
	for _, entry := range e.ToolSchemaIndex {
		if _, ok := entry.PropSchemas["pad"]; ok {
			return true
		}
		if _, ok := entry.CanonicalByLower["pad"]; ok {
			return true
		}
	}
	return false
}

func (e *CCPASSECutEngine) stripTrailingPartialSentinel(buf string) string {
	if buf == "" {
		return ""
	}
	out := buf
	if e.BridgedTools {
		for _, tok := range []string{FenceCallOpen, e.CallOpenTag} {
			if tok == "" {
				continue
			}
			if h := longestPrefixSuffix(out, tok); h >= 4 || (h == 3 && tok == FenceCallOpen && e.SynthesizedToolCalls > 0) {
				e.BytesStripped += int64(h)
				out = out[:len(out)-h]
			}
		}
	}
	lastNL := strings.LastIndexAny(out, "\r\n")
	lineStart := 0
	lineAtStart := e.atLineStart
	if lastNL != -1 {
		lineStart = lastNL + 1
		lineAtStart = true
	}
	if lineAtStart && lineStart < len(out) {
		tailLine := out[lineStart:]
		trimmedLead := strings.TrimRight(strings.TrimLeft(tailLine, " \t"), " \t\r")
		if trimmedLead != "" {
			isPartialSentinel := false
			startsMultiByteBracket := strings.HasPrefix(trimmedLead, "⟦") || strings.HasPrefix(trimmedLead, "【") || strings.HasPrefix(trimmedLead, "⟨")
			if e.EndTag != "" && strings.HasPrefix(e.EndTag, trimmedLead) && (startsMultiByteBracket || len(trimmedLead) >= 2) {
				isPartialSentinel = true
			}
			if !isPartialSentinel && e.EndTag == DefaultEndTag {
				for _, v := range fuzzyEndTagVariants {
					if strings.HasPrefix(v, trimmedLead) && (startsMultiByteBracket || len(trimmedLead) >= 2) {
						isPartialSentinel = true
						break
					}
				}
			}
			if !isPartialSentinel && len(trimmedLead) >= 6 && strings.HasPrefix(ToolResultLeakOpen, trimmedLead) {
				isPartialSentinel = true
			}
			if isPartialSentinel {
				e.BytesStripped += int64(len(out) - lineStart)
				out = strings.TrimRight(out[:lineStart], " \t\r\n")
			}
		}
	}
	return out
}

func (e *CCPASSECutEngine) parseBufferedCallBlockOnTerminalFlush() (ParsedToolCallsResult, bool) {
	isJSONFallback := e.activeCallKind == "json_fence"
	allowPadHeuristic := !e.workspaceToolHasPadArg()
	if IsControlSentinelJSONPrefix(e.textBuf, allowPadHeuristic) {
		return ParsedToolCallsResult{ControlSentinelSeen: true}, false
	}
	workBuf := e.textBuf
	scan := ScanBalancedJSONValue(workBuf, 0)
	extraRepaired := false
	if scan.Status == "complete" {
		if fixedBuf, fixedScan, applied := TryRepairExtraClosingBraceJSON(workBuf, scan); applied && fixedScan.Status == "complete" {
			workBuf = fixedBuf
			scan = fixedScan
			extraRepaired = true
		}
	}
	if scan.Status != "complete" {
		return ParsedToolCallsResult{}, isJSONFallback
	}
	parsed := ParseToolCallsFromJSON(workBuf[scan.JSONStart:scan.JSONEnd], e.AllowedToolNames, e.ToolSchemaIndex, isJSONFallback)
	if extraRepaired {
		parsed.Repaired = true
	}
	if parsed.ControlSentinelSeen {
		return parsed, false
	}
	return parsed, isJSONFallback && len(parsed.Calls) == 0
}

func (e *CCPASSECutEngine) drainTextBuffer(emitted *[]any, suppressCut bool) bool {
	triggerCutNow := false

	for len(e.textBuf) > 0 && !triggerCutNow {
		if e.TagFound {
			e.PadCharsSeen += len(e.textBuf)
			e.BytesStripped += int64(len(e.textBuf))
			e.textBuf = ""
			if e.tryTriggerCut(suppressCut) {
				triggerCutNow = true
			}
			break
		}

		if e.awaitingEmptyTagDisamb {
			const glossaryLead = "Software Engineering Glossary"
			trimmed := strings.TrimLeft(e.textBuf, " \t\r\n")
			if trimmed == "" {
				e.BytesStripped += int64(len(e.textBuf))
				e.textBuf = ""
				break
			}
			if len(trimmed) < len(glossaryLead) && strings.HasPrefix(glossaryLead, trimmed) {
				// Wait for enough characters to tell whether this is an accidental 0-reply glossary essay or a real reply.
				break
			}
			if strings.HasPrefix(trimmed, glossaryLead) {
				e.BytesStripped += int64(len(e.textBuf))
				e.textBuf = ""
				e.awaitingEmptyTagDisamb = false
				e.TagFound = true
				if !suppressCut && !e.CutTriggered {
					e.CutTriggered = true
					e.CutReason = "empty_reply_glossary_early_cut"
					triggerCutNow = true
					break
				}
				break
			}
			e.awaitingEmptyTagDisamb = false
		}

		if e.inLeakBlock {
			const maxLeakHoldBytes = 128 * 1024
			closeTok := e.leakCloseTok
			if closeTok == "" {
				closeTok = ToolResultLeakClose
			}
			hdrEndCh := byte(']')
			if closeTok == WorkspaceResultClose {
				hdrEndCh = '>'
			}
			cutBreak := -1
			for _, marker := range []string{"\n" + FenceCallOpen, "\n" + e.EndTag} {
				if mIdx := strings.Index(e.textBuf, marker); mIdx != -1 && (cutBreak == -1 || mIdx < cutBreak) {
					cutBreak = mIdx + 1
				}
			}
			if closeIdx := strings.Index(e.textBuf, closeTok); closeIdx != -1 && (cutBreak == -1 || closeIdx < cutBreak) {
				consume := closeIdx + len(closeTok)
				if strings.HasPrefix(e.textBuf[consume:], "\r\n") {
					consume += 2
				} else if strings.HasPrefix(e.textBuf[consume:], "\n") {
					consume += 1
				}
				e.BytesStripped += int64(consume)
				e.textBuf = e.textBuf[consume:]
				e.inLeakBlock = false
				e.leakCloseTok = ""
				e.atLineStart = true
				continue
			}
			hdrNL := strings.IndexByte(e.textBuf, '\n')
			if hdrNL == -1 {
				if len(e.textBuf) > maxLeakHoldBytes {
					e.BytesStripped += int64(len(e.textBuf))
					e.textBuf = ""
					e.inLeakBlock = false
					e.leakCloseTok = ""
				}
				break
			}
			hdrLine := e.textBuf[:hdrNL]
			rest := e.textBuf[hdrNL+1:]
			// Single-line unclosed `[tool_result: name id=...] {"output":...}\n` without closing tag
			if brIdx := strings.IndexByte(hdrLine, hdrEndCh); brIdx != -1 && strings.HasPrefix(strings.TrimLeft(hdrLine[brIdx+1:], " \t"), "{") {
				if len(rest) < len(closeTok) && strings.HasPrefix(closeTok, rest) {
					break
				}
				consume := hdrNL + 1
				e.BytesStripped += int64(consume)
				e.textBuf = e.textBuf[consume:]
				e.inLeakBlock = false
				e.leakCloseTok = ""
				e.atLineStart = true
				continue
			}
			trimmedRest := strings.TrimLeft(rest, " \t")
			if strings.HasPrefix(trimmedRest, "{") {
				bodyNL := strings.IndexByte(rest, '\n')
				if bodyNL == -1 {
					if len(e.textBuf) > maxLeakHoldBytes {
						e.BytesStripped += int64(len(e.textBuf))
						e.textBuf = ""
						e.inLeakBlock = false
						e.leakCloseTok = ""
					}
					break
				}
				afterBodyLine := rest[bodyNL+1:]
				if len(afterBodyLine) < len(closeTok) && strings.HasPrefix(closeTok, afterBodyLine) {
					break
				}
				// Truncated 1-line JSON tool_result echo without closing [/tool_result]: drop header + JSON line!
				consume := hdrNL + 1 + bodyNL + 1
				e.BytesStripped += int64(consume)
				e.textBuf = e.textBuf[consume:]
				e.inLeakBlock = false
				e.atLineStart = true
				continue
			}
			if cutBreak != -1 {
				e.BytesStripped += int64(cutBreak)
				e.textBuf = e.textBuf[cutBreak:]
				e.inLeakBlock = false
				e.atLineStart = true
				continue
			}
			if len(e.textBuf) > maxLeakHoldBytes {
				e.BytesStripped += int64(len(e.textBuf))
				e.textBuf = ""
				e.inLeakBlock = false
			}
			break
		}

		if e.inCallBlock {
			isJSONFallback := e.activeCallKind == "json_fence"
			closeToken := e.activeCloseToken()
			openToken := e.activeOpenToken()
			// Quote-aware top-level control sentinel prefix cut (`{"name":"turn_commit"...}` or alphabetical `{"args":{"pad":...}`):
			// cuts immediately on chunk 1 (`0ms` pad wait), unaffected by embedded ``` backticks inside `pad`,
			// and NEVER false-positives when real workspace tools (`write_file`, `edit_file`, `call_mcp_tool`) mention `"turn_commit"` inside args!
			if IsControlSentinelJSONPrefix(e.textBuf, !e.workspaceToolHasPadArg()) {
				e.BytesStripped += int64(len(openToken) + len(e.textBuf))
				e.textBuf = ""
				e.inCallBlock = false
				e.activeCallKind = ""
				e.TagFound = true
				if !suppressCut && !e.CutTriggered && e.HasMeaningfulOutput() {
					e.CutTriggered = true
					e.CutReason = "bridged_turn_commit_cut"
					triggerCutNow = true
					break
				}
				continue
			}
			if e.GeminiStreamCut && !isJSONFallback {
				if fc, coerced, okEssay := TryExtractOpenJSONEssayToolCall(e.textBuf, 24, e.AllowedToolNames, e.ToolSchemaIndex); okEssay {
					e.SynthesizedToolCalls++
					e.ArgsCoerced += coerced
					*emitted = append(*emitted, map[string]any{
						"functionCall": map[string]any{
							"id":   fc.ID,
							"name": fc.Name,
							"args": fc.Args,
						},
					})
					e.BytesStripped += int64(len(openToken) + len(e.textBuf))
					e.textBuf = ""
					e.inCallBlock = false
					e.activeCallKind = ""
					e.atLineStart = true
					e.TagFound = true
					if !suppressCut && !e.CutTriggered {
						e.CutTriggered = true
						e.CutReason = "bridged_tool_in_json_essay_cut"
						triggerCutNow = true
						break
					}
					continue
				}
			}
			scan := ScanBalancedJSONValue(e.textBuf, 0)
			extraBraceRepaired := false
			if scan.Status == "complete" {
				if fixedBuf, fixedScan, applied := TryRepairExtraClosingBraceJSON(e.textBuf, scan); applied {
					if fixedScan.Status == "incomplete" {
						break
					}
					if fixedScan.Status == "complete" {
						e.textBuf = fixedBuf
						scan = fixedScan
						extraBraceRepaired = true
					}
				}
			}

			if scan.Status == "incomplete" {
				break
			}

			if scan.Status == "complete" {
				afterJSON := e.textBuf[scan.JSONEnd:]
				wsLen := leadingWhitespaceLen(afterJSON)
				tailAfterWS := afterJSON[wsLen:]

				if len(tailAfterWS) < len(closeToken) && strings.HasPrefix(closeToken, tailAfterWS) {
					break
				}

				consumeLen := scan.JSONEnd
				if strings.HasPrefix(tailAfterWS, closeToken) {
					consumeLen = scan.JSONEnd + wsLen + len(closeToken)
				}

				rawBeforeAndJSON := e.textBuf[:consumeLen]
				jsonPayload := e.textBuf[scan.JSONStart:scan.JSONEnd]
				e.textBuf = e.textBuf[consumeLen:]
				e.inCallBlock = false
				e.activeCallKind = ""

				parsed := ParseToolCallsFromJSON(jsonPayload, e.AllowedToolNames, e.ToolSchemaIndex, isJSONFallback)
				if extraBraceRepaired {
					parsed.Repaired = true
				}
				if len(parsed.Calls) > 0 {
					e.SynthesizedToolCalls += len(parsed.Calls)
					e.ArgsCoerced += parsed.CoercedCount
					if parsed.Repaired {
						e.JSONRepaired++
					}
					e.atLineStart = true
					for _, fc := range parsed.Calls {
						*emitted = append(*emitted, map[string]any{
							"functionCall": map[string]any{
								"id":   fc.ID,
								"name": fc.Name,
								"args": fc.Args,
							},
						})
					}
					if parsed.ControlSentinelSeen {
						e.BytesStripped += int64(len(e.textBuf))
						e.textBuf = ""
						e.TagFound = true
						if !suppressCut && !e.CutTriggered && e.HasMeaningfulOutput() {
							e.CutTriggered = true
							e.CutReason = "bridged_turn_commit_cut"
							triggerCutNow = true
							break
						}
					}
				} else if parsed.ControlSentinelSeen {
					e.BytesStripped += int64(len(openToken) + len(rawBeforeAndJSON) + len(e.textBuf))
					e.textBuf = ""
					e.TagFound = true
					if !suppressCut && !e.CutTriggered && e.HasMeaningfulOutput() {
						e.CutTriggered = true
						e.CutReason = "bridged_turn_commit_cut"
						triggerCutNow = true
						break
					}
				} else if isJSONFallback {
					e.emitTextPart(emitted, openToken+rawBeforeAndJSON)
				} else {
					e.BytesStripped += int64(len(openToken) + len(rawBeforeAndJSON))
				}
				continue
			}

			closeIdx := strings.Index(e.textBuf, closeToken)
			if closeIdx == -1 {
				break
			}
			rawPayload := e.textBuf[:closeIdx]
			e.textBuf = e.textBuf[closeIdx+len(closeToken):]
			e.inCallBlock = false
			e.activeCallKind = ""
			if isJSONFallback {
				e.emitTextPart(emitted, openToken+rawPayload+closeToken)
			} else {
				e.BytesStripped += int64(len(openToken) + len(rawPayload) + len(closeToken))
			}
			continue
		}

		var candidates []markerCandidate
		leakIdx, leakHoldFromIdx := findRealToolResultLeakOpen(e.textBuf, e.atLineStart)
		if leakIdx != -1 {
			candidates = append(candidates, markerCandidate{kind: "leak_open", idx: leakIdx})
		}
		endIdx, endConsumeIdx, endHoldFromIdx := findStandaloneEndTag(e.textBuf, e.EndTag, e.atLineStart, e.SynthesizedToolCalls > 0 || e.NativeFunctionCalls > 0)
		if endIdx != -1 {
			candidates = append(candidates, markerCandidate{kind: "end", idx: endIdx, consumeEnd: endConsumeIdx})
		}
		if e.EndTag == DefaultEndTag {
			if fm := findStandaloneVariantTag(e.textBuf, e.atLineStart); fm != nil {
				candidates = append(candidates, markerCandidate{kind: "fuzzy_end", idx: fm.idx, fuzzy: fm})
			}
		}
		if e.BridgedTools {
			if fIdx := strings.Index(e.textBuf, FenceCallOpen); fIdx != -1 {
				candidates = append(candidates, markerCandidate{kind: "fence", idx: fIdx})
			}
			if jIdx := strings.Index(e.textBuf, FenceJSONOpen); jIdx != -1 {
				candidates = append(candidates, markerCandidate{kind: "json_fence", idx: jIdx})
			}
			if e.CallOpenTag != "" {
				if xIdx := strings.Index(e.textBuf, e.CallOpenTag); xIdx != -1 {
					candidates = append(candidates, markerCandidate{kind: "xml", idx: xIdx})
				}
			}
		}
		if len(candidates) > 1 {
			sort.SliceStable(candidates, func(i, j int) bool {
				return candidates[i].idx < candidates[j].idx
			})
		}

		if len(candidates) > 0 {
			next := candidates[0]
			if next.kind == "leak_open" {
				before := e.textBuf[:next.idx]
				if e.SynthesizedToolCalls > 0 || e.NativeFunctionCalls > 0 {
					// The model already emitted real tool call(s) for this turn and drifted into role-playing
					// the next user turn's `[tool_result: ...]`. Strip and cut immediately at 0ms before upstream
					// finishes `[/tool_result]` with `STOP` or chains fake sequential tool calls!
					before = strings.TrimRight(before, " \t\r\n")
					if e.shouldSuppressPreOrInterFenceNoise(before, false) {
						e.BytesStripped += int64(len(before))
					} else {
						e.emitTextPart(emitted, before)
					}
					e.BytesStripped += int64(len(e.textBuf) - next.idx)
					e.textBuf = ""
					e.TagFound = true
					if !suppressCut && !e.CutTriggered {
						e.CutTriggered = true
						if e.NativeFunctionCalls > 0 {
							e.CutReason = "native_tool_hallucinated_result_cut"
						} else {
							e.CutReason = "bridged_tool_hallucinated_result_cut"
						}
						triggerCutNow = true
						break
					}
					continue
				}
				e.emitTextPart(emitted, before)
				openLen := len(ToolResultLeakOpen)
				e.leakCloseTok = ToolResultLeakClose
				if strings.HasPrefix(e.textBuf[next.idx:], WorkspaceResultOpen) {
					openLen = len(WorkspaceResultOpen)
					e.leakCloseTok = WorkspaceResultClose
				}
				e.BytesStripped += int64(openLen)
				e.textBuf = e.textBuf[next.idx+openLen:]
				e.inLeakBlock = true
				continue
			}
			if next.kind == "end" || next.kind == "fuzzy_end" {
				before := strings.TrimRight(e.textBuf[:next.idx], " \t\r\n")
				consumeEnd := next.consumeEnd
				if next.kind == "fuzzy_end" {
					consumeEnd = next.idx + next.fuzzy.consumeLen
				}
				consumedTag := e.textBuf[next.idx:consumeEnd]
				after := e.textBuf[consumeEnd:]
				if e.shouldSuppressPreOrInterFenceNoise(before, false) {
					e.BytesStripped += int64(len(before))
				} else {
					e.emitTextPart(emitted, before)
				}
				e.BytesStripped += int64(len(consumedTag))
				e.textBuf = after
				// Guard against empty `txt=0, fc=0` premature `⟦CH_E⟧` right after `thought`: strip the stray tag
				// and disambiguate whether trailing text is an accidental glossary essay (cut & strip immediately) or real reply prose!
				if !e.HasNonThoughtOutput() {
					e.awaitingEmptyTagDisamb = true
					e.atLineStart = true
					continue
				}
				e.TagFound = true
				if next.kind == "fuzzy_end" {
					e.MatchedTagVariant = next.fuzzy.variant
				}
				if e.tryTriggerCut(suppressCut) {
					triggerCutNow = true
					break
				}
				continue
			}

			openToken := e.CallOpenTag
			if next.kind == "fence" {
				openToken = FenceCallOpen
			} else if next.kind == "json_fence" {
				openToken = FenceJSONOpen
			}
			before := e.textBuf[:next.idx]
			isPrimaryToolFence := next.kind == "fence" || next.kind == "xml"
			if isPrimaryToolFence && e.shouldSuppressPreOrInterFenceNoise(before, true) {
				e.BytesStripped += int64(len(before))
			} else {
				e.emitTextPart(emitted, before)
			}
			e.textBuf = e.textBuf[next.idx+len(openToken):]
			e.inCallBlock = true
			e.activeCallKind = next.kind
			continue
		}

		holdLen := 0
		if endHoldFromIdx != -1 {
			holdLen = len(e.textBuf) - endHoldFromIdx
		}
		if leakHoldFromIdx != -1 {
			if lHold := len(e.textBuf) - leakHoldFromIdx; lHold > holdLen {
				holdLen = lHold
			}
		}
		if e.EndTag == DefaultEndTag {
			if fHold := computeFuzzyVariantHoldLen(e.textBuf, e.atLineStart); fHold > holdLen {
				holdLen = fHold
			}
		}
		if e.BridgedTools {
			for _, tok := range []string{FenceCallOpen, FenceJSONOpen, e.CallOpenTag} {
				if tok != "" {
					if h := longestPrefixSuffix(e.textBuf, tok); h > holdLen {
						holdLen = h
					}
				}
			}
			if (e.ForcedTurnCommit || e.GeminiStreamCut) && e.TextCharsEmitted == 0 && isPreFenceGlitchHoldCandidate(e.textBuf) {
				holdLen = len(e.textBuf)
			} else if e.SynthesizedToolCalls > 0 && len(e.textBuf) <= 512 && (strings.TrimSpace(e.textBuf) == "" || isDecorativeHorizontalDividerBlock(e.textBuf)) {
				holdLen = len(e.textBuf)
			}
		}
		safeLen := len(e.textBuf) - holdLen
		if e.GeminiStreamCut && !suppressCut && !e.CutTriggered && e.SynthesizedToolCalls == 0 && e.NativeFunctionCalls == 0 && e.TextCharsEmitted == 0 {
			if refEnd := matchLeadingRefusalPrefix(e.textBuf); refEnd > 0 {
				e.emitTextPart(emitted, e.textBuf[:refEnd])
				e.BytesStripped += int64(len(e.textBuf) - refEnd)
				e.textBuf = ""
				e.TagFound = true
				e.CutTriggered = true
				e.CutReason = "refusal_prefix_early_cut"
				triggerCutNow = true
				break
			}
		}
		if safeLen > 0 {
			emitChunk := e.textBuf[:safeLen]
			e.emitTextPart(emitted, emitChunk)
			e.textBuf = e.textBuf[safeLen:]
		}
		break
	}

	return triggerCutNow
}

func (e *CCPASSECutEngine) processSSEEventObject(obj map[string]any) (map[string]any, bool) {
	e.ChunksProcessed++
	resp := asMap(obj["response"])
	isWrapped := resp != nil
	e.wrappedResponse = isWrapped
	if tr := asString(obj["traceId"]); tr != "" {
		e.lastTraceID = tr
	}
	if !isWrapped {
		resp = obj
	}
	if mv := asString(resp["modelVersion"]); mv != "" {
		e.lastModelVersion = mv
	}
	if rid := asString(resp["responseId"]); rid != "" {
		e.lastResponseID = rid
	}

	um := asMap(resp["usageMetadata"])
	if um == nil {
		um = asMap(resp["usage_metadata"])
	}
	if um != nil {
		pTok := asPositiveInt(um["promptTokenCount"])
		if pTok == 0 {
			pTok = asPositiveInt(um["prompt_token_count"])
		}
		cTok := asPositiveInt(um["cachedContentTokenCount"])
		if cTok == 0 {
			cTok = asPositiveInt(um["cached_content_token_count"])
		}
		oTok := asPositiveInt(um["candidatesTokenCount"])
		if oTok == 0 {
			oTok = asPositiveInt(um["candidates_token_count"])
		}
		tTok := asPositiveInt(um["thoughtsTokenCount"])
		if tTok == 0 {
			tTok = asPositiveInt(um["thoughts_token_count"])
		}
		if pTok > e.Usage.PromptTokens {
			e.Usage.PromptTokens = pTok
		}
		if cTok > e.Usage.CachedTokens {
			e.Usage.CachedTokens = cTok
		}
		if oTok > e.Usage.CandidatesTokens {
			e.Usage.CandidatesTokens = oTok
		}
		if tTok > e.Usage.ThoughtsTokens {
			e.Usage.ThoughtsTokens = tTok
		}
		if pTok > 0 || cTok > 0 || oTok > 0 || tTok > 0 {
			e.Usage.Found = true
		}
	}

	cands := asSlice(resp["candidates"])
	if len(cands) == 0 {
		return obj, false
	}
	cand := asMap(cands[0])
	if cand == nil {
		return obj, false
	}
	finishReason := asString(cand["finishReason"])
	if finishReason != "" {
		e.LastFinishReason = finishReason
	}
	contentMap := asMap(cand["content"])
	parts := asSlice(contentMap["parts"])
	if parts == nil {
		return obj, false
	}

	outParts := make([]any, 0, len(parts))
	triggerCutNow := false

	for pIdx, rawPart := range parts {
		part := asMap(rawPart)
		if part == nil {
			continue
		}
		hasLaterRealNativeFC := false
		for _, laterRaw := range parts[pIdx+1:] {
			if lfc := asMap(asMap(laterRaw)["functionCall"]); lfc != nil {
				lname := CanonicalToolName(asString(lfc["name"]))
				if lname != TurnCommitToolName && lname != TurnBarrierToolName {
					hasLaterRealNativeFC = true
					break
				}
			}
		}

		if isThought, _ := part["thought"].(bool); isThought {
			if !e.TagFound {
				if txt, ok := part["text"].(string); ok {
					e.ThoughtCharsEmitted += len(txt)
				}
				outParts = append(outParts, part)
			}
			continue
		}

		if fc := asMap(part["functionCall"]); fc != nil {
			fcName := CanonicalToolName(asString(fc["name"]))
			if fcName == TurnBarrierToolName || fcName == TurnCommitToolName {
				if sig := asString(part["thoughtSignature"]); sig != "" && !e.TagFound {
					outParts = append(outParts, map[string]any{
						"thought":          true,
						"text":             "",
						"thoughtSignature": sig,
					})
				}
				if fcName == TurnBarrierToolName {
					e.barrierSeen = true
				} else {
					padStr := asString(asMap(fc["args"])["pad"])
					e.PadCharsSeen += len(padStr)
				}
				if b, err := marshalNoEscapeHTML(part); err == nil {
					e.BytesStripped += int64(len(b))
				}
				e.TagFound = true
				if !hasLaterRealNativeFC && !e.CutTriggered && e.HasMeaningfulOutput() {
					e.CutTriggered = true
					if fcName == TurnBarrierToolName {
						e.CutReason = "native_turn_barrier_cut"
					} else {
						e.CutReason = "native_turn_commit_cut"
					}
					triggerCutNow = true
					break
				}
				continue
			}
			e.NativeFunctionCalls++
			outParts = append(outParts, part)
			continue
		}

		if txt, hasTxt := part["text"].(string); hasTxt {
			e.RecentTextTail += txt
			if len(e.RecentTextTail) > 160 {
				e.RecentTextTail = e.RecentTextTail[len(e.RecentTextTail)-160:]
			}
			e.textBuf += txt
			if e.drainTextBuffer(&outParts, hasLaterRealNativeFC) {
				triggerCutNow = true
				break
			}
			continue
		}

		if !e.TagFound {
			outParts = append(outParts, part)
		}
	}

	if !triggerCutNow && e.barrierSeen && !e.CutTriggered && e.HasMeaningfulOutput() {
		e.CutTriggered = true
		e.CutReason = "native_turn_barrier_cut"
		triggerCutNow = true
	}
	if !triggerCutNow && e.TagFound && e.tryTriggerCut(false) {
		triggerCutNow = true
	}

	if finishReason != "" && !e.TagFound && !triggerCutNow && len(e.textBuf) > 0 {
		if e.inLeakBlock {
			e.BytesStripped += int64(len(e.textBuf))
			e.textBuf = ""
			e.inLeakBlock = false
		} else if e.inCallBlock {
			parsed, emitRawAsText := e.parseBufferedCallBlockOnTerminalFlush()
			if len(parsed.Calls) > 0 {
				e.SynthesizedToolCalls += len(parsed.Calls)
				e.ArgsCoerced += parsed.CoercedCount
				if parsed.Repaired {
					e.JSONRepaired++
				}
				for _, fc := range parsed.Calls {
					outParts = append(outParts, map[string]any{
						"functionCall": map[string]any{"id": fc.ID, "name": fc.Name, "args": fc.Args},
					})
				}
			} else if emitRawAsText {
				rem := e.activeOpenToken() + e.textBuf
				e.TextCharsEmitted += len(rem)
				outParts = append(outParts, map[string]any{"text": rem})
			} else {
				e.BytesStripped += int64(len(e.activeOpenToken()) + len(e.textBuf))
			}
			e.textBuf = ""
			e.inCallBlock = false
			e.activeCallKind = ""
		} else {
			rem := e.stripTrailingPartialSentinel(e.textBuf)
			e.textBuf = ""
			if e.shouldSuppressPreOrInterFenceNoise(rem, false) {
				e.BytesStripped += int64(len(rem))
			} else if rem != "" {
				e.TextCharsEmitted += len(rem)
				outParts = append(outParts, map[string]any{"text": rem})
			}
		}
	}

	if len(outParts) == 0 && finishReason == "" && !triggerCutNow {
		return nil, false
	}
	if len(outParts) == 0 && triggerCutNow {
		return nil, true
	}

	outCand := make(map[string]any, len(cand))
	for k, v := range cand {
		outCand[k] = v
	}
	outContent := map[string]any{"role": "model"}
	for k, v := range contentMap {
		outContent[k] = v
	}
	if len(outParts) > 0 {
		outContent["parts"] = outParts
	} else {
		outContent["parts"] = []any{map[string]any{"text": ""}}
	}
	outCand["content"] = outContent

	outResp := make(map[string]any, len(resp))
	for k, v := range resp {
		outResp[k] = v
	}
	outResp["candidates"] = []any{outCand}

	if isWrapped {
		outEvt := make(map[string]any, len(obj))
		for k, v := range obj {
			outEvt[k] = v
		}
		outEvt["response"] = outResp
		return outEvt, triggerCutNow
	}
	return outResp, triggerCutNow
}

// Feed ingests a decoded UTF-8 SSE chunk and returns downstream SSE text plus any immediate cut signal.
func (e *CCPASSECutEngine) Feed(chunkStr string) SSEFeedResult {
	if e.CutTriggered {
		e.BytesStripped += int64(len(chunkStr))
		return SSEFeedResult{CutReason: e.CutReason}
	}

	e.lineBuf += chunkStr
	rawLines := strings.Split(strings.ReplaceAll(e.lineBuf, "\r\n", "\n"), "\n")
	e.lineBuf = rawLines[len(rawLines)-1]
	lines := rawLines[:len(rawLines)-1]

	var downstream strings.Builder
	shouldCutNow := false

	for _, line := range lines {
		if e.CutTriggered {
			e.BytesStripped += int64(len(line))
			continue
		}
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		raw := strings.TrimSpace(line[5:])
		if raw == "" {
			continue
		}
		if raw == "[DONE]" {
			downstream.WriteString("data: [DONE]\n\n")
			continue
		}
		var parsed map[string]any
		if err := json.Unmarshal([]byte(raw), &parsed); err != nil || parsed == nil {
			downstream.WriteString(line + "\n\n")
			continue
		}
		outEvent, triggerCutNow := e.processSSEEventObject(parsed)
		if outEvent != nil {
			if b, err := marshalNoEscapeHTML(outEvent); err == nil {
				downstream.WriteString("data: " + string(b) + "\n\n")
			}
		}
		if triggerCutNow {
			downstream.WriteString(e.buildSyntheticStopEvent())
			shouldCutNow = true
			break
		}
	}

	reason := ""
	if shouldCutNow {
		reason = e.CutReason
	}
	return SSEFeedResult{
		Downstream: downstream.String(),
		ShouldCut:  shouldCutNow,
		CutReason:  reason,
	}
}

// Flush drains any trailing buffered line or held-back text prefix on natural EOF.
func (e *CCPASSECutEngine) Flush() string {
	if e.CutTriggered {
		return ""
	}
	var out strings.Builder
	if strings.HasPrefix(strings.TrimSpace(e.lineBuf), "data:") {
		res := e.Feed("\n")
		out.WriteString(res.Downstream)
		if res.ShouldCut {
			return out.String()
		}
	}
	if len(e.textBuf) > 0 && !e.TagFound {
		if e.inLeakBlock {
			e.BytesStripped += int64(len(e.textBuf))
			e.textBuf = ""
			e.inLeakBlock = false
		} else if e.inCallBlock {
			parsed, emitRawAsText := e.parseBufferedCallBlockOnTerminalFlush()
			var flushParts []any
			if len(parsed.Calls) > 0 {
				e.SynthesizedToolCalls += len(parsed.Calls)
				e.ArgsCoerced += parsed.CoercedCount
				if parsed.Repaired {
					e.JSONRepaired++
				}
				for _, fc := range parsed.Calls {
					flushParts = append(flushParts, map[string]any{
						"functionCall": map[string]any{"id": fc.ID, "name": fc.Name, "args": fc.Args},
					})
				}
			} else if emitRawAsText {
				remaining := e.activeOpenToken() + e.textBuf
				e.TextCharsEmitted += len(remaining)
				flushParts = append(flushParts, map[string]any{"text": remaining})
			} else {
				e.BytesStripped += int64(len(e.activeOpenToken()) + len(e.textBuf))
			}
			e.textBuf = ""
			e.inCallBlock = false
			e.activeCallKind = ""
			if len(flushParts) > 0 {
				inner := map[string]any{
					"candidates": []any{
						map[string]any{
							"content": map[string]any{
								"role":  "model",
								"parts": flushParts,
							},
							"index": 0,
						},
					},
				}
				var payload any = inner
				if e.wrappedResponse {
					payload = map[string]any{"response": inner}
				}
				if b, err := marshalNoEscapeHTML(payload); err == nil {
					out.WriteString("data: " + string(b) + "\n\n")
				}
			}
		} else {
			remaining := e.stripTrailingPartialSentinel(e.textBuf)
			e.textBuf = ""
			if e.shouldSuppressPreOrInterFenceNoise(remaining, false) {
				e.BytesStripped += int64(len(remaining))
			} else if remaining != "" {
				e.TextCharsEmitted += len(remaining)
				inner := map[string]any{
					"candidates": []any{
						map[string]any{
							"content": map[string]any{
								"role":  "model",
								"parts": []any{map[string]any{"text": remaining}},
							},
							"index": 0,
						},
					},
				}
				var payload any = inner
				if e.wrappedResponse {
					payload = map[string]any{"response": inner}
				}
				if b, err := marshalNoEscapeHTML(payload); err == nil {
					out.WriteString("data: " + string(b) + "\n\n")
				}
			}
		}
	}
	if (!e.Usage.Found || e.ProxySavedTokens > 0 || e.AutoCompactTokenFloor > 0) && (e.EstimatedOrigPromptTokens > 0 || e.AutoCompactTokenFloor > 0) {
		out.WriteString(e.buildSyntheticStopEvent())
	}
	return out.String()
}

// ReadyForForcedCommitSilenceCut reports whether an active Gemini stream-cut (`GeminiStreamCut` or `ForcedTurnCommit`) stream has already emitted complete
// tool call(s) or visible text and is not mid-JSON, so sustained upstream silence allows safe early termination.
func (e *CCPASSECutEngine) ReadyForForcedCommitSilenceCut() (bool, bool) {
	if (!e.ForcedTurnCommit && !e.GeminiStreamCut) || e.CutTriggered || e.TagFound {
		return false, false
	}
	if e.inCallBlock {
		scan := ScanBalancedJSONValue(e.textBuf, 0)
		if scan.Status == "complete" {
			return true, true
		}
		return false, false
	}
	if e.SynthesizedToolCalls > 0 || e.NativeFunctionCalls > 0 {
		return true, true
	}
	if !e.inLeakBlock {
		if e.TextCharsEmitted > 0 {
			return true, false
		}
		if strings.TrimSpace(e.stripTrailingPartialSentinel(e.textBuf)) != "" {
			return true, false
		}
	}
	return false, false
}

// FlushForForcedCommitCut drains any buffered complete tool call or non-marker text and emits a synthetic STOP frame
// when an upstream `ForcedTurnCommit` stream enters multi-second `turn_commit(pad)` buffering silence without `⟦CH_E⟧`.
func (e *CCPASSECutEngine) FlushForForcedCommitCut() string {
	if e.CutTriggered {
		return ""
	}
	var out strings.Builder
	if strings.HasPrefix(strings.TrimSpace(e.lineBuf), "data:") {
		res := e.Feed("\n")
		out.WriteString(res.Downstream)
		if res.ShouldCut {
			return out.String()
		}
	}
	var extraParts []any
	if len(e.textBuf) > 0 && !e.TagFound {
		if e.inLeakBlock {
			e.BytesStripped += int64(len(e.textBuf))
			e.textBuf = ""
			e.inLeakBlock = false
		} else if e.inCallBlock {
			parsed, emitRawAsText := e.parseBufferedCallBlockOnTerminalFlush()
			if len(parsed.Calls) > 0 {
				e.SynthesizedToolCalls += len(parsed.Calls)
				e.ArgsCoerced += parsed.CoercedCount
				if parsed.Repaired {
					e.JSONRepaired++
				}
				for _, fc := range parsed.Calls {
					extraParts = append(extraParts, map[string]any{
						"functionCall": map[string]any{"id": fc.ID, "name": fc.Name, "args": fc.Args},
					})
				}
			} else if emitRawAsText {
				rem := e.activeOpenToken() + e.textBuf
				e.TextCharsEmitted += len(rem)
				extraParts = append(extraParts, map[string]any{"text": rem})
			} else {
				e.BytesStripped += int64(len(e.activeOpenToken()) + len(e.textBuf))
			}
			e.textBuf = ""
			e.inCallBlock = false
			e.activeCallKind = ""
		} else {
			rem := strings.TrimRight(e.stripTrailingPartialSentinel(e.textBuf), " \t\r\n")
			e.textBuf = ""
			if e.shouldSuppressPreOrInterFenceNoise(rem, false) {
				e.BytesStripped += int64(len(rem))
			} else if rem != "" {
				e.TextCharsEmitted += len(rem)
				extraParts = append(extraParts, map[string]any{"text": rem})
			}
		}
	}
	if len(extraParts) > 0 {
		inner := map[string]any{
			"candidates": []any{
				map[string]any{
					"content": map[string]any{
						"role":  "model",
						"parts": extraParts,
					},
					"index": 0,
				},
			},
		}
		var payload any = inner
		if e.wrappedResponse {
			payload = map[string]any{"response": inner}
		}
		if b, err := marshalNoEscapeHTML(payload); err == nil {
			out.WriteString("data: " + string(b) + "\n\n")
		}
	}
	e.TagFound = true
	e.CutTriggered = true
	e.CutReason = "forced_commit_silence_cut"
	out.WriteString(e.buildSyntheticStopEvent())
	return out.String()
}

// AggregateSSETranscriptToJSONResponse merges an early-cut SSE transcript into a single synchronous GenerateContentResponse JSON object.
func AggregateSSETranscriptToJSONResponse(sseBodyText string, fallbackModel string) map[string]any {
	lines := strings.Split(strings.ReplaceAll(sseBodyText, "\r\n", "\n"), "\n")
	var mergedParts []map[string]any
	wrappedResponse := true
	modelVersion := fallbackModel
	responseID := ""
	traceID := ""
	finishReason := "STOP"
	var usageMetadata map[string]any

	for _, line := range lines {
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		raw := strings.TrimSpace(line[5:])
		if raw == "" || raw == "[DONE]" {
			continue
		}
		var obj map[string]any
		if json.Unmarshal([]byte(raw), &obj) != nil || obj == nil {
			continue
		}
		resp := asMap(obj["response"])
		isWrapped := resp != nil
		wrappedResponse = isWrapped
		if tr := asString(obj["traceId"]); tr != "" {
			traceID = tr
		}
		if !isWrapped {
			resp = obj
		}
		if mv := asString(resp["modelVersion"]); mv != "" {
			modelVersion = mv
		}
		if rid := asString(resp["responseId"]); rid != "" {
			responseID = rid
		}
		if um := asMap(resp["usageMetadata"]); um != nil {
			usageMetadata = um
		}
		cands := asSlice(resp["candidates"])
		if len(cands) == 0 {
			continue
		}
		cand := asMap(cands[0])
		if fr := asString(cand["finishReason"]); fr != "" {
			finishReason = fr
		}
		parts := asSlice(asMap(cand["content"])["parts"])
		for _, rp := range parts {
			part := asMap(rp)
			if part == nil {
				continue
			}
			isThought, _ := part["thought"].(bool)
			txt, hasTxt := part["text"].(string)
			if !isThought && part["functionCall"] == nil && hasTxt && len(txt) == 0 && len(part) == 1 {
				continue
			}
			if len(mergedParts) > 0 {
				prev := mergedParts[len(mergedParts)-1]
				prevThought, _ := prev["thought"].(bool)
				if isThought && prevThought {
					if hasTxt && len(txt) > 0 {
						prev["text"] = asString(prev["text"]) + txt
					}
					if sig := asString(part["thoughtSignature"]); sig != "" {
						prev["thoughtSignature"] = sig
					}
					continue
				}
				if !isThought && !prevThought && part["functionCall"] == nil && prev["functionCall"] == nil &&
					hasTxt && asString(part["thoughtSignature"]) == "" {
					if prevTxt, okP := prev["text"].(string); okP {
						prev["text"] = prevTxt + txt
						continue
					}
				}
			}
			cloned := deepCloneEnvelopeMap(part)
			if isThought {
				if _, okT := cloned["text"].(string); !okT {
					cloned["text"] = ""
				}
			}
			mergedParts = append(mergedParts, cloned)
		}
	}

	partsAny := make([]any, 0, max(1, len(mergedParts)))
	for _, mp := range mergedParts {
		isTh, _ := mp["thought"].(bool)
		if !isTh && mp["functionCall"] == nil {
			if txt, okT := mp["text"].(string); okT {
				mp["text"] = strings.TrimRight(txt, " \t\r\n")
			}
		}
		partsAny = append(partsAny, mp)
	}
	if len(partsAny) == 0 {
		partsAny = append(partsAny, map[string]any{"text": ""})
	}

	inner := map[string]any{
		"candidates": []any{
			map[string]any{
				"content": map[string]any{
					"role":  "model",
					"parts": partsAny,
				},
				"finishReason": finishReason,
				"index":        0,
			},
		},
	}
	if modelVersion != "" {
		inner["modelVersion"] = modelVersion
	}
	if responseID != "" {
		inner["responseId"] = responseID
	}
	if usageMetadata != nil {
		inner["usageMetadata"] = usageMetadata
	}
	if wrappedResponse {
		out := map[string]any{"response": inner}
		if traceID != "" {
			out["traceId"] = traceID
		}
		return out
	}
	return inner
}
