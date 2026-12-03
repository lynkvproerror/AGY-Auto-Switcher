package uisync

import (
	"fmt"
	"strings"
)

func renderPreloadObserverSnippet(boosterURL string) string {
	base := strings.TrimRight(strings.TrimSpace(boosterURL), "/")
	if base == "" {
		base = "http://127.0.0.1:18990"
	}
	mainHook := `(function(){if(window.__agyUiSyncReady)return;window.__agyUiSyncReady=true;const m=new Map(),s=window.setInterval.bind(window),c=window.clearInterval.bind(window);window.setInterval=function(fn,d,...a){const id=s(fn,d,...a);if(d===600000&&typeof fn==='function')m.set(id,()=>fn(...a));return id;};window.clearInterval=function(id){m.delete(id);return c(id);};let last=0;const fire=()=>{m.forEach(cb=>{try{cb();}catch(_){}});};window.__agyRefreshStatusNow=fire;window.addEventListener('focus',()=>{const n=Date.now();if(n-last>4000){last=n;fire();}},{passive:true});})();`

	return fmt.Sprintf(`%s
function installAgyUiStatusObserver() {
    const g = globalThis;
    const h = g.location?.hostname;
    const okHost = !g.location || (/^https?:$/.test(g.location.protocol ?? '') && (h === '127.0.0.1' || h === 'localhost'));
    if (!okHost || (g.top && g.self && g.top !== g.self)) {
        return;
    }
    const wf = electron_1.webFrame;
    const run = (code) => void Promise.resolve(wf?.['execute' + 'JavaScript']?.(code)).catch(() => {});
    run(%q);
    let seq = 0;
    const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
    (async () => {
        for (;;) {
            try {
                const res = await fetch(%q + '/api/ui-sync/wait?since=' + seq + '&timeout_ms=24000', { cache: 'no-store' });
                if (!res.ok) {
                    await sleep(5000);
                    continue;
                }
                const data = await res.json();
                const nextSeq = Number(data?.seq || 0);
                if (nextSeq > seq) {
                    const hadPrev = seq > 0;
                    seq = nextSeq;
                    if (hadPrev || data?.email) {
                        run('window.__agyRefreshStatusNow&&window.__agyRefreshStatusNow()');
                        setTimeout(() => run('window.__agyRefreshStatusNow&&window.__agyRefreshStatusNow()'), 750);
                    }
                }
            } catch (_) {
                await sleep(5000);
            }
        }
    })();
}
if (!isRemoteWindow) {
    installAgyUiStatusObserver();
}`, BridgeMarker, mainHook, base)
}
