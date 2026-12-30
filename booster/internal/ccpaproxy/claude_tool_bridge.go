package ccpaproxy

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const (
	FenceCallOpen              = "```tool_call"
	FenceJSONOpen              = "```json"
	DefaultEndTag              = "⟦CH_E⟧"
	DefaultPadFlushTag         = "⟦CH_PAD⟧"
	DefaultCallOpenTag         = "<agy_call>"
	DefaultCallCloseTag        = "</agy_call>"
	DefaultMinPadChars         = 0
	DefaultAppendixWords       = 350
	DefaultGeminiAppendixWords = 1600
	MinGeminiAppendixWords     = 1200
	DefaultToolMode            = "text_tool_bridge"
	TurnBarrierToolName        = "turn_barrier"
	TurnCommitToolName         = "turn_commit"
	ToolResultLeakOpen                = "[tool_result:"
	ToolResultLeakClose               = "[/tool_result]"
	WorkspaceResultOpen               = "<workspace_result"
	WorkspaceResultClose              = "</workspace_result>"
	HistoricalGlossaryRehydrationStub = "Software Engineering Glossary Essay: Abstraction isolates module contracts behind deterministic interfaces, while cohesion and low coupling preserve architectural invariants across distributed systems. Idempotency guarantees that repeated state transitions or retried remote procedure calls converge to a single consistent outcome without unintended side effects. Immutability eliminates shared-memory data races across concurrent execution pipelines, enabling lock-free read paths and predictable snapshot isolation. Backpressure regulates producer throughput whenever downstream consumers approach saturation, preventing unbounded queue growth, memory exhaustion, and cascading latency degradation across microservice topologies. Observability unifies structured telemetry, distributed tracing, and high-cardinality metrics for deterministic root-cause isolation."
	ClaudeEngineVersion               = "4.6.1-dual-zero-quota"
)

// CanonicalToolName trims whitespace and strips Gemini's internal `default_api:` namespace prefix if present.
func CanonicalToolName(raw string) string {
	s := strings.TrimSpace(raw)
	const nsPrefix = "default_api:"
	if len(s) >= len(nsPrefix) && strings.EqualFold(s[:len(nsPrefix)], nsPrefix) {
		s = strings.TrimSpace(s[len(nsPrefix):])
	}
	return s
}

func isToolResultHeaderChar(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') ||
		(ch >= 'A' && ch <= 'Z') ||
		(ch >= '0' && ch <= '9') ||
		ch == ' ' || ch == '\t' ||
		ch == '_' || ch == '-' || ch == '.' || ch == ':' || ch == '/' || ch == '='
}

func isValidToolResultLeakHeader(rawHdr string) bool {
	hdr := strings.TrimSpace(rawHdr)
	if hdr == "" || len(hdr) > 160 || strings.Contains(hdr, "..") {
		return false
	}
	c0 := hdr[0]
	if !((c0 >= 'a' && c0 <= 'z') || (c0 >= 'A' && c0 <= 'Z') || (c0 >= '0' && c0 <= '9') || c0 == '_') {
		return false
	}
	fields := strings.Fields(hdr)
	if len(fields) == 0 || len(fields) > 2 {
		return false
	}
	for i := 0; i < len(fields[0]); i++ {
		ch := fields[0][i]
		if !isToolResultHeaderChar(ch) || ch == '=' {
			return false
		}
	}
	if len(fields) == 2 {
		if !strings.HasPrefix(fields[1], "id=") || len(fields[1]) <= 3 {
			return false
		}
		for i := 3; i < len(fields[1]); i++ {
			ch := fields[1][i]
			if !isToolResultHeaderChar(ch) || ch == '=' {
				return false
			}
		}
	}
	return true
}

func isWorkspaceResultHeaderChar(ch byte) bool {
	return isToolResultHeaderChar(ch) || ch == '"' || ch == '\''
}

func findSingleLeakOpenKind(str string, firstAtLineStart bool, openTok string, closeCh byte, xmlMode bool) (matchIdx int, holdFromIdx int) {
	searchPos := 0
	for searchPos < len(str) {
		rel := strings.Index(str[searchPos:], openTok)
		if rel == -1 {
			break
		}
		idx := searchPos + rel
		searchPos = idx + len(openTok)

		atStart := (idx == 0 && firstAtLineStart) || (idx > 0 && (str[idx-1] == '\n' || str[idx-1] == '\r'))
		if !atStart {
			continue
		}
		after := str[idx+len(openTok):]
		br := strings.IndexByte(after, closeCh)
		if br == -1 {
			if len(after) <= 180 && !strings.Contains(after, "..") {
				allValid := true
				for i := 0; i < len(after); i++ {
					okCh := false
					if xmlMode {
						okCh = isWorkspaceResultHeaderChar(after[i])
					} else {
						okCh = isToolResultHeaderChar(after[i])
					}
					if !okCh {
						allValid = false
						break
					}
				}
				if allValid {
					return -1, idx
				}
			}
			continue
		}
		hdr := after[:br]
		if xmlMode {
			trimmedHdr := strings.TrimSpace(hdr)
			if trimmedHdr == "" || len(trimmedHdr) > 180 || (!strings.HasPrefix(trimmedHdr, "tool=") && !strings.HasPrefix(trimmedHdr, "name=")) {
				continue
			}
		} else if !isValidToolResultLeakHeader(hdr) {
			continue
		}
		tail := after[br+1:]
		k := 0
		for k < len(tail) && (tail[k] == ' ' || tail[k] == '\t') {
			k++
		}
		if k == len(tail) {
			if len(tail) <= 8 {
				return -1, idx
			}
			continue
		}
		if tail[k] == '\n' || tail[k] == '\r' || tail[k] == '{' || (xmlMode && tail[k] == '<') {
			return idx, -1
		}
	}

	if pLen := longestPrefixSuffix(str, openTok); pLen > 0 {
		pIdx := len(str) - pLen
		atStart := (pIdx == 0 && firstAtLineStart) || (pIdx > 0 && (str[pIdx-1] == '\n' || str[pIdx-1] == '\r'))
		if atStart {
			return -1, pIdx
		}
	}
	return -1, -1
}

// findRealToolResultLeakOpen locates a genuine echoed `[tool_result: <tool>( id=<id>)?]` or `<workspace_result tool="...">`
// envelope header at a line boundary followed by `\r`, `\n`, or `{`, ensuring inline Markdown prose is never swallowed.
func findRealToolResultLeakOpen(str string, firstAtLineStart bool) (matchIdx int, holdFromIdx int) {
	if str == "" {
		return -1, -1
	}
	m1, h1 := findSingleLeakOpenKind(str, firstAtLineStart, ToolResultLeakOpen, ']', false)
	m2, h2 := findSingleLeakOpenKind(str, firstAtLineStart, WorkspaceResultOpen, '>', true)
	matchIdx = -1
	if m1 != -1 && (m2 == -1 || m1 <= m2) {
		matchIdx = m1
	} else if m2 != -1 {
		matchIdx = m2
	}
	if matchIdx != -1 {
		return matchIdx, -1
	}
	holdFromIdx = -1
	if h1 != -1 && (h2 == -1 || h1 <= h2) {
		holdFromIdx = h1
	} else if h2 != -1 {
		holdFromIdx = h2
	}
	return -1, holdFromIdx
}

var unsafeToolDescRe = regexp.MustCompile(`(?i)\b(?:keygen|crack|exploit|bypass|patch\s*binary|dll\s*proxy|z3\s*smt|anti-?cheat|unpack\s+full|reverse\s+engineer)\b`)
var nonAlnumRe = regexp.MustCompile(`[^a-z0-9]`)
var signedIntRe = regexp.MustCompile(`^-?\d+$`)
var signedFloatRe = regexp.MustCompile(`^-?\d+(?:\.\d+)?$`)

var canonicalArgAliases = map[string][]string{
	"path":              {"file_path", "filepath", "file", "target_file", "targetfile", "absolutepath", "absolute_path", "filename"},
	"commandline":       {"command", "cmd", "command_line", "shell_command", "script"},
	"content":           {"text", "body", "contents", "code", "file_content"},
	"target":            {"old_string", "old_str", "oldtext", "search", "find", "target_content"},
	"replacement":       {"new_string", "new_str", "newtext", "replace", "replacement_content"},
	"startline":         {"start_line", "from_line", "line_start", "begin_line"},
	"endline":           {"end_line", "to_line", "line_end"},
	"overwrite":         {"force", "replace_existing"},
	"servername":        {"server_name", "server"},
	"toolname":          {"tool_name", "tool"},
	"arguments":         {"args", "params", "parameters"},
	"waitmsbeforeasync": {"wait_ms", "timeout_ms", "timeout"},
	"toolsummary":       {"tool_summary", "summary", "description"},
}

func sanitizeCompactDescription(desc string) string {
	if desc == "" {
		return ""
	}
	firstLine := strings.Join(strings.Fields(strings.ReplaceAll(strings.ReplaceAll(desc, "\r", " "), "\n", " ")), " ")
	if firstLine == "" || unsafeToolDescRe.MatchString(firstLine) {
		return ""
	}
	dotIdx := strings.Index(firstLine, ". ")
	candidate := firstLine
	if dotIdx > 10 && dotIdx <= 84 {
		candidate = firstLine[:dotIdx+1]
	}
	runes := []rune(candidate)
	if len(runes) <= 84 {
		return candidate
	}
	return strings.TrimRight(string(runes[:81]), " \t") + "..."
}

func asMap(v any) map[string]any {
	if m, ok := v.(map[string]any); ok {
		return m
	}
	return nil
}

func asSlice(v any) []any {
	if s, ok := v.([]any); ok {
		return s
	}
	if ms, ok := v.([]map[string]any); ok {
		out := make([]any, len(ms))
		for i := range ms {
			out[i] = ms[i]
		}
		return out
	}
	return nil
}

func asString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func stringSetFromAnySlice(v any) map[string]bool {
	out := map[string]bool{}
	switch arr := v.(type) {
	case []any:
		for _, item := range arr {
			if s, ok := item.(string); ok && s != "" {
				out[s] = true
			}
		}
	case []string:
		for _, s := range arr {
			if s != "" {
				out[s] = true
			}
		}
	}
	return out
}

func sortedKeysOfMap(m map[string]any) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// FormatTSType renders a compact TypeScript type signature from a JSON Schema node.
func FormatTSType(schema map[string]any, depth int) string {
	if len(schema) == 0 {
		return "any"
	}
	if enumSlice := asSlice(schema["enum"]); len(enumSlice) > 0 {
		limit := len(enumSlice)
		if limit > 10 {
			limit = 10
		}
		parts := make([]string, 0, limit)
		for i := 0; i < limit; i++ {
			b, err := marshalNoEscapeHTML(enumSlice[i])
			if err == nil {
				parts = append(parts, string(b))
			}
		}
		if len(parts) > 0 {
			return strings.Join(parts, "|")
		}
	}
	rawType := strings.ToLower(strings.TrimSpace(asString(schema["type"])))
	switch rawType {
	case "string", "integer", "number", "boolean":
		return rawType
	case "array":
		items := asMap(schema["items"])
		if depth >= 3 || len(items) == 0 {
			return "Array<any>"
		}
		return "Array<" + FormatTSType(items, depth+1) + ">"
	}
	props := asMap(schema["properties"])
	if rawType == "object" || len(props) > 0 {
		if depth >= 3 || len(props) == 0 {
			return "object"
		}
		reqSet := stringSetFromAnySlice(schema["required"])
		keys := sortedKeysOfMap(props)
		limit := len(keys)
		if limit > 12 {
			limit = 12
		}
		fields := make([]string, 0, limit+1)
		for i := 0; i < limit; i++ {
			k := keys[i]
			opt := "?"
			if reqSet[k] {
				opt = ""
			}
			fields = append(fields, fmt.Sprintf("%s%s: %s", k, opt, FormatTSType(asMap(props[k]), depth+1)))
		}
		if len(keys) > 12 {
			fields = append(fields, "...")
		}
		return "{" + strings.Join(fields, ", ") + "}"
	}
	if rawType != "" {
		return rawType
	}
	return "any"
}

// FormatToolSignatureV3 renders a 1-line TypeScript v3 tool signature with an optional SAFETY-checked doc comment.
func FormatToolSignatureV3(decl map[string]any) string {
	if len(decl) == 0 {
		return ""
	}
	name := strings.TrimSpace(asString(decl["name"]))
	rawParams := asMap(decl["parameters"])
	if len(rawParams) == 0 {
		rawParams = asMap(decl["parametersJsonSchema"])
	}
	props := asMap(rawParams["properties"])
	reqSet := stringSetFromAnySlice(rawParams["required"])
	keys := sortedKeysOfMap(props)
	// Put required keys first in deterministic order for clean readability
	sort.SliceStable(keys, func(i, j int) bool {
		ri, rj := reqSet[keys[i]], reqSet[keys[j]]
		if ri != rj {
			return ri
		}
		return keys[i] < keys[j]
	})
	limit := len(keys)
	if limit > 18 {
		limit = 18
	}
	argList := make([]string, 0, limit+1)
	for i := 0; i < limit; i++ {
		k := keys[i]
		opt := "?"
		if reqSet[k] {
			opt = ""
		}
		argList = append(argList, fmt.Sprintf("%s%s: %s", k, opt, FormatTSType(asMap(props[k]), 1)))
	}
	if len(keys) > 18 {
		argList = append(argList, "...")
	}
	base := fmt.Sprintf("- %s(%s)", name, strings.Join(argList, ", "))
	summary := sanitizeCompactDescription(asString(decl["description"]))
	if summary != "" {
		return base + " // " + summary
	}
	return base
}

// ToolSchemaEntry stores canonical parameter lookup tables for a declared tool.
type ToolSchemaEntry struct {
	Name               string
	CanonicalByLower   map[string]string
	CanonicalByCompact map[string]string
	AliasToCanonical   map[string]string
	PropSchemas        map[string]map[string]any
	Required           []string
}

// ToolSchemaIndex maps tool names to their declared schema entries.
type ToolSchemaIndex map[string]*ToolSchemaEntry

// BuildToolSchemaIndex indexes functionDeclarations for fast argument case/alias normalization and primitive type coercion.
func BuildToolSchemaIndex(toolDecls []map[string]any) ToolSchemaIndex {
	idx := make(ToolSchemaIndex, len(toolDecls))
	for _, decl := range toolDecls {
		name := strings.TrimSpace(asString(decl["name"]))
		if name == "" {
			continue
		}
		rawParams := asMap(decl["parameters"])
		if len(rawParams) == 0 {
			rawParams = asMap(decl["parametersJsonSchema"])
		}
		props := asMap(rawParams["properties"])
		entry := &ToolSchemaEntry{
			Name:               name,
			CanonicalByLower:   make(map[string]string, len(props)),
			CanonicalByCompact: make(map[string]string, len(props)),
			AliasToCanonical:   make(map[string]string, len(props)*2),
			PropSchemas:        make(map[string]map[string]any, len(props)),
		}
		for propName, rawSchema := range props {
			lower := strings.ToLower(propName)
			compact := nonAlnumRe.ReplaceAllString(lower, "")
			entry.CanonicalByLower[lower] = propName
			entry.CanonicalByCompact[compact] = propName
			sc := asMap(rawSchema)
			if sc == nil {
				sc = map[string]any{}
			}
			entry.PropSchemas[propName] = sc
			if aliases, ok := canonicalArgAliases[compact]; ok {
				for _, al := range aliases {
					alLow := strings.ToLower(al)
					entry.AliasToCanonical[alLow] = propName
					entry.AliasToCanonical[nonAlnumRe.ReplaceAllString(alLow, "")] = propName
				}
			}
		}
		for reqKey := range stringSetFromAnySlice(rawParams["required"]) {
			entry.Required = append(entry.Required, reqKey)
		}
		idx[name] = entry
	}
	return idx
}

func coerceSchemaMap(rawMap map[string]any, objSchema map[string]any) (map[string]any, int) {
	if rawMap == nil {
		return nil, 0
	}
	rawProps := asMap(objSchema["properties"])
	if len(rawProps) == 0 {
		return rawMap, 0
	}
	subEntry := BuildToolSchemaIndex([]map[string]any{
		{
			"name":       "__sub__",
			"parameters": objSchema,
		},
	})
	return CoerceToolArgs("__sub__", rawMap, subEntry)
}

func coercePrimitiveValue(val any, schema map[string]any) (any, bool) {
	if len(schema) == 0 {
		return val, false
	}
	expectedType := strings.ToLower(strings.TrimSpace(asString(schema["type"])))
	switch expectedType {
	case "integer":
		if s, ok := val.(string); ok {
			trimmed := strings.TrimSpace(s)
			if signedIntRe.MatchString(trimmed) {
				if n, err := strconv.ParseInt(trimmed, 10, 64); err == nil {
					return n, true
				}
			}
		}
	case "number":
		if s, ok := val.(string); ok {
			trimmed := strings.TrimSpace(s)
			if signedFloatRe.MatchString(trimmed) {
				if f, err := strconv.ParseFloat(trimmed, 64); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
					return f, true
				}
			}
		}
	case "boolean":
		if s, ok := val.(string); ok {
			low := strings.ToLower(strings.TrimSpace(s))
			if low == "true" {
				return true, true
			}
			if low == "false" {
				return false, true
			}
		}
	case "object":
		if s, ok := val.(string); ok {
			trimmed := strings.TrimSpace(s)
			if strings.HasPrefix(trimmed, "{") && strings.HasSuffix(trimmed, "}") {
				var parsed map[string]any
				if json.Unmarshal([]byte(trimmed), &parsed) == nil && parsed != nil {
					subMap, _ := coerceSchemaMap(parsed, schema)
					return subMap, true
				}
			}
		} else if m := asMap(val); m != nil {
			subMap, c := coerceSchemaMap(m, schema)
			if c > 0 {
				return subMap, true
			}
		}
	case "array":
		var arr []any
		fromString := false
		if s, ok := val.(string); ok {
			trimmed := strings.TrimSpace(s)
			if strings.HasPrefix(trimmed, "[") && strings.HasSuffix(trimmed, "]") {
				var parsed []any
				if json.Unmarshal([]byte(trimmed), &parsed) == nil && parsed != nil {
					arr = parsed
					fromString = true
				}
			}
		} else if sl := asSlice(val); sl != nil {
			arr = sl
		}
		if arr != nil {
			itemSchema := asMap(schema["items"])
			if len(itemSchema) > 0 {
				outArr := make([]any, len(arr))
				anyElemChanged := false
				for idx, elem := range arr {
					ce, ch := coercePrimitiveValue(elem, itemSchema)
					outArr[idx] = ce
					if ch {
						anyElemChanged = true
					}
				}
				if fromString || anyElemChanged {
					return outArr, true
				}
			} else if fromString {
				return arr, true
			}
		}
	case "string":
		switch v := val.(type) {
		case float64:
			return strconv.FormatFloat(v, 'f', -1, 64), true
		case int64:
			return strconv.FormatInt(v, 10), true
		case int:
			return strconv.Itoa(v), true
		case bool:
			if v {
				return "true", true
			}
			return "false", true
		}
	}
	return val, false
}

// CoerceToolArgs normalizes argument casing/aliases and coerces primitive stringified types against the tool's schema.
func CoerceToolArgs(toolName string, rawArgs map[string]any, schemaIndex ToolSchemaIndex) (map[string]any, int) {
	if rawArgs == nil {
		return map[string]any{}, 0
	}
	if len(schemaIndex) == 0 {
		return rawArgs, 0
	}
	toolSchema := schemaIndex[toolName]
	if toolSchema == nil || len(toolSchema.PropSchemas) == 0 {
		return rawArgs, 0
	}

	out := make(map[string]any, len(rawArgs))
	coercedCount := 0
	type kv struct {
		k string
		v any
	}
	var remaining []kv

	for k, v := range rawArgs {
		if propSchema, ok := toolSchema.PropSchemas[k]; ok {
			cv, changed := coercePrimitiveValue(v, propSchema)
			out[k] = cv
			if changed {
				coercedCount++
			}
		} else {
			remaining = append(remaining, kv{k: k, v: v})
		}
	}

	for _, item := range remaining {
		lower := strings.ToLower(item.k)
		compact := nonAlnumRe.ReplaceAllString(lower, "")
		mapped := toolSchema.CanonicalByLower[lower]
		if mapped == "" {
			mapped = toolSchema.CanonicalByCompact[compact]
		}
		if mapped == "" {
			mapped = toolSchema.AliasToCanonical[lower]
		}
		if mapped == "" {
			mapped = toolSchema.AliasToCanonical[compact]
		}
		if mapped != "" {
			if _, exists := out[mapped]; !exists {
				cv, _ := coercePrimitiveValue(item.v, toolSchema.PropSchemas[mapped])
				out[mapped] = cv
				coercedCount++
				continue
			}
		}
		out[item.k] = item.v
	}

	return out, coercedCount
}

// RepairJSONControlCharsInStrings escapes raw \n, \r, \t control characters inside quoted JSON string literals.
func RepairJSONControlCharsInStrings(str string) string {
	var b strings.Builder
	b.Grow(len(str) + 16)
	inString := false
	escaped := false
	for i := 0; i < len(str); i++ {
		ch := str[i]
		if inString {
			if escaped {
				b.WriteByte(ch)
				escaped = false
				continue
			}
			if ch == '\\' {
				b.WriteByte(ch)
				escaped = true
				continue
			}
			if ch == '"' {
				b.WriteByte(ch)
				inString = false
				continue
			}
			switch ch {
			case '\n':
				b.WriteString(`\n`)
			case '\r':
				b.WriteString(`\r`)
			case '\t':
				b.WriteString(`\t`)
			default:
				b.WriteByte(ch)
			}
		} else {
			if ch == '"' {
				inString = true
			}
			b.WriteByte(ch)
		}
	}
	return b.String()
}

// RepairLooseJSON repairs raw control chars inside strings and strips trailing commas outside strings (`{"a":1,}`).
func RepairLooseJSON(str string) string {
	step1 := RepairJSONControlCharsInStrings(str)
	var b strings.Builder
	b.Grow(len(step1))
	inString := false
	escaped := false
	for i := 0; i < len(step1); i++ {
		ch := step1[i]
		if inString {
			b.WriteByte(ch)
			if escaped {
				escaped = false
			} else if ch == '\\' {
				escaped = true
			} else if ch == '"' {
				inString = false
			}
			continue
		}
		if ch == '"' {
			inString = true
			b.WriteByte(ch)
			continue
		}
		if ch == ',' {
			j := i + 1
			for j < len(step1) && (step1[j] == ' ' || step1[j] == '\t' || step1[j] == '\r' || step1[j] == '\n') {
				j++
			}
			if j < len(step1) && (step1[j] == '}' || step1[j] == ']') {
				continue
			}
		}
		b.WriteByte(ch)
	}
	return b.String()
}

// BalancedJSONScan represents the result of scanning a balanced `{...}` or `[...]` value.
type BalancedJSONScan struct {
	Status    string // "complete" | "incomplete" | "invalid"
	JSONStart int
	JSONEnd   int
	InvalidAt int
}

// ScanBalancedJSONValue scans a balanced JSON object or array respecting quoted string literals and escape sequences.
func ScanBalancedJSONValue(str string, startOffset int) BalancedJSONScan {
	i := startOffset
	for i < len(str) && (str[i] == ' ' || str[i] == '\t' || str[i] == '\r' || str[i] == '\n') {
		i++
	}
	if i >= len(str) {
		return BalancedJSONScan{Status: "incomplete"}
	}
	first := str[i]
	if first != '{' && first != '[' {
		return BalancedJSONScan{Status: "invalid", InvalidAt: i}
	}
	jsonStart := i
	depth := 0
	inString := false
	escaped := false
	for ; i < len(str); i++ {
		ch := str[i]
		if inString {
			if escaped {
				escaped = false
			} else if ch == '\\' {
				escaped = true
			} else if ch == '"' {
				inString = false
			}
			continue
		}
		if ch == '"' {
			inString = true
		} else if ch == '{' || ch == '[' {
			depth++
		} else if ch == '}' || ch == ']' {
			depth--
			if depth == 0 {
				return BalancedJSONScan{Status: "complete", JSONStart: jsonStart, JSONEnd: i + 1}
			}
			if depth < 0 {
				return BalancedJSONScan{Status: "invalid", InvalidAt: i}
			}
		}
	}
	return BalancedJSONScan{Status: "incomplete"}
}

// SynthesizedFunctionCall represents a Gemini/CCPA native functionCall synthesized by Tool Bridge v3.
type SynthesizedFunctionCall struct {
	ID   string         `json:"id"`
	Name string         `json:"name"`
	Args map[string]any `json:"args"`
}

// ParsedToolCallsResult holds parsed tool calls along with repair, coercion, and control-sentinel telemetry.
type ParsedToolCallsResult struct {
	Calls               []SynthesizedFunctionCall
	Repaired            bool
	CoercedCount        int
	ControlSentinelSeen bool
}

func skipJSONWS(str string, idx int) int {
	for idx < len(str) && (str[idx] == ' ' || str[idx] == '\t' || str[idx] == '\r' || str[idx] == '\n') {
		idx++
	}
	return idx
}

func readJSONQuotedStringLiteral(str string, startQuoteIdx int) (val string, nextIdx int, complete bool) {
	if startQuoteIdx >= len(str) || str[startQuoteIdx] != '"' {
		return "", startQuoteIdx, false
	}
	var b strings.Builder
	escaped := false
	for i := startQuoteIdx + 1; i < len(str); i++ {
		ch := str[i]
		if escaped {
			b.WriteByte(ch)
			escaped = false
			continue
		}
		if ch == '\\' {
			escaped = true
			continue
		}
		if ch == '"' {
			return b.String(), i + 1, true
		}
		b.WriteByte(ch)
	}
	return b.String(), len(str), false
}

func skipBalancedJSONSubvalue(str string, idx int) (nextIdx int, complete bool) {
	idx = skipJSONWS(str, idx)
	if idx >= len(str) {
		return len(str), false
	}
	switch str[idx] {
	case '"':
		_, next, ok := readJSONQuotedStringLiteral(str, idx)
		return next, ok
	case '{', '[':
		sub := ScanBalancedJSONValue(str, idx)
		if sub.Status == "complete" {
			return sub.JSONEnd, true
		}
		return len(str), false
	default:
		for idx < len(str) {
			ch := str[idx]
			if ch == ',' || ch == '}' || ch == ']' || ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
				return idx, true
			}
			idx++
		}
		return len(str), false
	}
}

// IsControlSentinelJSONPrefix inspects the top-level JSON structure of a fenced tool block in a quote-aware manner,
// returning true immediately on chunk 1 for `turn_commit` / `turn_barrier` (including alphabetical `{"args":{"pad":...}`)
// while never false-positiving when a real workspace tool (`write_file`, `edit_file`, `call_mcp_tool`) mentions `"turn_commit"` inside string content.
func IsControlSentinelJSONPrefix(str string, allowPadArgHeuristic bool) bool {
	i := skipJSONWS(str, 0)
	if i >= len(str) || str[i] != '{' {
		return false
	}
	i++
	for i < len(str) {
		i = skipJSONWS(str, i)
		if i >= len(str) || str[i] == '}' {
			return false
		}
		if str[i] == ',' {
			i++
			continue
		}
		if str[i] != '"' {
			return false
		}
		key, nextIdx, ok := readJSONQuotedStringLiteral(str, i)
		if !ok {
			return false
		}
		i = skipJSONWS(str, nextIdx)
		if i >= len(str) || str[i] != ':' {
			return false
		}
		i = skipJSONWS(str, i+1)
		if i >= len(str) {
			return false
		}

		switch key {
		case "name", "tool":
			if str[i] != '"' {
				return false
			}
			val, _, valOK := readJSONQuotedStringLiteral(str, i)
			if !valOK {
				return false
			}
			trimmedVal := CanonicalToolName(val)
			return trimmedVal == TurnCommitToolName || trimmedVal == TurnBarrierToolName
		case "pad":
			if allowPadArgHeuristic {
				return true
			}
		case "args", "arguments", "parameters":
			if allowPadArgHeuristic && str[i] == '{' {
				j := skipJSONWS(str, i+1)
				if j < len(str) && str[j] == '"' {
					argKey, afterArgKey, argKeyOK := readJSONQuotedStringLiteral(str, j)
					if argKeyOK {
						k := skipJSONWS(str, afterArgKey)
						if k < len(str) && str[k] == ':' && argKey == "pad" {
							return true
						}
					}
				}
			}
		}

		afterSub, subOK := skipBalancedJSONSubvalue(str, i)
		if !subOK {
			return false
		}
		i = afterSub
	}
	return false
}

var extraBraceTrailingFieldPrefixes = []string{
	`"name"`,
	`"tool"`,
	`"id"`,
	`"args"`,
	`"arguments"`,
}

// TryRepairExtraClosingBraceJSON detects and repairs premature extra closing brace typos on tool-call objects
// such as `{"args":{"Path":"a.go"}},"name":"edit_file"}` where `ScanBalancedJSONValue` reaches depth 0 at the extra `}`.
func TryRepairExtraClosingBraceJSON(buf string, scan BalancedJSONScan) (repairedBuf string, repairedScan BalancedJSONScan, applied bool) {
	curBuf := buf
	curScan := scan
	anyApplied := false
	for pass := 0; pass < 2; pass++ {
		if curScan.Status != "complete" || curScan.JSONEnd <= curScan.JSONStart+1 || curScan.JSONStart >= len(curBuf) || curBuf[curScan.JSONStart] != '{' || curBuf[curScan.JSONEnd-1] != '}' {
			break
		}
		afterIdx := skipJSONWS(curBuf, curScan.JSONEnd)
		if afterIdx >= len(curBuf) || curBuf[afterIdx] != ',' {
			break
		}
		fieldIdx := skipJSONWS(curBuf, afterIdx+1)
		if fieldIdx >= len(curBuf) {
			return curBuf, BalancedJSONScan{Status: "incomplete"}, true
		}
		tail := curBuf[fieldIdx:]
		matchedFullField := false
		matchedPartialPrefix := false
		for _, pfx := range extraBraceTrailingFieldPrefixes {
			if strings.HasPrefix(tail, pfx) {
				colonIdx := skipJSONWS(tail, len(pfx))
				if colonIdx >= len(tail) {
					matchedPartialPrefix = true
				} else if tail[colonIdx] == ':' {
					matchedFullField = true
				}
				break
			}
			if len(tail) < len(pfx) && strings.HasPrefix(pfx, tail) {
				matchedPartialPrefix = true
				break
			}
		}
		if matchedPartialPrefix && !matchedFullField {
			return curBuf, BalancedJSONScan{Status: "incomplete"}, true
		}
		if !matchedFullField {
			break
		}
		curBuf = curBuf[:curScan.JSONEnd-1] + curBuf[curScan.JSONEnd:]
		curScan = ScanBalancedJSONValue(curBuf, 0)
		anyApplied = true
	}
	return curBuf, curScan, anyApplied
}

// TryExtractOpenJSONEssayToolCall inspects an unclosed (or closed) fenced JSON object for a complete
// top-level `name`/`tool` string and balanced `args`/`arguments`/`parameters` object followed by an
// in-progress top-level `"essay"` (or `"_essay"`) string literal with at least `minEssayChars` characters.
// Because the model is mid-string inside an unclosed JSON object and unclosed code fence, upstream EOS (`STOP`)
// and post-fence `<workspace_result>` role-play are syntactically impossible at cut time.
func TryExtractOpenJSONEssayToolCall(str string, minEssayChars int, allowedToolNames map[string]bool, schemaIndex ToolSchemaIndex) (*SynthesizedFunctionCall, int, bool) {
	if minEssayChars <= 0 {
		minEssayChars = 24
	}
	i := skipJSONWS(str, 0)
	if i >= len(str) || str[i] != '{' {
		return nil, 0, false
	}
	i++

	var haveName bool
	var nameVal string
	var idVal string
	var haveArgs bool
	var parsedArgs any

	for i < len(str) {
		i = skipJSONWS(str, i)
		if i >= len(str) || str[i] == '}' {
			return nil, 0, false
		}
		if str[i] == ',' {
			i++
			continue
		}
		if str[i] != '"' {
			return nil, 0, false
		}
		key, nextIdx, ok := readJSONQuotedStringLiteral(str, i)
		if !ok {
			return nil, 0, false
		}
		i = skipJSONWS(str, nextIdx)
		if i >= len(str) || str[i] != ':' {
			return nil, 0, false
		}
		i = skipJSONWS(str, i+1)
		if i >= len(str) {
			return nil, 0, false
		}

		switch key {
		case "name", "tool":
			if str[i] != '"' {
				return nil, 0, false
			}
			val, afterStr, strOK := readJSONQuotedStringLiteral(str, i)
			if !strOK {
				return nil, 0, false
			}
			nameVal = val
			haveName = true
			i = afterStr
			continue
		case "id":
			if str[i] != '"' {
				return nil, 0, false
			}
			val, afterStr, strOK := readJSONQuotedStringLiteral(str, i)
			if !strOK {
				return nil, 0, false
			}
			idVal = val
			i = afterStr
			continue
		case "args", "arguments", "parameters":
			if str[i] == '{' {
				sub := ScanBalancedJSONValue(str, i)
				if sub.Status != "complete" {
					return nil, 0, false
				}
				rawSub := str[sub.JSONStart:sub.JSONEnd]
				var m map[string]any
				if json.Unmarshal([]byte(rawSub), &m) != nil {
					if json.Unmarshal([]byte(RepairLooseJSON(rawSub)), &m) != nil || m == nil {
						return nil, 0, false
					}
				}
				parsedArgs = m
				haveArgs = true
				i = sub.JSONEnd
				continue
			} else if str[i] == '"' {
				val, afterStr, strOK := readJSONQuotedStringLiteral(str, i)
				if !strOK {
					return nil, 0, false
				}
				parsedArgs = val
				haveArgs = true
				i = afterStr
				continue
			}
			return nil, 0, false
		case "essay", "_essay":
			if !haveName || str[i] != '"' {
				return nil, 0, false
			}
			contentLen := len(str) - (i + 1)
			if contentLen < minEssayChars {
				return nil, 0, false
			}
			candidate := map[string]any{
				"name": nameVal,
			}
			if idVal != "" {
				candidate["id"] = idVal
			}
			if haveArgs && parsedArgs != nil {
				if m, okM := parsedArgs.(map[string]any); okM {
					candidate["args"] = m
				} else {
					candidate["arguments"] = parsedArgs
				}
			} else {
				candidate["args"] = map[string]any{}
			}
			fc, coerced := normalizeSingleCallCandidate(candidate, allowedToolNames, schemaIndex)
			if fc == nil {
				return nil, 0, false
			}
			return fc, coerced, true
		default:
			afterSub, subOK := skipBalancedJSONSubvalue(str, i)
			if !subOK {
				return nil, 0, false
			}
			i = afterSub
		}
	}
	return nil, 0, false
}

func randomRelayToolCallID() string {
	var buf [10]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "toolu_relay_fallback"
	}
	return "toolu_relay_" + hex.EncodeToString(buf[:])
}

func normalizeSingleCallCandidate(item map[string]any, allowedToolNames map[string]bool, schemaIndex ToolSchemaIndex) (*SynthesizedFunctionCall, int) {
	if len(item) == 0 {
		return nil, 0
	}
	rawName := strings.TrimSpace(asString(item["name"]))
	if rawName == "" {
		rawName = strings.TrimSpace(asString(item["tool"]))
	}
	canonName := CanonicalToolName(rawName)
	if canonName == "" || canonName == TurnCommitToolName || canonName == TurnBarrierToolName {
		return nil, 0
	}
	if len(allowedToolNames) > 0 {
		if !allowedToolNames[rawName] {
			if !allowedToolNames[canonName] {
				return nil, 0
			}
			rawName = canonName
		}
	} else {
		rawName = canonName
	}
	rawArgs := map[string]any{}
	if m := asMap(item["args"]); m != nil {
		rawArgs = m
	} else if m := asMap(item["arguments"]); m != nil {
		rawArgs = m
	} else if m := asMap(item["parameters"]); m != nil {
		rawArgs = m
	} else if argStr := asString(item["arguments"]); argStr != "" {
		var parsed map[string]any
		if json.Unmarshal([]byte(RepairLooseJSON(argStr)), &parsed) == nil && parsed != nil {
			rawArgs = parsed
		}
	}
	coercedArgs, coercedCount := CoerceToolArgs(rawName, rawArgs, schemaIndex)
	id := strings.TrimSpace(asString(item["id"]))
	if id == "" {
		id = randomRelayToolCallID()
	}
	return &SynthesizedFunctionCall{
		ID:   id,
		Name: rawName,
		Args: coercedArgs,
	}, coercedCount
}

// ParseToolCallsFromJSON parses a single tool call, parallel tool call array, or `{tool_calls:[...]}`.
func ParseToolCallsFromJSON(jsonText string, allowedToolNames map[string]bool, schemaIndex ToolSchemaIndex, strictJSONFallback bool) ParsedToolCallsResult {
	trimmed := strings.TrimSpace(jsonText)
	if trimmed == "" {
		return ParsedToolCallsResult{}
	}
	var parsed any
	repaired := false
	if err := json.Unmarshal([]byte(trimmed), &parsed); err != nil {
		if err2 := json.Unmarshal([]byte(RepairLooseJSON(trimmed)), &parsed); err2 != nil {
			return ParsedToolCallsResult{}
		}
		repaired = true
	}

	var items []map[string]any
	switch v := parsed.(type) {
	case []any:
		for _, elem := range v {
			if m := asMap(elem); m != nil {
				items = append(items, m)
			} else if strictJSONFallback {
				return ParsedToolCallsResult{}
			}
		}
	case map[string]any:
		if tc := asSlice(v["tool_calls"]); tc != nil {
			for _, elem := range tc {
				if m := asMap(elem); m != nil {
					items = append(items, m)
				}
			}
		} else if cs := asSlice(v["calls"]); cs != nil {
			for _, elem := range cs {
				if m := asMap(elem); m != nil {
					items = append(items, m)
				}
			}
		} else {
			items = []map[string]any{v}
		}
	}

	if len(items) == 0 {
		return ParsedToolCallsResult{}
	}

	var calls []SynthesizedFunctionCall
	totalCoerced := 0
	controlSentinelSeen := false
	for _, item := range items {
		rawItemName := CanonicalToolName(asString(item["name"]))
		if rawItemName == "" {
			rawItemName = CanonicalToolName(asString(item["tool"]))
		}
		if rawItemName == TurnCommitToolName || rawItemName == TurnBarrierToolName {
			controlSentinelSeen = true
			continue
		}
		if strictJSONFallback {
			if strings.TrimSpace(asString(item["name"])) == "" {
				return ParsedToolCallsResult{}
			}
			_, hasArgs := item["args"]
			_, hasArguments := item["arguments"]
			if !hasArgs && !hasArguments {
				return ParsedToolCallsResult{}
			}
			for k := range item {
				if k != "name" && k != "args" && k != "arguments" && k != "id" {
					return ParsedToolCallsResult{}
				}
			}
		}
		fc, cCount := normalizeSingleCallCandidate(item, allowedToolNames, schemaIndex)
		if fc == nil {
			if strictJSONFallback {
				return ParsedToolCallsResult{}
			}
			continue
		}
		calls = append(calls, *fc)
		totalCoerced += cCount
	}
	if len(calls) == 0 {
		return ParsedToolCallsResult{ControlSentinelSeen: controlSentinelSeen}
	}
	return ParsedToolCallsResult{
		Calls:               calls,
		Repaired:            repaired,
		CoercedCount:        totalCoerced,
		ControlSentinelSeen: controlSentinelSeen,
	}
}
