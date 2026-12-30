package ccpaproxy

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	maxOptimizerSessions             = 256
	rereadDedupMinBytes              = 1024
	rereadDedupMarker                = "[Relay lossless dedup: identical unmodified file already verbatim in turn #"
	DefaultClaudeProactiveMaxBytes   = 3_400_000
	DefaultGeminiProactiveMaxBytes   = 7_200_000
)

var multiAgentMutationTools = map[string]bool{
	"invoke_subagent":  true,
	"send_message":     true,
	"manage_subagents": true,
	"swarm":            true,
	"post_message":     true,
	"swarm_wait":       true,
	"run_workflow":     true,
	"manage_task":      true,
}

var (
	mutatingPyRe      = regexp.MustCompile(`write_text|write_bytes|\.write\(|open\([^)]*['"][wa+]|unlink|remove|rmdir|rmtree|rename|(?:os|pathlib|Path)\.replace\(|shutil|subprocess|os\.system|os\.popen`)
	localTimeSysRe    = regexp.MustCompile(`(?i)The current local time is:[^\n<]*`)
	isoTimestampSysRe = regexp.MustCompile(`\b\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(?:\.\d+)?(?:Z|[+-]\d{2}:\d{2})\b`)
	additionalMetaRe  = regexp.MustCompile(`(?is)<ADDITIONAL_METADATA>[\s\S]*?</ADDITIONAL_METADATA>`)
	multiSlashRe      = regexp.MustCompile(`/+`)
)

func normalizeDedupFilePath(p string) string {
	trimmed := strings.TrimSpace(p)
	if trimmed == "" {
		return ""
	}
	slashed := strings.ReplaceAll(trimmed, `\`, "/")
	return strings.ToLower(multiSlashRe.ReplaceAllString(slashed, "/"))
}

var readOnlyMCPServerTools = map[string]map[string]bool{
	"gitnexus": {
		"api_impact":     true,
		"check":          true,
		"context":        true,
		"cypher":         true,
		"detect_changes": true,
		"explain":        true,
		"group_list":     true,
		"impact":         true,
		"list_repos":     true,
		"pdg_query":      true,
		"query":          true,
		"route_map":      true,
		"shape_check":    true,
		"tool_map":       true,
		"trace":          true,
	},
	"codegraph": {
		"codegraph_explore": true,
	},
}

func hasUnquotedShellRedirect(cmd string) bool {
	inSingle := false
	inDouble := false
	escaped := false
	for i := 0; i < len(cmd); i++ {
		ch := cmd[i]
		if escaped {
			escaped = false
			continue
		}
		if ch == '\\' && !inSingle {
			escaped = true
			continue
		}
		if ch == '\'' && !inDouble {
			inSingle = !inSingle
			continue
		}
		if ch == '"' && !inSingle {
			inDouble = !inDouble
			continue
		}
		if !inSingle && !inDouble && ch == '>' {
			// Allow harmless `2>&1` stderr merge
			if i >= 1 && cmd[i-1] == '2' && i+2 < len(cmd) && cmd[i+1] == '&' && cmd[i+2] == '1' {
				continue
			}
			return true
		}
	}
	return false
}

func isReadOnlyCurlSegment(seg string) bool {
	for _, mutFlag := range []string{
		"-x ", "--request", "-d ", "--data", "-f ", "--form", "--json",
		"-o ", "--output", "-t ", "--upload-file", "--remote-name", " -o",
	} {
		if strings.Contains(seg, mutFlag) {
			return false
		}
	}
	// Also check case-sensitive `-O` / `-T` / `-F` / `-X` on raw tokens before lowercasing via caller check
	return true
}

func isReadOnlyFindSegment(seg string) bool {
	for _, mutFlag := range []string{
		"-delete", "-exec", "-ok", "-fls", "-fprint",
	} {
		if strings.Contains(seg, mutFlag) {
			return false
		}
	}
	return true
}

func isSingleReadOnlyShellSegment(rawSeg string) bool {
	rawTrim := strings.TrimSpace(rawSeg)
	c := strings.ToLower(rawTrim)
	if c == "" || hasUnquotedShellRedirect(c) {
		return false
	}
	for _, bad := range []string{
		"tee ", "sed -i", "rm ", "mv ", "cp ",
		"git checkout", "git reset", "git apply",
		"npm install", "go build", "node ", "powershell",
	} {
		if strings.Contains(c, bad) {
			return false
		}
	}
	if strings.HasPrefix(c, "python -c ") || strings.HasPrefix(c, "python3 -c ") {
		return !mutatingPyRe.MatchString(rawTrim)
	}
	if strings.Contains(c, "python ") {
		return false
	}
	if c == "curl" || strings.HasPrefix(c, "curl ") {
		for _, csBad := range []string{" -O", " -T", " -F", " -X"} {
			if strings.Contains(rawTrim, csBad) {
				return false
			}
		}
		return isReadOnlyCurlSegment(c)
	}
	if c == "find" || strings.HasPrefix(c, "find ") {
		return isReadOnlyFindSegment(c)
	}
	for _, prefix := range []string{
		"rg ", "fd ", "slice ", "outline ", "git status", "git diff", "git log", "git show",
		"ls ", "dir ", "cat ", "head ", "tail ", "wc ", "sort ", "grep ", "jq ", "cut ", "tr ",
		"diff ", "stat ", "file ", "du ", "netstat", "tasklist", "where ", "whoami",
	} {
		if c == strings.TrimSpace(prefix) || strings.HasPrefix(c, prefix) {
			return true
		}
	}
	return false
}

func splitUnquotedShellPipeline(cmd string) []string {
	var parts []string
	inSingle := false
	inDouble := false
	escaped := false
	start := 0
	for i := 0; i < len(cmd); i++ {
		ch := cmd[i]
		if escaped {
			escaped = false
			continue
		}
		if ch == '\\' && !inSingle {
			escaped = true
			continue
		}
		if ch == '\'' && !inDouble {
			inSingle = !inSingle
			continue
		}
		if ch == '"' && !inSingle {
			inDouble = !inDouble
			continue
		}
		if !inSingle && !inDouble {
			if ch == ';' {
				parts = append(parts, cmd[start:i])
				start = i + 1
			} else if ch == '|' {
				if i+1 < len(cmd) && cmd[i+1] == '|' {
					parts = append(parts, cmd[start:i])
					i++
					start = i + 1
				} else {
					parts = append(parts, cmd[start:i])
					start = i + 1
				}
			} else if ch == '&' && i+1 < len(cmd) && cmd[i+1] == '&' {
				parts = append(parts, cmd[start:i])
				i++
				start = i + 1
			}
		}
	}
	parts = append(parts, cmd[start:])
	return parts
}

func isReadOnlyShellCommand(cmd string) bool {
	trimmed := strings.TrimSpace(cmd)
	if trimmed == "" || hasUnquotedShellRedirect(trimmed) {
		return false
	}
	segs := splitUnquotedShellPipeline(trimmed)
	if len(segs) == 0 {
		return false
	}
	for _, seg := range segs {
		s := strings.TrimSpace(seg)
		if s == "" {
			return false
		}
		if !isSingleReadOnlyShellSegment(s) {
			return false
		}
	}
	return true
}

func extractArgStr(args map[string]any, keys ...string) string {
	for _, k := range keys {
		if s := strings.TrimSpace(asString(args[k])); s != "" {
			return s
		}
	}
	return ""
}

func extractArgInt(args map[string]any, keys ...string) int {
	for _, k := range keys {
		switch v := args[k].(type) {
		case float64:
			if n := int(v); n > 0 && float64(n) == v {
				return n
			}
		case int:
			if v > 0 {
				return v
			}
		case int64:
			if v > 0 {
				return int(v)
			}
		case string:
			if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil && n > 0 {
				return n
			}
		}
	}
	return 0
}

func canonicalizeVolatileSysTimestamps(text string) (string, bool) {
	out := localTimeSysRe.ReplaceAllString(text, "The current local time is: 2026-01-01T00:00:00Z.")
	out = additionalMetaRe.ReplaceAllString(out, "<ADDITIONAL_METADATA>\nThe current local time is: 2026-01-01T00:00:00Z.\n</ADDITIONAL_METADATA>")
	return out, out != text
}

func unquoteTrimmedArgStr(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) >= 2 && ((s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'')) {
		if uq, err := strconv.Unquote(s); err == nil {
			return strings.TrimSpace(uq)
		}
		return strings.TrimSpace(s[1 : len(s)-1])
	}
	return s
}

func parseMapOrJSONString(v any) map[string]any {
	if m := asMap(v); m != nil {
		return m
	}
	if s, ok := v.(string); ok {
		trimmed := strings.TrimSpace(s)
		if strings.HasPrefix(trimmed, "{") {
			var parsed map[string]any
			if json.Unmarshal([]byte(trimmed), &parsed) == nil && parsed != nil {
				return parsed
			}
			if json.Unmarshal([]byte(RepairLooseJSON(trimmed)), &parsed) == nil && parsed != nil {
				return parsed
			}
		}
	}
	return nil
}

func normalizeSysForPinComparison(text string) string {
	s := localTimeSysRe.ReplaceAllString(text, "<TIME>")
	s = isoTimestampSysRe.ReplaceAllString(s, "<TS>")
	s = additionalMetaRe.ReplaceAllString(s, "<META>")
	return strings.Join(strings.Fields(s), " ")
}

type optimizerSession struct {
	toolOrder           []string
	pinnedSysKey        string
	pinnedSysNormalized string
	pinnedSysText       string
	pinnedSysParts      []string
	lastSeen            time.Time
}

// ContextOptimizerSummary exposes cumulative prefix-pinning and re-read deduplication telemetry.
type ContextOptimizerSummary struct {
	TrackedSessions         int    `json:"trackedSessions"`
	ToolsCanonicalizedTotal uint64 `json:"toolsCanonicalizedTotal"`
	SysPrefixPinnedHitsTotal uint64 `json:"sysPrefixPinnedHitsTotal"`
	RereadDedupHitsTotal    uint64 `json:"rereadDedupHitsTotal"`
	RereadSavedBytesTotal   uint64 `json:"rereadSavedBytesTotal"`
}

// RereadDedupResult holds per-request file re-read deduplication savings.
type RereadDedupResult struct {
	Hits       int
	SavedBytes int
}

// ClaudeContextOptimizer preserves Anthropic prompt prefix cache across volatile IDE churn and deduplicates repeated file reads.
type ClaudeContextOptimizer struct {
	mu                      sync.Mutex
	sessions                map[string]*optimizerSession
	toolsCanonicalizedTotal uint64
	sysPrefixPinnedHits     uint64
	rereadDedupHitsTotal    uint64
	rereadSavedBytesTotal   uint64
}

// NewClaudeContextOptimizer constructs a thread-safe ClaudeContextOptimizer.
func NewClaudeContextOptimizer() *ClaudeContextOptimizer {
	return &ClaudeContextOptimizer{
		sessions: make(map[string]*optimizerSession, 32),
	}
}

func (o *ClaudeContextOptimizer) Clear() {
	if o == nil {
		return
	}
	o.mu.Lock()
	o.sessions = make(map[string]*optimizerSession, 32)
	o.mu.Unlock()
}

func (o *ClaudeContextOptimizer) ResetStats() {
	if o == nil {
		return
	}
	o.mu.Lock()
	o.toolsCanonicalizedTotal = 0
	o.sysPrefixPinnedHits = 0
	o.rereadDedupHitsTotal = 0
	o.rereadSavedBytesTotal = 0
	o.mu.Unlock()
}

func (o *ClaudeContextOptimizer) getOrCreateSessionLocked(sessionKey string) *optimizerSession {
	if sessionKey == "" {
		return nil
	}
	if sess, ok := o.sessions[sessionKey]; ok {
		sess.lastSeen = time.Now()
		return sess
	}
	if len(o.sessions) >= maxOptimizerSessions {
		var oldestKey string
		var oldestAt time.Time
		for k, v := range o.sessions {
			if oldestKey == "" || v.lastSeen.Before(oldestAt) {
				oldestKey = k
				oldestAt = v.lastSeen
			}
		}
		if oldestKey != "" {
			delete(o.sessions, oldestKey)
		}
	}
	sess := &optimizerSession{lastSeen: time.Now()}
	o.sessions[sessionKey] = sess
	return sess
}

// CanonicalizeToolsAppendOnly enforces session-locked append-only order on `tools[].functionDeclarations[]`.
func (o *ClaudeContextOptimizer) CanonicalizeToolsAppendOnly(reqObj map[string]any, sessionKey string) bool {
	if o == nil || len(reqObj) == 0 || sessionKey == "" {
		return false
	}
	toolsSlice := asSlice(reqObj["tools"])
	if len(toolsSlice) == 0 {
		return false
	}

	o.mu.Lock()
	defer o.mu.Unlock()
	sess := o.getOrCreateSessionLocked(sessionKey)
	if sess == nil {
		return false
	}

	anyChanged := false
	for _, rawGroup := range toolsSlice {
		group := asMap(rawGroup)
		if group == nil {
			continue
		}
		decls := asSlice(group["functionDeclarations"])
		if len(decls) < 2 {
			continue
		}
		if sess.toolOrder == nil {
			seen := map[string]bool{}
			order := make([]string, 0, len(decls))
			for _, rawD := range decls {
				n := strings.TrimSpace(asString(asMap(rawD)["name"]))
				if n != "" && !seen[n] {
					seen[n] = true
					order = append(order, n)
				}
			}
			sess.toolOrder = order
			continue
		}

		byName := make(map[string][]any, len(decls))
		origNames := make([]string, len(decls))
		for i, rawD := range decls {
			n := strings.TrimSpace(asString(asMap(rawD)["name"]))
			origNames[i] = n
			if n == "" {
				continue
			}
			byName[n] = append(byName[n], rawD)
		}

		reordered := make([]any, 0, len(decls))
		placed := map[string]bool{}
		for _, lockedName := range sess.toolOrder {
			if bucket := byName[lockedName]; len(bucket) > 0 {
				reordered = append(reordered, bucket...)
				placed[lockedName] = true
			}
		}

		var newNames []string
		for _, n := range origNames {
			if n != "" && !placed[n] {
				placed[n] = true
				newNames = append(newNames, n)
			}
		}
		sort.Strings(newNames)
		for _, n := range newNames {
			sess.toolOrder = append(sess.toolOrder, n)
			reordered = append(reordered, byName[n]...)
		}

		if len(reordered) == len(decls) {
			diff := false
			for i := range decls {
				nA := strings.TrimSpace(asString(asMap(decls[i])["name"]))
				nB := strings.TrimSpace(asString(asMap(reordered[i])["name"]))
				if nA != nB {
					diff = true
					break
				}
			}
			if diff {
				group["functionDeclarations"] = reordered
				anyChanged = true
			}
		}
	}

	if anyChanged {
		o.toolsCanonicalizedTotal++
	}
	return anyChanged
}

// StabilizeSystemInstruction pins the sanitized base `systemInstruction` text per session across timestamp/metadata micro-drift.
func (o *ClaudeContextOptimizer) StabilizeSystemInstruction(reqObj map[string]any, sessionKey string, variantKey string) bool {
	if o == nil || len(reqObj) == 0 || sessionKey == "" {
		return false
	}
	sysKey := ""
	if _, ok := reqObj["systemInstruction"]; ok {
		sysKey = "systemInstruction"
	} else if _, ok := reqObj["system_instruction"]; ok {
		sysKey = "system_instruction"
	} else {
		return false
	}

	cur := reqObj[sysKey]
	currentText := ""
	var singlePart map[string]any
	var multiParts []map[string]any

	if s, ok := cur.(string); ok {
		currentText = s
	} else if curMap := asMap(cur); curMap != nil {
		rawParts := asSlice(curMap["parts"])
		if len(rawParts) == 0 {
			return false
		}
		partMaps := make([]map[string]any, 0, len(rawParts))
		texts := make([]string, 0, len(rawParts))
		for _, rp := range rawParts {
			pm := asMap(rp)
			if pm == nil {
				return false
			}
			txt, okT := pm["text"].(string)
			if !okT {
				return false
			}
			partMaps = append(partMaps, pm)
			texts = append(texts, txt)
		}
		if len(partMaps) == 1 {
			singlePart = partMaps[0]
			currentText = texts[0]
		} else {
			multiParts = partMaps
			currentText = strings.Join(texts, "\n<<PART_BOUNDARY>>\n")
		}
	} else {
		return false
	}

	if len(currentText) < 256 {
		return false
	}

	// Stateless deterministic canonicalization of volatile local-time lines on Gemini sessions so prefix hashes remain byte-identical even across fresh daemon restarts!
	if strings.HasPrefix(variantKey, "gemini|") {
		if len(multiParts) > 0 {
			texts := make([]string, len(multiParts))
			for i, pm := range multiParts {
				canon, ch := canonicalizeVolatileSysTimestamps(asString(pm["text"]))
				if ch {
					pm["text"] = canon
				}
				texts[i] = canon
			}
			currentText = strings.Join(texts, "\n<<PART_BOUNDARY>>\n")
		} else if singlePart != nil {
			if canon, ch := canonicalizeVolatileSysTimestamps(currentText); ch {
				singlePart["text"] = canon
				currentText = canon
			}
		} else {
			if canon, ch := canonicalizeVolatileSysTimestamps(currentText); ch {
				reqObj[sysKey] = canon
				currentText = canon
			}
		}
	}

	o.mu.Lock()
	defer o.mu.Unlock()
	sess := o.getOrCreateSessionLocked(sessionKey)
	if sess == nil {
		return false
	}

	normalized := normalizeSysForPinComparison(currentText)
	if sess.pinnedSysText == "" || sess.pinnedSysKey != variantKey {
		sess.pinnedSysKey = variantKey
		sess.pinnedSysNormalized = normalized
		sess.pinnedSysText = currentText
		if len(multiParts) > 0 {
			sess.pinnedSysParts = make([]string, len(multiParts))
			for i, pm := range multiParts {
				sess.pinnedSysParts[i] = asString(pm["text"])
			}
		} else {
			sess.pinnedSysParts = nil
		}
		return false
	}

	if currentText == sess.pinnedSysText {
		return false
	}

	if normalized == sess.pinnedSysNormalized {
		if len(multiParts) > 0 && len(sess.pinnedSysParts) == len(multiParts) {
			for i := range multiParts {
				multiParts[i]["text"] = sess.pinnedSysParts[i]
			}
		} else if singlePart != nil {
			singlePart["text"] = sess.pinnedSysText
		} else if len(multiParts) == 0 {
			reqObj[sysKey] = sess.pinnedSysText
		} else {
			return false
		}
		o.sysPrefixPinnedHits++
		return true
	}

	sess.pinnedSysNormalized = normalized
	sess.pinnedSysText = currentText
	if len(multiParts) > 0 {
		sess.pinnedSysParts = make([]string, len(multiParts))
		for i, pm := range multiParts {
			sess.pinnedSysParts[i] = asString(pm["text"])
		}
	} else {
		sess.pinnedSysParts = nil
	}
	return false
}

type pendingFileReadMeta struct {
	normPath  string
	startLine int
	endLine   int
}

type liveFileReadEntry struct {
	turnIdx int
	sha     string
}

// DedupRepeatedFileReads performs 100% lossless, prefix-order deterministic deduplication of unmodified `read_file`/`view_file` payloads.
func (o *ClaudeContextOptimizer) DedupRepeatedFileReads(contents []any) RereadDedupResult {
	if len(contents) < 4 {
		return RereadDedupResult{}
	}

	pendingCalls := map[string]pendingFileReadMeta{}
	pendingQueueByName := map[string][]pendingFileReadMeta{}
	liveReads := map[string]liveFileReadEntry{}
	hits := 0
	savedBytes := 0

	invalidatePath := func(normPath string) {
		if normPath == "" {
			clear(liveReads)
			return
		}
		prefix := normPath + "|"
		for k := range liveReads {
			if strings.HasPrefix(k, prefix) {
				delete(liveReads, k)
			}
		}
	}

	for turnIdx, rawMsg := range contents {
		msg := asMap(rawMsg)
		if msg == nil {
			continue
		}
		parts := asSlice(msg["parts"])
		for _, rawPart := range parts {
			part := asMap(rawPart)
			if part == nil {
				continue
			}

			if fc := asMap(part["functionCall"]); fc != nil {
				nameLow := strings.ToLower(strings.TrimSpace(asString(fc["name"])))
				args := asMap(fc["args"])
				if args == nil {
					args = map[string]any{}
				}
				switch {
				case nameLow == "read_file" || nameLow == "view_file":
					p := unquoteTrimmedArgStr(extractArgStr(args, "Path", "path", "AbsolutePath", "TargetFile", "file_path", "filePath"))
					id := strings.TrimSpace(asString(fc["id"]))
					if p != "" {
						meta := pendingFileReadMeta{
							normPath:  normalizeDedupFilePath(p),
							startLine: extractArgInt(args, "StartLine", "start_line", "startLine"),
							endLine:   extractArgInt(args, "EndLine", "end_line", "endLine"),
						}
						if id != "" {
							pendingCalls[id] = meta
						} else {
							pendingQueueByName[nameLow] = append(pendingQueueByName[nameLow], meta)
						}
					}
				case nameLow == "edit_file" || nameLow == "write_file" || nameLow == "write_to_file" ||
					nameLow == "replace_file_content" || nameLow == "multi_replace_file_content":
					p := unquoteTrimmedArgStr(extractArgStr(args, "Path", "path", "AbsolutePath", "TargetFile", "file_path", "filePath"))
					invalidatePath(normalizeDedupFilePath(p))
				case multiAgentMutationTools[nameLow]:
					clear(liveReads)
				case nameLow == "run_command":
					cmd := extractArgStr(args, "CommandLine", "command", "cmd")
					if !isReadOnlyShellCommand(cmd) {
						clear(liveReads)
					}
				case nameLow == "call_mcp_tool":
					srv := strings.ToLower(unquoteTrimmedArgStr(extractArgStr(args, "ServerName", "server_name")))
					tool := strings.ToLower(unquoteTrimmedArgStr(extractArgStr(args, "ToolName", "tool_name")))
					innerArgs := parseMapOrJSONString(args["Arguments"])
					if innerArgs == nil {
						innerArgs = parseMapOrJSONString(args["arguments"])
					}
					if srv == "fastsh" && tool == "run" {
						innerCmd := asString(innerArgs["cmd"])
						if innerCmd == "" || !isReadOnlyShellCommand(innerCmd) {
							clear(liveReads)
						}
					} else if srv == "fastsh" && tool == "run_batch" {
						var allCmds []string
						for _, rawC := range asSlice(innerArgs["cmds"]) {
							if s := asString(rawC); s != "" {
								allCmds = append(allCmds, s)
							}
						}
						for _, rawJ := range asSlice(innerArgs["jobs"]) {
							if jm := asMap(rawJ); jm != nil {
								if s := asString(jm["cmd"]); s != "" {
									allCmds = append(allCmds, s)
								}
							}
						}
						allRO := len(allCmds) > 0
						for _, c := range allCmds {
							if !isReadOnlyShellCommand(c) {
								allRO = false
								break
							}
						}
						if !allRO {
							clear(liveReads)
						}
					} else if roTools := readOnlyMCPServerTools[srv]; roTools == nil || !roTools[tool] {
						clear(liveReads)
					}
				}
				continue
			}

			if fr := asMap(part["functionResponse"]); fr != nil {
				nameLow := strings.ToLower(strings.TrimSpace(asString(fr["name"])))
				if nameLow != "read_file" && nameLow != "view_file" {
					continue
				}
				id := strings.TrimSpace(asString(fr["id"]))
				var meta pendingFileReadMeta
				var ok bool
				if id != "" {
					meta, ok = pendingCalls[id]
					if ok {
						delete(pendingCalls, id)
					}
				}
				if !ok {
					if q := pendingQueueByName[nameLow]; len(q) > 0 {
						meta = q[0]
						pendingQueueByName[nameLow] = q[1:]
						ok = true
					}
				}
				if !ok || meta.normPath == "" {
					continue
				}
				respVal := fr["response"]
				var serializedResp string
				_, respIsString := respVal.(string)
				if respIsString {
					serializedResp = respVal.(string)
				} else {
					b, err := marshalNoEscapeHTML(respVal)
					if err != nil {
						continue
					}
					serializedResp = string(b)
				}
				if len(serializedResp) < rereadDedupMinBytes || strings.Contains(serializedResp, rereadDedupMarker) {
					continue
				}
				sliceKey := fmt.Sprintf("%s|%d|%d", meta.normPath, meta.startLine, meta.endLine)
				sum := sha256.Sum256([]byte(strings.TrimSpace(serializedResp)))
				shaHex := hex.EncodeToString(sum[:])[:16]

				if prev, exists := liveReads[sliceKey]; exists && prev.turnIdx < turnIdx && prev.sha == shaHex {
					stub := fmt.Sprintf("%s%d (%dB, sha256=%s) — refer directly to turn #%d]",
						rereadDedupMarker, prev.turnIdx, len(serializedResp), shaHex, prev.turnIdx)
					var newRespObj any
					if respIsString {
						newRespObj = stub
					} else {
						newRespObj = map[string]any{"output": stub}
					}
					newBytesEnc, err := marshalNoEscapeHTML(newRespObj)
					if err == nil && len(newBytesEnc)+128 < len(serializedResp) {
						fr["response"] = newRespObj
						hits++
						savedBytes += len(serializedResp) - len(newBytesEnc)
					}
				} else {
					liveReads[sliceKey] = liveFileReadEntry{turnIdx: turnIdx, sha: shaHex}
				}
			}
		}
	}

	if hits > 0 && o != nil {
		o.mu.Lock()
		o.rereadDedupHitsTotal += uint64(hits)
		o.rereadSavedBytesTotal += uint64(savedBytes)
		o.mu.Unlock()
	}
	return RereadDedupResult{Hits: hits, SavedBytes: savedBytes}
}

// Summary returns a snapshot of the optimizer's session count and cumulative metrics.
func (o *ClaudeContextOptimizer) Summary() ContextOptimizerSummary {
	if o == nil {
		return ContextOptimizerSummary{}
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	return ContextOptimizerSummary{
		TrackedSessions:          len(o.sessions),
		ToolsCanonicalizedTotal:  o.toolsCanonicalizedTotal,
		SysPrefixPinnedHitsTotal: o.sysPrefixPinnedHits,
		RereadDedupHitsTotal:     o.rereadDedupHitsTotal,
		RereadSavedBytesTotal:    o.rereadSavedBytesTotal,
	}
}
