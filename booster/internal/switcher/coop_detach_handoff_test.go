package switcher_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"as-oauth-booster/internal/ccpaproxy"
	"as-oauth-booster/internal/switcher"
	"as-oauth-booster/internal/vault"
)

func TestCoopDetachHandoff_HandsOffDirectlyToLiveBypassQuotaRelayIn0ms_AndFallsBackToGoogleWhenRelayStopped(t *testing.T) {
	relayAlive := true
	relaySrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !relayAlive {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		if r.Method == http.MethodGet && r.URL.Path == "/healthz" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"ok":true,"port":18995,"mountPrefix":"/cloudcode-pa","toolMode":"native_tool_pad"}`))
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer relaySrv.Close()

	var boundTargetURL string
	eng := switcher.NewEngine(switcher.EngineDeps{
		WriteCredentials: func(_ vault.StoredCredential) error { return nil },
		ForceBindCloudCodeURL: func(_ context.Context, cloudCodeURL string) ([]uint32, error) {
			boundTargetURL = cloudCodeURL
			return []uint32{101, 102}, nil
		},
	})
	_ = eng.AttachNewCloudCodeProxyWithRelay("https://daily-cloudcode-pa.sandbox.googleapis.com", []string{relaySrv.URL})

	// 1. Detach while BypassQuota Relay is LIVE -> MUST hand off in 0ms directly to Relay's mount URL!
	eng.DetachCloudCodeProxy(context.Background())
	wantRelayMount := relaySrv.URL + "/cloudcode-pa"
	if boundTargetURL != wantRelayMount {
		t.Fatalf("expected 0ms detach handoff directly to live BypassQuota Relay %q, got %q", wantRelayMount, boundTargetURL)
	}

	// 2. Detach when BypassQuota Relay is STOPPED -> MUST restore Google's default Cloud Code URL cleanly!
	relayAlive = false
	boundTargetURL = ""
	eng.DetachCloudCodeProxy(context.Background())
	if boundTargetURL != ccpaproxy.DefaultUpstreamBaseURL {
		t.Fatalf("expected detach fallback to Google direct %q when Relay is stopped, got %q", ccpaproxy.DefaultUpstreamBaseURL, boundTargetURL)
	}
}
