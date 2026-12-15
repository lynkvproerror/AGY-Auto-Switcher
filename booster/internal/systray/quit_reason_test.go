package systray

import "testing"

func TestDispatchQuitPrefersReason(t *testing.T) {
	var legacy int
	var got string
	dispatchQuit(Config{OnQuit: func() { legacy++ }, OnQuitReason: func(r string) { got = r }}, QuitReasonWMClose)
	if got != QuitReasonWMClose || legacy != 0 {
		t.Fatalf("got=%q legacy=%d", got, legacy)
	}
	dispatchQuit(Config{OnQuit: func() { legacy++ }}, QuitReasonTrayMenu)
	if legacy != 1 {
		t.Fatalf("legacy fallback not called")
	}
	dispatchQuit(Config{}, QuitReasonEndSession) // must not panic
}
