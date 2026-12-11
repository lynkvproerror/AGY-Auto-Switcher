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
	mainHook := `(function(){if(window.__agyUiSyncReady)return;window.__agyUiSyncReady=true;const m=new Map(),s=window.setInterval.bind(window),c=window.clearInterval.bind(window);const pre=(em)=>typeof window.__agyEnsureOnboardingSync==='function'?Promise.resolve(window.__agyEnsureOnboardingSync(em)).catch(()=>{}):Promise.resolve();const rdVar=(b,i)=>{let v=0,sh=0;while(i<b.length&&sh<=28){const x=b[i++];v|=(x&127)<<sh;if((x&128)===0)return{v:v>>>0,i};sh+=7;}return null;};const skipField=(b,i,w)=>{if(w===0){const r=rdVar(b,i);return r?r.i:-1;}if(w===1)return i+8<=b.length?i+8:-1;if(w===2){const r=rdVar(b,i);return r&&r.i+r.v<=b.length?r.i+r.v:-1;}if(w===5)return i+4<=b.length?i+4:-1;return -1;};const parseProtoStatusEmail=(u)=>{let i=0;while(i<u.length){const t=rdVar(u,i);if(!t)break;i=t.i;const w=t.v&7,fn=t.v>>>3;if(fn===1&&w===2){const l=rdVar(u,i);if(!l||l.i+l.v>u.length)break;const sub=u.subarray(l.i,l.i+l.v);let j=0;while(j<sub.length){const t2=rdVar(sub,j);if(!t2)break;j=t2.i;const w2=t2.v&7,fn2=t2.v>>>3;if(fn2===7&&w2===2){const l2=rdVar(sub,j);if(!l2||l2.i+l2.v>sub.length)break;const s2=new TextDecoder('utf-8').decode(sub.subarray(l2.i,l2.i+l2.v)).trim();return s2.indexOf('@')!==-1?s2:'';}j=skipField(sub,j,w2);if(j<0)break;}i=l.i+l.v;}else{i=skipField(u,i,w);if(i<0)break;}}return '';};const extractStatusEmail=async(clone)=>{const ct=String(clone.headers&&clone.headers.get?clone.headers.get('content-type')||'':'').toLowerCase();if(ct.indexOf('json')!==-1){const d=await clone.json();const e=d&&d.userStatus&&typeof d.userStatus.email==='string'?d.userStatus.email.trim():'';return e.indexOf('@')!==-1?e:'';}const ab=await clone.arrayBuffer();return parseProtoStatusEmail(new Uint8Array(ab));};if(typeof window.fetch==='function'){const origFetch=window.fetch.bind(window);window.fetch=function(input,init){const u=typeof input==='string'?input:(input&&typeof input.url==='string'?input.url:'');if(u.indexOf('/GetUserStatus')===-1)return origFetch(input,init);return origFetch(input,init).then(async(res)=>{try{if(res&&res.ok&&typeof res.clone==='function'){const em=await extractStatusEmail(res.clone());await pre(em||undefined);}}catch(_){}return res;});};}window.setInterval=function(fn,d,...a){if(d===600000&&typeof fn==='function'){const rawCb=()=>fn(...a);const guarded=()=>{pre().then(()=>{try{rawCb();}catch(_){}});};const id=s(guarded,d);m.set(id,rawCb);return id;}return s(fn,d,...a);};window.clearInterval=function(id){m.delete(id);return c(id);};let last=0;const fire=()=>{m.forEach(cb=>{try{cb();}catch(_){}});};window.__agyRefreshStatusNow=fire;window.addEventListener('focus',()=>{const n=Date.now();if(n-last>4000){last=n;pre().then(()=>fire());}},{passive:true});})();`

	return fmt.Sprintf(`%s
function installAgyUiStatusObserver() {
    const g = globalThis;
    const h = g.location?.hostname;
    const okHost = !g.location || (/^https?:$/.test(g.location.protocol ?? '') && (h === '127.0.0.1' || h === 'localhost'));
    if (!okHost || (g.top && g.self && g.top !== g.self)) {
        return;
    }
    const base = %q;
    let cachedEmail = '';
    let cachedTos = 'false';
    try {
        void Promise.resolve(electron_1.ipcRenderer.invoke?.('storage:get-items'))
            .then((items) => {
                const v = items && typeof items === 'object'
                    ? (items['agy.onboarding.lastLoginIsGcpTos'] ?? items['jetski.onboarding.lastLoginIsGcpTos'])
                    : undefined;
                if (v === 'true' || v === 'false') {
                    cachedTos = v;
                }
            })
            .catch(() => {});
        electron_1.ipcRenderer.on?.('storage:changed', (_e, ch) => {
            const v = ch && typeof ch === 'object' ? ch['agy.onboarding.lastLoginIsGcpTos'] : undefined;
            if (v === 'true' || v === 'false') {
                cachedTos = v;
            }
        });
    } catch (_) {}
    const syncOnboardingStorage = async (rawEmail, preserveCase) => {
        const trimmed = typeof rawEmail === 'string' ? rawEmail.trim() : '';
        const norm = preserveCase ? trimmed : trimmed.toLowerCase();
        if (!norm || !norm.includes('@')) {
            return false;
        }
        cachedEmail = norm;
        try {
            await electron_1.ipcRenderer.invoke('storage:update-items', {
                'agy.onboarding.lastLoginUsername': norm,
                'agy.onboarding.lastLoginIsGcpTos': cachedTos === 'true' ? 'true' : 'false',
                'jetski.onboarding.lastLoginUsername': null,
                'jetski.onboarding.lastLoginIsGcpTos': null,
            });
            return true;
        } catch (_) {
            return false;
        }
    };
    const ensurePreRefreshSync = async (hintEmail) => {
        if (typeof hintEmail === 'string' && hintEmail.trim().includes('@')) {
            await syncOnboardingStorage(hintEmail, true);
            return;
        }
        let em = cachedEmail;
        try {
            const ctl = typeof AbortController === 'function' ? new AbortController() : null;
            const tid = ctl ? setTimeout(() => ctl.abort(), 220) : null;
            const res = await fetch(base + '/api/ui-sync/wait?since=0&timeout_ms=150', {
                cache: 'no-store',
                signal: ctl ? ctl.signal : undefined,
            });
            if (tid) {
                clearTimeout(tid);
            }
            if (res.ok) {
                const data = await res.json();
                if (typeof data?.email === 'string' && data.email.trim()) {
                    em = data.email.trim().toLowerCase();
                }
            }
        } catch (_) {}
        if (em) {
            await syncOnboardingStorage(em, cachedEmail === em);
        }
    };
    try {
        if (electron_1.contextBridge?.exposeInMainWorld) {
            electron_1.contextBridge.exposeInMainWorld('__agyEnsureOnboardingSync', (em) => ensurePreRefreshSync(em));
        } else {
            g.__agyEnsureOnboardingSync = (em) => ensurePreRefreshSync(em);
        }
    } catch (_) {
        try { g.__agyEnsureOnboardingSync = (em) => ensurePreRefreshSync(em); } catch (__) {}
    }
    const wf = electron_1.webFrame;
    const run = (code) => void Promise.resolve(wf?.['execute' + 'JavaScript']?.(code)).catch(() => {});
    run(%q);
    let seq = 0;
    const sleep = (ms) => new Promise((r) => setTimeout(r, ms));
    (async () => {
        for (;;) {
            try {
                const res = await fetch(base + '/api/ui-sync/wait?since=' + seq + '&timeout_ms=24000', { cache: 'no-store' });
                if (!res.ok) {
                    await sleep(5000);
                    continue;
                }
                const data = await res.json();
                const nextSeq = Number(data?.seq || 0);
                if (!(nextSeq > 0)) {
                    await sleep(1000);
                    continue;
                }
                if (nextSeq > 0 && nextSeq !== seq) {
                    const hadPrev = seq > 0;
                    seq = nextSeq;
                    if (data?.email) {
                        await syncOnboardingStorage(data.email);
                    }
                    if (hadPrev || data?.email) {
                        run('window.__agyRefreshStatusNow&&window.__agyRefreshStatusNow()');
                        setTimeout(async () => {
                            if (cachedEmail) {
                                await syncOnboardingStorage(cachedEmail, true);
                            }
                            run('window.__agyRefreshStatusNow&&window.__agyRefreshStatusNow()');
                        }, 750);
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
}`, BridgeMarker, base, mainHook)
}
