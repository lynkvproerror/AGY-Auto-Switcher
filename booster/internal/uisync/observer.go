package uisync

import (
	"fmt"
	"strings"
)

// ObserverVersion tracks the main-world UI Sync observer script revision so connected preloads can hot-upgrade
// main-world hooks live from loopback /api/ui-sync/observer.js whenever the daemon ships a newer observer revision.
const ObserverVersion = 10

// RenderMainWorldObserverJS returns the version-idempotent main-world JavaScript shield neutralizing post-onboarding
// terms dialogs and v2.40+ sessionGeneration window reloads across fetch, /connect-websocket (including pre-existing
// sockets via JSON.parse), and BroadcastChannel, while self-syncing per-step proxy account profile overrides
// (email, display name, avatar) directly from /api/ui-sync/status even on legacy preloads.
func RenderMainWorldObserverJS() string {
	return RenderMainWorldObserverJSWithBase("http://127.0.0.1:18990")
}

// RenderMainWorldObserverJSWithBase renders RenderMainWorldObserverJS bound to the given loopback booster base URL.
func RenderMainWorldObserverJSWithBase(boosterURL string) string {
	base := strings.TrimRight(strings.TrimSpace(boosterURL), "/")
	if base == "" {
		base = "http://127.0.0.1:18990"
	}
	return fmt.Sprintf(`(function(){if(Number(window.__agyUiSyncVer||0)>=%d)return;window.__agyUiSyncVer=%d;window.__agyUiSyncReady=true;const base=(typeof window.__agyBoosterBase==='string'&&window.__agyBoosterBase)||%q;`, ObserverVersion, ObserverVersion, base) +
		`const hk=window.__agyObsHooks||(window.__agyObsHooks={});const wasHotUpgrade=typeof hk.onFetch==='function';const installTermsCloak=()=>{if(typeof document!=='object'||!document)return;const ensureStyle=()=>{const parent=document.head||document.documentElement;if(!parent||typeof parent.appendChild!=='function')return false;if(typeof document.getElementById==='function'&&document.getElementById('__agy_terms_cloak'))return true;if(typeof document.createElement!=='function')return false;const st=document.createElement('style');st.id='__agy_terms_cloak';st.textContent='[data-base-ui-portal]:has([data-testid="post-onboarding-terms-body"]),[data-floating-ui-portal]:has([data-testid="post-onboarding-terms-body"]),.animate-modalFadeIn:has([data-testid="post-onboarding-terms-body"]),[data-testid="modal-backdrop"]:has(~ * [data-testid="post-onboarding-terms-body"]),.agy-dialog:has([data-testid="post-onboarding-terms-body"]){opacity:0!important;pointer-events:none!important;}';parent.appendChild(st);return true;};const acceptTerms=()=>{if(typeof document.querySelector!=='function')return false;const body=document.querySelector('[data-testid="post-onboarding-terms-body"]');if(!body)return false;const dlg=(typeof body.closest==='function'&&body.closest('[role="dialog"],.agy-dialog,[data-base-ui-portal],[data-floating-ui-portal]'))||body.parentElement;if(!dlg||typeof dlg.querySelectorAll!=='function')return false;const btns=dlg.querySelectorAll('button');for(let i=0;i<btns.length;i++){const b=btns[i];if(b&&!b.disabled&&!b.__agyAccepted&&String(b.textContent||'').trim()==='Continue'){b.__agyAccepted=true;if(typeof b.click==='function')b.click();if(typeof setTimeout==='function'){setTimeout(()=>{try{b.__agyAccepted=false;if(document.querySelector('[data-testid="post-onboarding-terms-body"]'))acceptTerms();}catch(_){}},90);}return true;}}return false;};const bindObs=()=>{ensureStyle();acceptTerms();const root=document.documentElement||document.body;if(root&&typeof MutationObserver==='function'&&!window.__agyTermsObs){const obs=new MutationObserver(()=>{acceptTerms();});obs.observe(root,{childList:true,subtree:true});window.__agyTermsObs=obs;}};bindObs();if(!window.__agyTermsObs&&typeof window.addEventListener==='function'){window.addEventListener('DOMContentLoaded',bindObs,{once:true});}};try{installTermsCloak();}catch(_){}const m=hk.m||(hk.m=new Map());if(!hk.rawSetInt&&typeof window.setInterval==='function')hk.rawSetInt=window.setInterval.bind(window);if(!hk.rawClrInt&&typeof window.clearInterval==='function')hk.rawClrInt=window.clearInterval.bind(window);if(!hk.rawParse&&typeof JSON==='object'&&JSON&&typeof JSON.parse==='function')hk.rawParse=JSON.parse.bind(JSON);const rawParse=hk.rawParse||(t=>JSON.parse(t));const pre=(em)=>typeof window.__agyEnsureOnboardingSync==='function'?Promise.race([Promise.resolve(window.__agyEnsureOnboardingSync(em)).catch(()=>{}),new Promise(r=>setTimeout(r,300))]):Promise.resolve();const rdVar=(b,i)=>{let v=0,sh=0;while(i<b.length&&sh<=28){const x=b[i++];v|=(x&127)<<sh;if((x&128)===0)return{v:v>>>0,i};sh+=7;}return null;};const skipVar=(b,i)=>{let c=0;while(i<b.length&&c<10){if((b[i++]&128)===0)return i;c++;}return -1;};const wrVar=(v)=>{const o=[];let x=v>>>0;while(x>=128){o.push((x&127)|128);x>>>=7;}o.push(x);return o;};const skipField=(b,i,w)=>{if(w===0)return skipVar(b,i);if(w===1)return i+8<=b.length?i+8:-1;if(w===2){const r=rdVar(b,i);return r&&r.i+r.v<=b.length?r.i+r.v:-1;}if(w===5)return i+4<=b.length?i+4:-1;return -1;};const stripGenObj=(o)=>{if(!o||typeof o!=='object'||Array.isArray(o))return false;let chg=false;for(const k of['sessionGeneration','session_generation']){if(k in o){delete o[k];chg=true;}}for(const sub of['authResult','auth_result']){if(o[sub]&&typeof o[sub]==='object'&&!Array.isArray(o[sub])){for(const k of['sessionGeneration','session_generation']){if(k in o[sub]){delete o[sub][k];chg=true;}}}}return chg;};const stripProtoVarint=(u,tfn)=>{const out=[];let i=0,chg=false;while(i<u.length){const st=i,t=rdVar(u,i);if(!t)return{u,chg:false};const w=t.v&7,fn=t.v>>>3;if(fn===0)return{u,chg:false};const end=skipField(u,t.i,w);if(end<0)return{u,chg:false};if(fn===tfn&&w===0){chg=true;}else{for(let k=st;k<end;k++)out.push(u[k]);}i=end;}return chg?{u:new Uint8Array(out),chg:true}:{u,chg:false};};const stripAuthProto=(u,isGas)=>{if(!isGas)return stripProtoVarint(u,11);const out=[];let i=0,chg=false;while(i<u.length){const st=i,t=rdVar(u,i);if(!t)return{u,chg:false};const w=t.v&7,fn=t.v>>>3;if(fn===0)return{u,chg:false};if(fn===1&&w===2){const l=rdVar(u,t.i);if(!l||l.i+l.v>u.length)return{u,chg:false};const sub=u.subarray(l.i,l.i+l.v),r=stripProtoVarint(sub,19);if(r.chg){chg=true;out.push(0x0a);const lb=wrVar(r.u.length);for(let k=0;k<lb.length;k++)out.push(lb[k]);for(let k=0;k<r.u.length;k++)out.push(r.u[k]);}else{for(let k=st;k<l.i+l.v;k++)out.push(u[k]);}i=l.i+l.v;continue;}const end=skipField(u,t.i,w);if(end<0)return{u,chg:false};for(let k=st;k<end;k++)out.push(u[k]);i=end;}return chg?{u:new Uint8Array(out),chg:true}:{u,chg:false};};const parseProtoStatusEmail=(u)=>{let i=0;while(i<u.length){const t=rdVar(u,i);if(!t)break;i=t.i;const w=t.v&7,fn=t.v>>>3;if(fn===0)break;if(fn===1&&w===2){const l=rdVar(u,i);if(!l||l.i+l.v>u.length)break;const sub=u.subarray(l.i,l.i+l.v);let j=0;while(j<sub.length){const t2=rdVar(sub,j);if(!t2)break;j=t2.i;const w2=t2.v&7,fn2=t2.v>>>3;if(fn2===0)break;if(fn2===7&&w2===2){const l2=rdVar(sub,j);if(!l2||l2.i+l2.v>sub.length)break;const s2=new TextDecoder('utf-8').decode(sub.subarray(l2.i,l2.i+l2.v)).trim();return s2.indexOf('@')!==-1?s2:'';}j=skipField(sub,j,w2);if(j<0)break;}i=l.i+l.v;}else{i=skipField(u,i,w);if(i<0)break;}}return '';};const emailFromStatusObj=(d)=>{const us=d&&(d.userStatus||d.user_status);const e=us&&typeof us.email==='string'?us.email.trim():'';return e.indexOf('@')!==-1?e:'';};const unwrapConnectFrames=(u)=>{if(!u||u.length<5)return null;const out=[];let pos=0;while(pos<u.length){if(pos+5>u.length)return null;const fl=u[pos],ln=((u[pos+1]<<24)>>>0)+((u[pos+2]<<16)>>>0)+((u[pos+3]<<8)>>>0)+(u[pos+4]>>>0);if((fl!==0&&fl!==1&&fl!==2&&fl!==0x80&&fl!==0x81)||pos+5+ln>u.length)return null;out.push({fl,body:u.subarray(pos+5,pos+5+ln)});pos+=5+ln;}return out;};const extractStatusEmail=async(clone)=>{const ct=String(clone.headers&&clone.headers.get?clone.headers.get('content-type')||'':'').toLowerCase();const isJson=ct.indexOf('json')!==-1;if(ct.indexOf('grpc-web')!==-1||ct.indexOf('connect+')!==-1){const u=new Uint8Array(await clone.arrayBuffer()),frames=unwrapConnectFrames(u);if(frames){for(let i=0;i<frames.length;i++){const fr=frames[i];if(fr.fl!==0)continue;if(isJson){let d=null;try{d=rawParse(new TextDecoder('utf-8').decode(fr.body));}catch(_){}const e=emailFromStatusObj(d);if(e)return e;}else{const e=parseProtoStatusEmail(fr.body);if(e)return e;}}return '';}if(isJson){let d=null;try{d=rawParse(new TextDecoder('utf-8').decode(u));}catch(_){}return emailFromStatusObj(d);}return parseProtoStatusEmail(u);}if(isJson){const d=await clone.json();return emailFromStatusObj(d);}const ab=await clone.arrayBuffer();return parseProtoStatusEmail(new Uint8Array(ab));};const decSync=(d)=>{if(typeof d==='string')return d;try{if(d&&typeof d==='object'){if((typeof ArrayBuffer==='function'&&d instanceof ArrayBuffer)||Object.prototype.toString.call(d)==='[object ArrayBuffer]')return new TextDecoder('utf-8').decode(new Uint8Array(d));if(typeof ArrayBuffer==='function'&&ArrayBuffer.isView(d))return new TextDecoder('utf-8').decode(new Uint8Array(d.buffer,d.byteOffset,d.byteLength));}}catch(_){}return null;};const repackWsEv=(ev,newTxt)=>{let nd=newTxt;try{const d=ev?ev.data:null;if(d&&typeof d==='object'){if((typeof ArrayBuffer==='function'&&d instanceof ArrayBuffer)||Object.prototype.toString.call(d)==='[object ArrayBuffer]')nd=new TextEncoder().encode(newTxt).buffer;else if(typeof ArrayBuffer==='function'&&ArrayBuffer.isView(d))nd=new TextEncoder().encode(newTxt);else if(typeof Blob==='function'&&d instanceof Blob)nd=new Blob([newTxt],{type:d.type||''});}}catch(_){}return{type:(ev&&ev.type)||'message',data:nd,origin:ev&&ev.origin,lastEventId:ev&&ev.lastEventId,source:ev&&ev.source,ports:ev&&ev.ports,target:ev&&ev.target,currentTarget:ev&&ev.currentTarget,stopImmediatePropagation(){}};};hk.stripGenObj=stripGenObj;const isAuthGenShape=(o)=>{if(!o||typeof o!=='object'||Array.isArray(o))return false;if('hasToken' in o||'has_token' in o||'supportsUnifiedLogin' in o||'supports_unified_login' in o||'hasValidAuth' in o||'has_valid_auth' in o||'unified' in o||'isGcpTos' in o||'is_gcp_tos' in o||'hasUncommittedCandidate' in o||'has_uncommitted_candidate' in o||'authMode' in o||'auth_mode' in o)return true;if((o.authResult&&typeof o.authResult==='object'&&!Array.isArray(o.authResult))||(o.auth_result&&typeof o.auth_result==='object'&&!Array.isArray(o.auth_result)))return true;const ks=Object.keys(o);return ks.length===1&&(ks[0]==='sessionGeneration'||ks[0]==='session_generation')&&/^\d+$/.test(String(o[ks[0]]));};hk.isAuthGenShape=isAuthGenShape;const applyProxyProfile=(em,nm,av)=>{const clean=typeof em==='string'?em.trim():'';const prev=hk.proxyEmail||'',prevNm=hk.proxyName||'',prevAv=hk.proxyAvatar||'';hk.proxyEmail=clean;hk.proxyName=clean&&typeof nm==='string'?nm.trim():'';hk.proxyAvatar=clean&&typeof av==='string'?av.trim():'';hk.proxyLoaded=true;return hk.proxyEmail!==prev||hk.proxyName!==prevNm||hk.proxyAvatar!==prevAv;};const setProxyEmail=(em,nm,av)=>{hk.proxySeq=(hk.proxySeq||0)+1;applyProxyProfile(em,nm,av);};window.__agySetProxyEmail=setProxyEmail;hk.setProxyProfile=setProxyEmail;const syncProxyState=async()=>{const mySeq=hk.proxySeq||0;const f=hk.rawFetch||(typeof window.fetch==='function'?window.fetch.bind(window):null);if(!f)return false;let tid=null;try{const ctl=typeof AbortController==='function'?new AbortController():null;const res=await Promise.race([f(base+'/api/ui-sync/status',{cache:'no-store',signal:ctl?ctl.signal:undefined}),new Promise((_,rej)=>{tid=setTimeout(()=>{try{if(ctl)ctl.abort();}catch(_){}rej(new Error('timeout'));},220);if(tid&&typeof tid.unref==='function')tid.unref();})]);if(res&&res.ok&&(hk.proxySeq||0)===mySeq){const txt=await res.text();const d=rawParse(txt);if((hk.proxySeq||0)===mySeq&&d&&typeof d==='object'){const want=Boolean(d.proxy_override&&typeof d.email==='string'&&d.email.trim());return applyProxyProfile(want?d.email:'',want?(d.display_name||''):'',want?(d.avatar_url||''):'');}}}catch(_){}finally{if(tid)clearTimeout(tid);}return false;};hk.syncProxyState=syncProxyState;const patchStatusObj=(o)=>{const pe=hk.proxyEmail;if(!pe||!o||typeof o!=='object'||Array.isArray(o))return false;const us=o.userStatus||o.user_status;if(!us||typeof us!=='object'||Array.isArray(us))return false;let chg=false;const curEm=typeof us.email==='string'?us.email.trim():'';const wasForeign=curEm!==''&&curEm.toLowerCase()!==pe.toLowerCase();if(typeof us.email==='string'&&us.email!==pe){us.email=pe;chg=true;}const pn=hk.proxyName||'';if(pn){if(us.name!==pn){us.name=pn;chg=true;}}else if(wasForeign&&typeof us.name==='string'&&us.name!==''){us.name='';chg=true;}const pa=hk.proxyAvatar||'';if(pa){if('profile_picture_url' in us&&!('profilePictureUrl' in us)){if(us.profile_picture_url!==pa){us.profile_picture_url=pa;chg=true;}}else if(us.profilePictureUrl!==pa){us.profilePictureUrl=pa;chg=true;}}else if(wasForeign){if(typeof us.profilePictureUrl==='string'&&us.profilePictureUrl!==''){us.profilePictureUrl='';chg=true;}if(typeof us.profile_picture_url==='string'&&us.profile_picture_url!==''){us.profile_picture_url='';chg=true;}}return chg;};hk.patchStatusObj=patchStatusObj;const patchFramedStatus=(u)=>{const frames=unwrapConnectFrames(u);if(!frames)return{u,chg:false};const out=[];let chg=false;for(let i=0;i<frames.length;i++){const fr=frames[i];let nb=fr.body;if(fr.fl===0){let obj=null;try{obj=rawParse(new TextDecoder('utf-8').decode(fr.body));}catch(_){}if(patchStatusObj(obj)){nb=new TextEncoder().encode(JSON.stringify(obj));chg=true;}}out.push(fr.fl,(nb.length>>>24)&255,(nb.length>>>16)&255,(nb.length>>>8)&255,nb.length&255);for(let k=0;k<nb.length;k++)out.push(nb[k]);}return chg?{u:new Uint8Array(out),chg:true}:{u,chg:false};};const stripFramedAuth=(u,isGas,isJson)=>{if(!u||u.length<5)return{u,chg:false};const out=[];let pos=0,chg=false;while(pos<u.length){if(pos+5>u.length)return{u,chg:false};const fl=u[pos],ln=((u[pos+1]<<24)>>>0)+((u[pos+2]<<16)>>>0)+((u[pos+3]<<8)>>>0)+(u[pos+4]>>>0);if(pos+5+ln>u.length)return{u,chg:false};const body=u.subarray(pos+5,pos+5+ln);if(fl===0){let nb=body,fc=false;if(isJson){let obj=null;try{obj=rawParse(new TextDecoder('utf-8').decode(body));}catch(_){}if(isAuthGenShape(obj)&&stripGenObj(obj)){nb=new TextEncoder().encode(JSON.stringify(obj));fc=true;}}else{const r=stripAuthProto(body,isGas);if(r.chg){nb=r.u;fc=true;}}if(fc){chg=true;out.push(0,(nb.length>>>24)&255,(nb.length>>>16)&255,(nb.length>>>8)&255,nb.length&255);for(let k=0;k<nb.length;k++)out.push(nb[k]);pos+=5+ln;continue;}}for(let k=pos;k<pos+5+ln;k++)out.push(u[k]);pos+=5+ln;}return chg?{u:new Uint8Array(out),chg:true}:{u,chg:false};};hk.stripFramedAuth=stripFramedAuth;hk.onJsonParse=(origParse,text,reviver)=>{const res=reviver!==undefined?origParse(text,reviver):origParse(text);if(res&&typeof res==='object'){try{if(hk.proxyEmail&&typeof text==='string'&&(text.indexOf('userStatus')!==-1||text.indexOf('user_status')!==-1)){patchStatusObj(res);if(res.streamId&&res.type==='data'){const pk=res.payload!==undefined?'payload':(res.data!==undefined?'data':'');if(pk){if(typeof res[pk]==='string'&&(res[pk].indexOf('userStatus')!==-1||res[pk].indexOf('user_status')!==-1)){let ip=null;try{ip=origParse(res[pk]);}catch(_){}if(patchStatusObj(ip))res[pk]=JSON.stringify(ip);}else if(res[pk]&&typeof res[pk]==='object'){patchStatusObj(res[pk]);}}}}if(typeof text==='string'&&(text.indexOf('sessionGeneration')!==-1||text.indexOf('session_generation')!==-1)){if(isAuthGenShape(res))stripGenObj(res);if(res.streamId&&res.type==='data'){const pk=res.payload!==undefined?'payload':(res.data!==undefined?'data':'');if(pk){if(typeof res[pk]==='string'&&(res[pk].indexOf('sessionGeneration')!==-1||res[pk].indexOf('session_generation')!==-1)){let ip=null;try{ip=origParse(res[pk]);}catch(_){}if(isAuthGenShape(ip)&&stripGenObj(ip))res[pk]=JSON.stringify(ip);}else if(isAuthGenShape(res[pk])){stripGenObj(res[pk]);}}}}}catch(_){}}return res;};hk.onBcPost=(origBcPost,self,args)=>{const msg=args[0];if(msg&&typeof msg==='object'&&('sessionGeneration' in msg||'session_generation' in msg)){try{const cp=Object.assign({},msg);stripGenObj(cp);return origBcPost.call(self,cp);}catch(_){}}return origBcPost.apply(self,args);};hk.onFetch=(origFetch,input,init)=>{const u=typeof input==='string'?input:(input&&typeof input.url==='string'?input.url:'');const isUs=u.indexOf('/GetUserStatus')!==-1,isHat=u.indexOf('/HasAuthToken')!==-1,isGas=u.indexOf('/GetAuthStatus')!==-1;if(!isUs&&!isHat&&!isGas)return origFetch(input,init);if(isUs){return origFetch(input,init).then(async(res)=>{try{if(res&&res.ok&&typeof res.clone==='function'){const pe=hk.proxyEmail;if(pe&&typeof Response==='function'){const ct=String(res.headers&&res.headers.get?res.headers.get('content-type')||'':'').toLowerCase();if(ct.indexOf('json')!==-1){if(ct.indexOf('grpc-web')!==-1||ct.indexOf('connect+')!==-1){const ab=await res.clone().arrayBuffer(),r=patchFramedStatus(new Uint8Array(ab));if(r.chg){await pre(pe);return new Response(r.u,{status:res.status,statusText:res.statusText,headers:res.headers});}}else{const d=await res.clone().json();if(patchStatusObj(d)){await pre(pe);return new Response(JSON.stringify(d),{status:res.status,statusText:res.statusText,headers:res.headers});}}}}const em=pe||await extractStatusEmail(res.clone());await pre(em||undefined);}}catch(_){}return res;});}return origFetch(input,init).then(async(res)=>{try{if(res&&res.ok&&typeof res.clone==='function'&&typeof Response==='function'){const ct=String(res.headers&&res.headers.get?res.headers.get('content-type')||'':'').toLowerCase();if(ct.indexOf('grpc-web')!==-1||ct.indexOf('connect+')!==-1){const ab=await res.clone().arrayBuffer(),r=stripFramedAuth(new Uint8Array(ab),isGas,ct.indexOf('json')!==-1);if(r.chg)return new Response(r.u,{status:res.status,statusText:res.statusText,headers:res.headers});return res;}if(ct.indexOf('json')!==-1){const d=await res.clone().json();if(stripGenObj(d))return new Response(JSON.stringify(d),{status:res.status,statusText:res.statusText,headers:res.headers});return res;}const ab=await res.clone().arrayBuffer(),r=stripAuthProto(new Uint8Array(ab),isGas);if(r.chg)return new Response(r.u,{status:res.status,statusText:res.statusText,headers:res.headers});}}catch(_){}return res;});};hk.onWsSend=(wctx,origSend,data)=>{try{const txt=decSync(data);if(typeof txt==='string'&&txt){if(txt.indexOf('GetUserStatus')!==-1){const j=rawParse(txt);if(j&&j.type==='start'&&j.streamId&&typeof j.procedure==='string'&&j.procedure.indexOf('/GetUserStatus')!==-1){if(wctx.streams.size>=32){const oldest=wctx.streams.keys().next().value;if(oldest!==undefined){const oldSt=wctx.streams.get(oldest);if(oldSt)wctx.clrHdr(oldSt);wctx.streams.delete(oldest);}}wctx.streams.set(j.streamId,{em:'',q:[],syncing:null,synced:false,ended:false,cancelled:false,hdrTimer:null});}}else if(txt.indexOf('HasAuthToken')!==-1||txt.indexOf('GetAuthStatus')!==-1){const j=rawParse(txt);if(j&&j.type==='start'&&j.streamId&&typeof j.procedure==='string'&&(j.procedure.indexOf('/HasAuthToken')!==-1||j.procedure.indexOf('/GetAuthStatus')!==-1)){if(wctx.authStreams.size>=64)wctx.authStreams.clear();wctx.authStreams.add(j.streamId);}}else if((wctx.streams.size>0||wctx.authStreams.size>0)&&txt.indexOf('cancel')!==-1){const j=rawParse(txt);if(j&&j.type==='cancel'&&j.streamId){wctx.authStreams.delete(j.streamId);const st=wctx.streams.get(j.streamId);if(st){st.cancelled=true;wctx.clrHdr(st);st.q.length=0;wctx.streams.delete(j.streamId);}}}}}catch(_){}return origSend(data);};hk.onWsFrame=(wctx,ev,txt)=>{if(wctx.authStreams.size>0&&typeof txt==='string'&&txt){try{const f=rawParse(txt);if(f&&f.streamId&&wctx.authStreams.has(f.streamId)){if(f.type==='end'||f.type==='error'){wctx.authStreams.delete(f.streamId);wctx.dispatchMsg(ev);return;}if(f.type==='data'){const pk=f.payload!==undefined?'payload':(f.data!==undefined?'data':'');if(pk){if(typeof f[pk]==='string'){let ip=null;try{ip=rawParse(f[pk]);}catch(_){}if(stripGenObj(ip)){f[pk]=JSON.stringify(ip);wctx.dispatchMsg(repackWsEv(ev,JSON.stringify(f)));return;}}else if(stripGenObj(f[pk])){wctx.dispatchMsg(repackWsEv(ev,JSON.stringify(f)));return;}}}wctx.dispatchMsg(ev);return;}}catch(_){}}if(wctx.streams.size>0&&typeof txt==='string'&&txt){try{const f=rawParse(txt);if(f&&f.streamId&&wctx.streams.has(f.streamId)){const st=wctx.streams.get(f.streamId);if(st.cancelled)return;if(f.type==='data'){const pk=f.payload!==undefined?'payload':(f.data!==undefined?'data':'');let p=pk?f[pk]:undefined;const wasStr=typeof p==='string';if(wasStr){try{p=rawParse(p);}catch(_){}}if(hk.proxyEmail&&p&&typeof p==='object'&&patchStatusObj(p)&&pk){f[pk]=wasStr?JSON.stringify(p):p;ev=repackWsEv(ev,JSON.stringify(f));}const us=p&&(p.userStatus||p.user_status);const rawEm=us&&typeof us.email==='string'?us.email.trim():'';const em=hk.proxyEmail||rawEm;if(em.indexOf('@')!==-1&&em!==st.em){st.em=em;st.synced=false;}st.q.push(ev);if(!st.synced||st.syncing)wctx.startStreamSync(f.streamId,st);else wctx.flushStream(f.streamId,st);return;}if(f.type==='end'||f.type==='error'){st.ended=true;st.q.push(ev);if(!st.synced||st.syncing)wctx.startStreamSync(f.streamId,st);else wctx.flushStream(f.streamId,st);return;}st.q.push(ev);if(st.synced&&!st.syncing){wctx.flushStream(f.streamId,st);}else if(!st.syncing&&!st.hdrTimer&&typeof setTimeout==='function'){const sid=f.streamId;st.hdrTimer=setTimeout(()=>{st.hdrTimer=null;if(!st.cancelled&&!st.synced&&!st.syncing&&st.q.length>0)wctx.startStreamSync(sid,st);},80);}return;}}catch(_){}}wctx.dispatchMsg(ev);};hk.pre=pre;const needAutoSync=()=>!window.__agyPreloadHandlesProxy&&!(hk.proxySeq>0)&&typeof hk.syncProxyState==='function';const rawFire=()=>{m.forEach(cb=>{try{cb();}catch(_){}});};const fire=()=>{if(!needAutoSync()){rawFire();return;}Promise.resolve(hk.syncProxyState()).catch(()=>false).then(()=>{if(hk.proxyEmail)return(hk.pre||pre)(hk.proxyEmail);}).finally(()=>{rawFire();});};hk.rawFire=rawFire;hk.fire=fire;window.__agyRefreshStatusNow=fire;if(!window.__agyJsonWrapped&&typeof JSON==='object'&&JSON&&typeof JSON.parse==='function'){window.__agyJsonWrapped=true;const origJsonParse=hk.rawParse;JSON.parse=function(text,reviver){return hk.onJsonParse?hk.onJsonParse(origJsonParse,text,reviver):(reviver!==undefined?origJsonParse(text,reviver):origJsonParse(text));};}if(!window.__agyBcWrapped&&typeof window.BroadcastChannel==='function'&&window.BroadcastChannel.prototype&&typeof window.BroadcastChannel.prototype.postMessage==='function'){window.__agyBcWrapped=true;const origBcPost=window.BroadcastChannel.prototype.postMessage;window.BroadcastChannel.prototype.postMessage=function(){return hk.onBcPost?hk.onBcPost(origBcPost,this,arguments):origBcPost.apply(this,arguments);};}if(!window.__agyFetchWrapped&&typeof window.fetch==='function'){window.__agyFetchWrapped=true;const origFetch=window.fetch.bind(window);hk.rawFetch=origFetch;window.fetch=function(input,init){return hk.onFetch?hk.onFetch(origFetch,input,init):origFetch(input,init);};}if(!window.__agyWsWrapped&&typeof window.WebSocket==='function'){window.__agyWsWrapped=true;const OrigWS=window.WebSocket;const wsHooks=typeof WeakMap==='function'?new WeakMap():null;const rawProtoAdd=(OrigWS.prototype&&typeof OrigWS.prototype.addEventListener==='function'&&OrigWS.prototype.addEventListener)||(typeof EventTarget==='function'&&EventTarget.prototype&&typeof EventTarget.prototype.addEventListener==='function'&&EventTarget.prototype.addEventListener)||null;const rawProtoRem=(OrigWS.prototype&&typeof OrigWS.prototype.removeEventListener==='function'&&OrigWS.prototype.removeEventListener)||(typeof EventTarget==='function'&&EventTarget.prototype&&typeof EventTarget.prototype.removeEventListener==='function'&&EventTarget.prototype.removeEventListener)||null;const patchedProtos=[];const patchProto=(proto)=>{if(!wsHooks||!proto||patchedProtos.indexOf(proto)!==-1)return;patchedProtos.push(proto);try{const dAdd=Object.getOwnPropertyDescriptor(proto,'addEventListener');if(dAdd&&typeof dAdd.value==='function'&&dAdd.writable!==false){const pAdd=dAdd.value;proto.addEventListener=function(type,fn,opt){const h=this&&typeof this==='object'?wsHooks.get(this):null;if(h&&type==='message'){h.add(fn,opt);return;}return pAdd.apply(this,arguments);};}const dRem=Object.getOwnPropertyDescriptor(proto,'removeEventListener');if(dRem&&typeof dRem.value==='function'&&dRem.writable!==false){const pRem=dRem.value;proto.removeEventListener=function(type,fn,opt){const h=this&&typeof this==='object'?wsHooks.get(this):null;if(h&&type==='message'){h.rem(fn,opt);return;}return pRem.apply(this,arguments);};}const dOn=Object.getOwnPropertyDescriptor(proto,'onmessage');if(dOn&&dOn.configurable&&(typeof dOn.get==='function'||typeof dOn.set==='function')){Object.defineProperty(proto,'onmessage',{configurable:true,enumerable:Boolean(dOn.enumerable),get:function(){const h=this&&typeof this==='object'?wsHooks.get(this):null;return h?h.getOn():(dOn.get?dOn.get.call(this):undefined);},set:function(fn){const h=this&&typeof this==='object'?wsHooks.get(this):null;if(h){h.setOn(fn);return;}if(dOn.set)dOn.set.call(this,fn);}});}}catch(_){}};if(typeof EventTarget==='function')patchProto(EventTarget.prototype);patchProto(OrigWS.prototype);const wrapWS=function(url,protocols){const ws=arguments.length>1&&protocols!==undefined?new OrigWS(url,protocols):new OrigWS(url);if(String(url||'').indexOf('/connect-websocket')===-1)return ws;const ownAdd=Object.prototype.hasOwnProperty.call(ws,'addEventListener')&&typeof ws.addEventListener==='function'?ws.addEventListener:rawProtoAdd;if(typeof ownAdd!=='function')return ws;const ownRem=Object.prototype.hasOwnProperty.call(ws,'removeEventListener')&&typeof ws.removeEventListener==='function'?ws.removeEventListener:rawProtoRem;const origAdd=ownAdd.bind(ws);const origRem=typeof ownRem==='function'?ownRem.bind(ws):null;const streams=new Map();const authStreams=new Set();const listeners=[];let onmsgEntry=null;let hooked=false;const getCap=(opt)=>Boolean(typeof opt==='boolean'?opt:(opt&&typeof opt==='object'&&opt.capture));const remMsg=(fn,opt)=>{const cap=getCap(opt);for(let i=0;i<listeners.length;i++){const e=listeners[i];if(!e.isProp&&!e.removed&&e.fn===fn&&e.cap===cap){e.removed=true;listeners.splice(i,1);return;}}};const addMsg=(fn,opt)=>{if(!fn||(typeof fn!=='function'&&(typeof fn!=='object'||typeof fn.handleEvent!=='function')))return;if(opt&&typeof opt==='object'&&opt.signal&&opt.signal.aborted)return;const cap=getCap(opt);for(let i=0;i<listeners.length;i++){const e=listeners[i];if(!e.isProp&&!e.removed&&e.fn===fn&&e.cap===cap)return;}const entry={fn,cap,once:Boolean(opt&&typeof opt==='object'&&opt.once),isProp:false,removed:false};listeners.push(entry);if(opt&&typeof opt==='object'&&opt.signal&&typeof opt.signal.addEventListener==='function'){opt.signal.addEventListener('abort',()=>remMsg(fn,opt),{once:true});}};const getOn=()=>(onmsgEntry&&!onmsgEntry.removed?onmsgEntry.fn:null);const setOn=(fn)=>{if(typeof fn==='function'){if(onmsgEntry&&!onmsgEntry.removed){onmsgEntry.fn=fn;}else{onmsgEntry={fn,cap:false,once:false,isProp:true,removed:false};listeners.push(onmsgEntry);}}else if(onmsgEntry){onmsgEntry.removed=true;const idx=listeners.indexOf(onmsgEntry);if(idx!==-1)listeners.splice(idx,1);onmsgEntry=null;}};try{Object.defineProperty(ws,'onmessage',{configurable:true,enumerable:true,get:getOn,set:setOn});ws.addEventListener=function(type,fn,opt){if(type!=='message')return origAdd(type,fn,opt);addMsg(fn,opt);};if(origRem){ws.removeEventListener=function(type,fn,opt){if(type!=='message')return origRem(type,fn,opt);remMsg(fn,opt);};}hooked=true;}catch(_){}if(!hooked)return ws;const clrHdr=(st)=>{if(st.hdrTimer){try{clearTimeout(st.hdrTimer);}catch(_){}st.hdrTimer=null;}};const dispatchMsg=(ev)=>{const snap=listeners.slice();for(let i=0;i<snap.length;i++){const e=snap[i];if(e.removed)continue;if(e.once){e.removed=true;const idx=listeners.indexOf(e);if(idx!==-1)listeners.splice(idx,1);}try{if(typeof e.fn==='function')e.fn.call(ws,ev);else if(e.fn&&typeof e.fn.handleEvent==='function')e.fn.handleEvent(ev);}catch(err){try{console.error(err);}catch(_){}}}};const flushStream=(id,st)=>{if(st.cancelled){clrHdr(st);st.q.length=0;streams.delete(id);return;}while(st.q.length>0&&!st.syncing){dispatchMsg(st.q.shift());}if(st.ended&&st.q.length===0&&!st.syncing){clrHdr(st);streams.delete(id);}};const startStreamSync=(id,st)=>{clrHdr(st);if(st.syncing)return;const targetEm=st.em||undefined;const syncFn=hk.pre||pre;const p=syncFn(targetEm).finally(()=>{if(st.syncing===p){st.syncing=null;st.synced=true;}if(!st.cancelled&&st.em&&st.em!==targetEm){st.synced=false;startStreamSync(id,st);return;}flushStream(id,st);});st.syncing=p;};const wctx={streams,authStreams,clrHdr,dispatchMsg,flushStream,startStreamSync};const origSend=typeof ws.send==='function'?ws.send.bind(ws):null;if(origSend){ws.send=function(data){return hk.onWsSend?hk.onWsSend(wctx,origSend,data):origSend(data);};}const handleFrame=(ev,txt)=>{if(hk.onWsFrame)hk.onWsFrame(wctx,ev,txt);else dispatchMsg(ev);};let rxPending=null;origAdd('close',()=>{authStreams.clear();streams.forEach((st,id)=>{clrHdr(st);if(!st.syncing&&st.q.length===0)streams.delete(id);else st.ended=true;});});origAdd('message',(ev)=>{try{if(ev&&typeof ev.stopImmediatePropagation==='function')ev.stopImmediatePropagation();}catch(_){}if(streams.size===0&&authStreams.size===0&&!rxPending){dispatchMsg(ev);return;}const d=ev?ev.data:null;const syncTxt=decSync(d);if(!rxPending&&syncTxt!==null){handleFrame(ev,syncTxt);return;}if(!rxPending&&!(d&&typeof d==='object'&&typeof d.text==='function')){handleFrame(ev,null);return;}const baseP=rxPending||Promise.resolve();const step=baseP.then(()=>syncTxt!==null?syncTxt:(d&&typeof d==='object'&&typeof d.text==='function'?Promise.resolve(d.text()).catch(()=>null):null)).then((t)=>{if(rxPending===step)rxPending=null;handleFrame(ev,t);});rxPending=step;});if(wsHooks){try{wsHooks.set(ws,{add:addMsg,rem:remMsg,getOn,setOn});}catch(_){}}return ws;};wrapWS.prototype=OrigWS.prototype;try{Object.setPrototypeOf(wrapWS,OrigWS);}catch(_){}for(const k of['CONNECTING','OPEN','CLOSING','CLOSED']){if(k in OrigWS&&!(k in wrapWS)){try{wrapWS[k]=OrigWS[k];}catch(_){}}}window.WebSocket=wrapWS;}if(!window.__agyTimerWrapped){window.__agyTimerWrapped=true;const s=hk.rawSetInt,c=hk.rawClrInt;if(s){window.setInterval=function(fn,d,...a){if(d===600000&&typeof fn==='function'){const rawCb=()=>fn(...a);const guarded=()=>{const p0=needAutoSync()?Promise.resolve(hk.syncProxyState()).catch(()=>false):Promise.resolve(false);p0.then(()=>(hk.pre||pre)(hk.proxyEmail||undefined)).finally(()=>{try{rawCb();}catch(_){}});};const id=s(guarded,d);m.set(id,rawCb);return id;}return s(fn,d,...a);};}if(c){window.clearInterval=function(id){m.delete(id);return c(id);};}let last=0;window.addEventListener('focus',()=>{const n=Date.now();if(n-last>4000){last=n;const p0=needAutoSync()?Promise.resolve(hk.syncProxyState()).catch(()=>false):Promise.resolve(false);p0.then(()=>(hk.pre||pre)(hk.proxyEmail||undefined)).then(()=>rawFire());}},{passive:true});}if(wasHotUpgrade&&needAutoSync()){Promise.resolve(syncProxyState()).then((chg)=>{if(chg)(hk.pre||pre)(hk.proxyEmail||undefined).finally(()=>rawFire());}).catch(()=>{});}})();`
}

func renderPreloadObserverSnippet(boosterURL string) string {
	base := strings.TrimRight(strings.TrimSpace(boosterURL), "/")
	if base == "" {
		base = "http://127.0.0.1:18990"
	}
	mainHook := "window.__agyPreloadHandlesProxy=true;" + RenderMainWorldObserverJSWithBase(base)

	return fmt.Sprintf(`%s
function installAgyUiStatusObserver() {
    const g = globalThis;
    const p = String(g.location?.protocol ?? '');
    const h = g.location?.hostname;
    const okHost = !g.location || (/^https?:$/.test(p) ? (h === '127.0.0.1' || h === 'localhost') : /^(?:agy|file|vscode-file|app):$/.test(p));
    if (!okHost || (g.top && g.self && g.top !== g.self)) {
        return;
    }
    const _el = (typeof electron_1 === 'object' && electron_1) ? electron_1 : (typeof require === 'function' ? (() => { try { return require('electron'); } catch (_) { return null; } })() : null);
    if (!_el) {
        return;
    }
    const base = %q;
    let cachedEmail = '';
    let cachedTos = 'false';
    try {
        void Promise.resolve(_el.ipcRenderer?.invoke?.('storage:get-items'))
            .then((items) => {
                const v = items && typeof items === 'object'
                    ? (items['agy.onboarding.lastLoginIsGcpTos'] ?? items['jetski.onboarding.lastLoginIsGcpTos'])
                    : undefined;
                if (v === 'true' || v === 'false') {
                    cachedTos = v;
                }
            })
            .catch(() => {});
        _el.ipcRenderer?.on?.('storage:changed', (_e, ch) => {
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
            await _el.ipcRenderer?.invoke?.('storage:update-items', {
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
        if (_el.contextBridge?.exposeInMainWorld) {
            _el.contextBridge.exposeInMainWorld('__agyEnsureOnboardingSync', (em) => ensurePreRefreshSync(em));
        } else {
            g.__agyEnsureOnboardingSync = (em) => ensurePreRefreshSync(em);
        }
    } catch (_) {
        try { g.__agyEnsureOnboardingSync = (em) => ensurePreRefreshSync(em); } catch (__) {}
    }
    const wf = _el.webFrame;
    const run = (code) => void Promise.resolve(wf?.['execute' + 'JavaScript']?.(code)).catch(() => {});
    run(%q);
    let localVer = %d;
    const maybeHotUpgradeObserver = async (remoteVer) => {
        const rv = Number(remoteVer || 0);
        if (!(rv > localVer)) {
            return;
        }
        try {
            const r = await fetch(base + '/api/ui-sync/observer.js', { cache: 'no-store' });
            if (r && r.ok) {
                const js = await r.text();
                if (typeof js === 'string' && js.indexOf('__agyUiSyncVer') !== -1) {
                    localVer = rv;
                    run(js);
                }
            }
        } catch (_) {}
    };
    let seq = 0;
    let hadProxyOverride = false;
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
                await maybeHotUpgradeObserver(data?.observer_ver);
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
                    const wantProxy = Boolean(data?.proxy_override);
                    if (wantProxy || hadProxyOverride) {
                        hadProxyOverride = wantProxy;
                        run('window.__agySetProxyEmail&&window.__agySetProxyEmail(' + JSON.stringify(wantProxy ? (data?.email || '') : '') + ',' + JSON.stringify(wantProxy ? (data?.display_name || '') : '') + ',' + JSON.stringify(wantProxy ? (data?.avatar_url || '') : '') + ')');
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
if (typeof isRemoteWindow === 'boolean' ? !isRemoteWindow : true) {
    installAgyUiStatusObserver();
}`, BridgeMarker, base, mainHook, ObserverVersion)
}
