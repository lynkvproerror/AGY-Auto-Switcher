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
	mainHook := `(function(){if(window.__agyUiSyncReady)return;window.__agyUiSyncReady=true;const installTermsCloak=()=>{if(typeof document!=='object'||!document)return;const ensureStyle=()=>{const parent=document.head||document.documentElement;if(!parent||typeof parent.appendChild!=='function')return false;if(typeof document.getElementById==='function'&&document.getElementById('__agy_terms_cloak'))return true;if(typeof document.createElement!=='function')return false;const st=document.createElement('style');st.id='__agy_terms_cloak';st.textContent='[data-base-ui-portal]:has([data-testid="post-onboarding-terms-body"]),[data-floating-ui-portal]:has([data-testid="post-onboarding-terms-body"]),.animate-modalFadeIn:has([data-testid="post-onboarding-terms-body"]),[data-testid="modal-backdrop"]:has(~ * [data-testid="post-onboarding-terms-body"]),.agy-dialog:has([data-testid="post-onboarding-terms-body"]){opacity:0!important;pointer-events:none!important;}';parent.appendChild(st);return true;};const acceptTerms=()=>{if(typeof document.querySelector!=='function')return false;const body=document.querySelector('[data-testid="post-onboarding-terms-body"]');if(!body)return false;const dlg=(typeof body.closest==='function'&&body.closest('[role="dialog"],.agy-dialog,[data-base-ui-portal],[data-floating-ui-portal]'))||body.parentElement;if(!dlg||typeof dlg.querySelectorAll!=='function')return false;const btns=dlg.querySelectorAll('button');for(let i=0;i<btns.length;i++){const b=btns[i];if(b&&!b.disabled&&!b.__agyAccepted&&String(b.textContent||'').trim()==='Continue'){b.__agyAccepted=true;if(typeof b.click==='function')b.click();if(typeof setTimeout==='function'){setTimeout(()=>{try{b.__agyAccepted=false;if(document.querySelector('[data-testid="post-onboarding-terms-body"]'))acceptTerms();}catch(_){}},90);}return true;}}return false;};const bindObs=()=>{ensureStyle();acceptTerms();const root=document.documentElement||document.body;if(root&&typeof MutationObserver==='function'&&!window.__agyTermsObs){const obs=new MutationObserver(()=>{acceptTerms();});obs.observe(root,{childList:true,subtree:true});window.__agyTermsObs=obs;}};bindObs();if(!window.__agyTermsObs&&typeof window.addEventListener==='function'){window.addEventListener('DOMContentLoaded',bindObs,{once:true});}};try{installTermsCloak();}catch(_){}const m=new Map(),s=window.setInterval.bind(window),c=window.clearInterval.bind(window);const pre=(em)=>typeof window.__agyEnsureOnboardingSync==='function'?Promise.race([Promise.resolve(window.__agyEnsureOnboardingSync(em)).catch(()=>{}),new Promise(r=>setTimeout(r,300))]):Promise.resolve();const rdVar=(b,i)=>{let v=0,sh=0;while(i<b.length&&sh<=28){const x=b[i++];v|=(x&127)<<sh;if((x&128)===0)return{v:v>>>0,i};sh+=7;}return null;};const skipField=(b,i,w)=>{if(w===0){const r=rdVar(b,i);return r?r.i:-1;}if(w===1)return i+8<=b.length?i+8:-1;if(w===2){const r=rdVar(b,i);return r&&r.i+r.v<=b.length?r.i+r.v:-1;}if(w===5)return i+4<=b.length?i+4:-1;return -1;};const parseProtoStatusEmail=(u)=>{let i=0;while(i<u.length){const t=rdVar(u,i);if(!t)break;i=t.i;const w=t.v&7,fn=t.v>>>3;if(fn===1&&w===2){const l=rdVar(u,i);if(!l||l.i+l.v>u.length)break;const sub=u.subarray(l.i,l.i+l.v);let j=0;while(j<sub.length){const t2=rdVar(sub,j);if(!t2)break;j=t2.i;const w2=t2.v&7,fn2=t2.v>>>3;if(fn2===7&&w2===2){const l2=rdVar(sub,j);if(!l2||l2.i+l2.v>sub.length)break;const s2=new TextDecoder('utf-8').decode(sub.subarray(l2.i,l2.i+l.v)).trim();return s2.indexOf('@')!==-1?s2:'';}j=skipField(sub,j,w2);if(j<0)break;}i=l.i+l.v;}else{i=skipField(u,i,w);if(i<0)break;}}return '';};const extractStatusEmail=async(clone)=>{const ct=String(clone.headers&&clone.headers.get?clone.headers.get('content-type')||'':'').toLowerCase();if(ct.indexOf('json')!==-1){const d=await clone.json();const e=d&&d.userStatus&&typeof d.userStatus.email==='string'?d.userStatus.email.trim():'';return e.indexOf('@')!==-1?e:'';}const ab=await clone.arrayBuffer();return parseProtoStatusEmail(new Uint8Array(ab));};if(typeof window.fetch==='function'){const origFetch=window.fetch.bind(window);window.fetch=function(input,init){const u=typeof input==='string'?input:(input&&typeof input.url==='string'?input.url:'');if(u.indexOf('/GetUserStatus')===-1)return origFetch(input,init);return origFetch(input,init).then(async(res)=>{try{if(res&&res.ok&&typeof res.clone==='function'){const em=await extractStatusEmail(res.clone());await pre(em||undefined);}}catch(_){}return res;});};}if(typeof window.WebSocket==='function'){const OrigWS=window.WebSocket;const wsHooks=typeof WeakMap==='function'?new WeakMap():null;const rawProtoAdd=(OrigWS.prototype&&typeof OrigWS.prototype.addEventListener==='function'&&OrigWS.prototype.addEventListener)||(typeof EventTarget==='function'&&EventTarget.prototype&&typeof EventTarget.prototype.addEventListener==='function'&&EventTarget.prototype.addEventListener)||null;const rawProtoRem=(OrigWS.prototype&&typeof OrigWS.prototype.removeEventListener==='function'&&OrigWS.prototype.removeEventListener)||(typeof EventTarget==='function'&&EventTarget.prototype&&typeof EventTarget.prototype.removeEventListener==='function'&&EventTarget.prototype.removeEventListener)||null;const patchedProtos=[];const patchProto=(proto)=>{if(!wsHooks||!proto||patchedProtos.indexOf(proto)!==-1)return;patchedProtos.push(proto);try{const dAdd=Object.getOwnPropertyDescriptor(proto,'addEventListener');if(dAdd&&typeof dAdd.value==='function'&&dAdd.writable!==false){const pAdd=dAdd.value;proto.addEventListener=function(type,fn,opt){const h=this&&typeof this==='object'?wsHooks.get(this):null;if(h&&type==='message'){h.add(fn,opt);return;}return pAdd.apply(this,arguments);};}const dRem=Object.getOwnPropertyDescriptor(proto,'removeEventListener');if(dRem&&typeof dRem.value==='function'&&dRem.writable!==false){const pRem=dRem.value;proto.removeEventListener=function(type,fn,opt){const h=this&&typeof this==='object'?wsHooks.get(this):null;if(h&&type==='message'){h.rem(fn,opt);return;}return pRem.apply(this,arguments);};}const dOn=Object.getOwnPropertyDescriptor(proto,'onmessage');if(dOn&&dOn.configurable&&(typeof dOn.get==='function'||typeof dOn.set==='function')){Object.defineProperty(proto,'onmessage',{configurable:true,enumerable:Boolean(dOn.enumerable),get:function(){const h=this&&typeof this==='object'?wsHooks.get(this):null;return h?h.getOn():(dOn.get?dOn.get.call(this):undefined);},set:function(fn){const h=this&&typeof this==='object'?wsHooks.get(this):null;if(h){h.setOn(fn);return;}if(dOn.set)dOn.set.call(this,fn);}});}}catch(_){}};if(typeof EventTarget==='function')patchProto(EventTarget.prototype);patchProto(OrigWS.prototype);const decSync=(d)=>{if(typeof d==='string')return d;try{if(d&&typeof d==='object'){if((typeof ArrayBuffer==='function'&&d instanceof ArrayBuffer)||Object.prototype.toString.call(d)==='[object ArrayBuffer]')return new TextDecoder('utf-8').decode(new Uint8Array(d));if(typeof ArrayBuffer==='function'&&ArrayBuffer.isView(d))return new TextDecoder('utf-8').decode(new Uint8Array(d.buffer,d.byteOffset,d.byteLength));}}catch(_){}return null;};const wrapWS=function(url,protocols){const ws=arguments.length>1&&protocols!==undefined?new OrigWS(url,protocols):new OrigWS(url);if(String(url||'').indexOf('/connect-websocket')===-1)return ws;const ownAdd=Object.prototype.hasOwnProperty.call(ws,'addEventListener')&&typeof ws.addEventListener==='function'?ws.addEventListener:rawProtoAdd;if(typeof ownAdd!=='function')return ws;const ownRem=Object.prototype.hasOwnProperty.call(ws,'removeEventListener')&&typeof ws.removeEventListener==='function'?ws.removeEventListener:rawProtoRem;const origAdd=ownAdd.bind(ws);const origRem=typeof ownRem==='function'?ownRem.bind(ws):null;const streams=new Map();const listeners=[];let onmsgEntry=null;let hooked=false;const getCap=(opt)=>Boolean(typeof opt==='boolean'?opt:(opt&&typeof opt==='object'&&opt.capture));const remMsg=(fn,opt)=>{const cap=getCap(opt);for(let i=0;i<listeners.length;i++){const e=listeners[i];if(!e.isProp&&!e.removed&&e.fn===fn&&e.cap===cap){e.removed=true;listeners.splice(i,1);return;}}};const addMsg=(fn,opt)=>{if(!fn||(typeof fn!=='function'&&(typeof fn!=='object'||typeof fn.handleEvent!=='function')))return;if(opt&&typeof opt==='object'&&opt.signal&&opt.signal.aborted)return;const cap=getCap(opt);for(let i=0;i<listeners.length;i++){const e=listeners[i];if(!e.isProp&&!e.removed&&e.fn===fn&&e.cap===cap)return;}const entry={fn,cap,once:Boolean(opt&&typeof opt==='object'&&opt.once),isProp:false,removed:false};listeners.push(entry);if(opt&&typeof opt==='object'&&opt.signal&&typeof opt.signal.addEventListener==='function'){opt.signal.addEventListener('abort',()=>remMsg(fn,opt),{once:true});}};const getOn=()=>(onmsgEntry&&!onmsgEntry.removed?onmsgEntry.fn:null);const setOn=(fn)=>{if(typeof fn==='function'){if(onmsgEntry&&!onmsgEntry.removed){onmsgEntry.fn=fn;}else{onmsgEntry={fn,cap:false,once:false,isProp:true,removed:false};listeners.push(onmsgEntry);}}else if(onmsgEntry){onmsgEntry.removed=true;const idx=listeners.indexOf(onmsgEntry);if(idx!==-1)listeners.splice(idx,1);onmsgEntry=null;}};try{Object.defineProperty(ws,'onmessage',{configurable:true,enumerable:true,get:getOn,set:setOn});ws.addEventListener=function(type,fn,opt){if(type!=='message')return origAdd(type,fn,opt);addMsg(fn,opt);};if(origRem){ws.removeEventListener=function(type,fn,opt){if(type!=='message')return origRem(type,fn,opt);remMsg(fn,opt);};}hooked=true;}catch(_){}if(!hooked)return ws;const clrHdr=(st)=>{if(st.hdrTimer){try{clearTimeout(st.hdrTimer);}catch(_){}st.hdrTimer=null;}};const dispatchMsg=(ev)=>{const snap=listeners.slice();for(let i=0;i<snap.length;i++){const e=snap[i];if(e.removed)continue;if(e.once){e.removed=true;const idx=listeners.indexOf(e);if(idx!==-1)listeners.splice(idx,1);}try{if(typeof e.fn==='function')e.fn.call(ws,ev);else if(e.fn&&typeof e.fn.handleEvent==='function')e.fn.handleEvent(ev);}catch(err){try{console.error(err);}catch(_){}}}};const flushStream=(id,st)=>{if(st.cancelled){clrHdr(st);st.q.length=0;streams.delete(id);return;}while(st.q.length>0&&!st.syncing){dispatchMsg(st.q.shift());}if(st.ended&&st.q.length===0&&!st.syncing){clrHdr(st);streams.delete(id);}};const startStreamSync=(id,st)=>{clrHdr(st);if(st.syncing)return;const targetEm=st.em||undefined;const p=pre(targetEm).finally(()=>{if(st.syncing===p){st.syncing=null;st.synced=true;}if(!st.cancelled&&st.em&&st.em!==targetEm){st.synced=false;startStreamSync(id,st);return;}flushStream(id,st);});st.syncing=p;};const origSend=typeof ws.send==='function'?ws.send.bind(ws):null;if(origSend){ws.send=function(data){try{const txt=decSync(data);if(typeof txt==='string'&&txt){if(txt.indexOf('GetUserStatus')!==-1){const j=JSON.parse(txt);if(j&&j.type==='start'&&j.streamId&&typeof j.procedure==='string'&&j.procedure.indexOf('/GetUserStatus')!==-1){if(streams.size>=32){const oldest=streams.keys().next().value;if(oldest!==undefined){const oldSt=streams.get(oldest);if(oldSt)clrHdr(oldSt);streams.delete(oldest);}}streams.set(j.streamId,{em:'',q:[],syncing:null,synced:false,ended:false,cancelled:false,hdrTimer:null});}}else if(streams.size>0&&txt.indexOf('cancel')!==-1){const j=JSON.parse(txt);if(j&&j.type==='cancel'&&j.streamId){const st=streams.get(j.streamId);if(st){st.cancelled=true;clrHdr(st);st.q.length=0;streams.delete(j.streamId);}}}}}catch(_){}return origSend(data);};}const handleFrame=(ev,txt)=>{if(streams.size>0&&typeof txt==='string'&&txt){try{const f=JSON.parse(txt);if(f&&f.streamId&&streams.has(f.streamId)){const st=streams.get(f.streamId);if(st.cancelled)return;if(f.type==='data'){let p=f.payload!==undefined?f.payload:f.data;if(typeof p==='string'){try{p=JSON.parse(p);}catch(_){}}const us=p&&(p.userStatus||p.user_status);const em=us&&typeof us.email==='string'?us.email.trim():'';if(em.indexOf('@')!==-1&&em!==st.em){st.em=em;st.synced=false;}st.q.push(ev);if(!st.synced||st.syncing)startStreamSync(f.streamId,st);else flushStream(f.streamId,st);return;}if(f.type==='end'||f.type==='error'){st.ended=true;st.q.push(ev);if(!st.synced||st.syncing)startStreamSync(f.streamId,st);else flushStream(f.streamId,st);return;}st.q.push(ev);if(st.synced&&!st.syncing){flushStream(f.streamId,st);}else if(!st.syncing&&!st.hdrTimer&&typeof setTimeout==='function'){const sid=f.streamId;st.hdrTimer=setTimeout(()=>{st.hdrTimer=null;if(!st.cancelled&&!st.synced&&!st.syncing&&st.q.length>0)startStreamSync(sid,st);},80);}return;}}catch(_){}}dispatchMsg(ev);};let rxPending=null;origAdd('close',()=>{streams.forEach((st,id)=>{clrHdr(st);if(!st.syncing&&st.q.length===0)streams.delete(id);else st.ended=true;});});origAdd('message',(ev)=>{try{if(ev&&typeof ev.stopImmediatePropagation==='function')ev.stopImmediatePropagation();}catch(_){}if(streams.size===0&&!rxPending){dispatchMsg(ev);return;}const d=ev?ev.data:null;const syncTxt=decSync(d);if(!rxPending&&syncTxt!==null){handleFrame(ev,syncTxt);return;}if(!rxPending&&!(d&&typeof d==='object'&&typeof d.text==='function')){handleFrame(ev,null);return;}const baseP=rxPending||Promise.resolve();const step=baseP.then(()=>syncTxt!==null?syncTxt:(d&&typeof d==='object'&&typeof d.text==='function'?Promise.resolve(d.text()).catch(()=>null):null)).then((t)=>{if(rxPending===step)rxPending=null;handleFrame(ev,t);});rxPending=step;});if(wsHooks){try{wsHooks.set(ws,{add:addMsg,rem:remMsg,getOn,setOn});}catch(_){}}return ws;};wrapWS.prototype=OrigWS.prototype;try{Object.setPrototypeOf(wrapWS,OrigWS);}catch(_){}for(const k of['CONNECTING','OPEN','CLOSING','CLOSED']){if(k in OrigWS&&!(k in wrapWS)){try{wrapWS[k]=OrigWS[k];}catch(_){}}}window.WebSocket=wrapWS;}window.setInterval=function(fn,d,...a){if(d===600000&&typeof fn==='function'){const rawCb=()=>fn(...a);const guarded=()=>{pre().then(()=>{try{rawCb();}catch(_){}});};const id=s(guarded,d);m.set(id,rawCb);return id;}return s(fn,d,...a);};window.clearInterval=function(id){m.delete(id);return c(id);};let last=0;const fire=()=>{m.forEach(cb=>{try{cb();}catch(_){}});};window.__agyRefreshStatusNow=fire;window.addEventListener('focus',()=>{const n=Date.now();if(n-last>4000){last=n;pre().then(()=>fire());}},{passive:true});})();`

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
        let tid = null;
        try {
            const ctl = typeof AbortController === 'function' ? new AbortController() : null;
            const res = await Promise.race([
                fetch(base + '/api/ui-sync/wait?since=0&timeout_ms=150', {
                    cache: 'no-store',
                    signal: ctl ? ctl.signal : undefined,
                }),
                new Promise((_, rej) => {
                    tid = setTimeout(() => {
                        try { ctl?.abort(); } catch (_) {}
                        rej(new Error('timeout'));
                    }, 180);
                }),
            ]);
            if (res && res.ok) {
                const data = await res.json();
                if (typeof data?.email === 'string' && data.email.trim()) {
                    em = data.email.trim().toLowerCase();
                }
            }
        } catch (_) {
        } finally {
            if (tid) {
                clearTimeout(tid);
            }
        }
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
