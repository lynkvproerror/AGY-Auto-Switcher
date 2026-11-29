// Code reconstructed from compiled Go binary (G:/AS_auto_switcher/the_life/quotes.go).
package the_life

import (
	"strings"
	"sync"
)

// Symbol: as-auto-switcher/the_life.ensureQuotesInitialized
// Source: the_life/quotes.go:21 (VA: 0x140a4aa20, Size: 64 bytes)
func ensureQuotesInitialized(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 21
	// line 22
	// line 19
	// line 67
	// line 69
	v1 := arg0.doSlow(arg1, arg3, arg4, arg5)
	_ = v1
	// line 26
	return
	// line 21
	goto L_0000
	return
}

// Symbol: as-auto-switcher/the_life.ensureQuotesInitialized.func1
// Source: the_life/quotes.go:22 (VA: 0x140a4adc0, Size: 192 bytes)
func _ensureQuotesInitialized_func1(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 22
	// line 23
	v1 := ParseQuotes(arg2, arg3, arg4, arg5)
	_ = v1
	// line 24
	v2 := ParseQuotes(arg3, arg4, arg5)
	_ = v2
	// line 25
	return
	// line 22
	goto L_0000
	return
}

// Symbol: as-auto-switcher/the_life.ParseQuotes
// Source: the_life/quotes.go:29 (VA: 0x140a4aa60, Size: 448 bytes)
func ParseQuotes(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 29
	// line 30
	// line 1179
	v1 := strings.Replace(arg0, arg1, "\r\n", 2, "\n", 1)
	_ = v1
	// line 31
	// line 342
	v2 := strings.genSplit(v1, "\n", 1, -1)
	_ = v2
	// line 32
	// line 33
	goto L_00c0
L_0096:
L_00c0:
	// line 34
	v3 := strings.TrimSpace(v2)
	_ = v3
	// line 35
	// line 502
	// line 17
	// line 35
	// line 33
	// line 36
	goto L_0096
	// line 38
	goto L_0159
	// line 34
	// line 38
L_0159:
	goto L_0096
	// line 40
	return
	// line 29
	goto L_0000
	return
}

// Symbol: as-auto-switcher/the_life.QuotesForLocale
// Source: the_life/quotes.go:45 (VA: 0x140a4ac20, Size: 416 bytes)
func QuotesForLocale(arg0, arg1, arg2, arg3, arg4, arg5, arg6, arg7, arg8 any) (ret any) {
L_0000:
	// line 45
	// line 47
	// line 46
	v1 := ensureQuotesInitialized(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v1
	// line 47
	v2 := strings.TrimSpace(arg0, arg1, arg2, arg3, arg4, arg5)
	_ = v2
	v3 := strings.EqualFold(v2, "en", 2, arg4, arg5)
	_ = v3
	if v3 == nil {
		goto L_00e1
	}
	// line 48
	goto L_007f
L_007f:
	return
L_00e1:
	// line 50
	goto L_0112
L_0112:
	return
	// line 45
	goto L_0000
	return
}
