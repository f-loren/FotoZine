{
// FotoZine guided trial: the five steps of docs/PERCORSO.md as one working app window (sample data, nothing saved).
const $=(s,r=document)=>r.querySelector(s),$$=(s,r=document)=>[...r.querySelectorAll(s)];
const esc=s=>String(s).replace(/[&<>"']/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;',"'":'&#39;'}[c]));
const IC={back:'<path d="M15 18l-6-6 6-6"/>',plus:'<path d="M12 5v14M5 12h14"/>',check:'<path d="M5 12.5l4.5 4.5L19 7.5"/>',
 undo:'<path d="M9 14L4 9l5-5"/><path d="M4 9h10a6 6 0 0 1 0 12h-3"/>',text:'<path d="M5 7V5h14v2M12 5v14M9 19h6"/>',
 dl:'<path d="M12 4v11M7 10l5 5 5-5M5 20h14"/>',warn:'<path d="M12 4l9 16H3z"/><path d="M12 10v4M12 17h.01"/>',arrow:'<path d="M5 12h14M13 6l6 6-6 6"/>',
 folder:'<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2z"/>',lock:'<rect x="5" y="11" width="14" height="9" rx="2"/><path d="M8 11V8a4 4 0 0 1 8 0v3"/>',
 printer:'<path d="M7 9V4h10v5M7 17H5a2 2 0 0 1-2-2v-4a2 2 0 0 1 2-2h14a2 2 0 0 1 2 2v4a2 2 0 0 1-2 2h-2M7 14h10v6H7z"/>',
 shop:'<path d="M4 10h16v10H4zM3 10l2-6h14l2 6M9 20v-5h6v5"/>',group:'<circle cx="9" cy="8" r="3"/><path d="M3 19a6 6 0 0 1 12 0"/><circle cx="17" cy="9" r="2.5"/><path d="M16 14a5 5 0 0 1 5 5"/>',
 info:'<circle cx="12" cy="12" r="9"/><path d="M12 11v5M12 8h.01"/>',heart:'<path d="M12 20s-7-4.4-7-10a4 4 0 0 1 7-2.6A4 4 0 0 1 19 10c0 5.6-7 10-7 10z" fill="currentColor"/>'};
const ic=n=>`<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${IC[n]}</svg>`;
const CUR='<svg viewBox="0 0 16 16" aria-hidden="true"><path d="M2 1l11 6-5 1.5L5.5 14z" fill="currentColor" stroke="#fff" stroke-width="1"/></svg>';
const P=318,H=451,MM=P/148,M=10*MM,BL=3*MM,SNAP=6; // page size on the desk in px, px per mm, safe margin, bleed, snap distance
const PT=0.3528*MM; // px per typographic point at this size
const SIZES={didascalia:['Didascalia',9],testo:['Testo',11],titolo:['Titolo',30]};
const NOMI={A:'Anna',B:'Bruno',Tu:'Tu'};
const mk=(al,l)=>l.map(([cls,chi,cuori,w,h],i)=>({id:al+i,al,cls,chi,cuori,w,h}));
const ALB=[
 {id:'notte',nome:'Uscita di notte',quando:'11 gennaio',foto:mk('notte',[['f1','A',7,4000,2667],['f3','B',6,2400,1600],['f5','Tu',5,2667,4000],['f7','A',5,4000,2667],['f6','Tu',4,1800,1200],['f9','B',4,4000,2667],['f2','A',3,2667,4000],['f10','B',3,2400,1600],['f11','Tu',2,4000,2667],['f12','Tu',1,1800,1200],['f4','B',0,4000,2667],['f8','A',0,2400,1600]])},
 {id:'finestre',nome:'Tema «Finestre»',quando:'tema di febbraio',foto:mk('finestre',[['g1','A',6,4000,2667],['g4','A',5,2667,4000],['g2','B',4,4000,2667],['g5','B',3,2400,1600],['g7','A',2,4000,2667],['g6','Tu',1,2667,4000],['g8','B',1,4000,2667],['g3','Tu',0,1800,1200]])},
 {id:'mare',nome:'Uscita al mare',quando:'3 agosto',foto:mk('mare',[['f8','B',5,4000,2667],['f11','A',4,2667,4000],['f12','Tu',2,4000,2667],['g6','B',2,2400,1600],['g8','A',1,4000,2667],['f6','Tu',0,4000,2667]])}];
const FOTO={};ALB.forEach(a=>a.foto.forEach(f=>FOTO[f.id]=f));
const STEPS=['Entra','Nuovo numero','Scegli le foto','Impagina','Esporta'];
let S,seq=0;const uid=()=>'i'+ ++seq;
const fresh=()=>({step:0,creato:false,nome:'Numero 1 · Di notte',pagine:16,chi:'gruppo',album:['notte','finestre'],filtro:'tutti',tavolo:[],spreads:null,sp:1,sel:[],guide:true,dove:'casa',undo:[],pan:null,edit:null,visto:{},toast:null});
S=fresh();
const app=$('#app'),wrap=$('#wrap');

// ---------- helpers ----------
const albumFoto=()=>ALB.filter(a=>S.album.includes(a.id)).flatMap(a=>a.foto);
const label=i=>{const n=S.pagine;if(!i)return'Copertina e retro';const a=2*i;return`${a}-${a+1}`+(a===n/2?', centrale':'')+(i===n/2-1?', colophon':'')};
const all=()=>(S.spreads||[]).flat();
const get=id=>S.spreads[S.sp].find(i=>i.id===id);
const ppi=it=>{const f=FOTO[it.f];return Math.round(Math.min(f.w/(it.w/MM/25.4),f.h/(it.h/MM/25.4)))};
const lev=p=>p>=240?['ok','Si stampa bene']:p>=150?['lim','Al limite']:['no','Troppo grande per questa foto'];
const used=id=>all().filter(i=>i.f===id).length;
const volte=n=>n?`usata ${n} ${n>1?'volte':'volta'}`:'';
const photoCss=(it,k=1)=>{const f=FOTO[it.f],a=f.w/f.h,w=it.w*k,h=it.h*k,bw=w/h>a?w:h*a,bh=w/h>a?w/a:h;
 return`left:${it.x*k}px;top:${it.y*k}px;width:${w}px;height:${h}px;background-size:${bw}px ${bh}px;background-position:${it.ox??50}% ${it.oy??50}%`};
const fit=(f,x,y,w,h,by='Tu')=>({id:uid(),k:'ph',f:f.id,x,y,w,h:h??w*f.h/f.w,ox:50,oy:50,by});
const colophon=()=>{const chi=[...new Set(all().filter(i=>i.k==='ph').map(i=>NOMI[FOTO[i.f].chi]))].map(n=>n==='Tu'?'te':n);
 const al=[...new Set(all().filter(i=>i.k==='ph').map(i=>FOTO[i.f].al))].map(a=>ALB.find(x=>x.id===a).nome);
 return(chi.length?`Foto di ${chi.length>1?chi.slice(0,-1).join(', ')+' e '+chi.at(-1):chi[0]}. `:'Le foto e i loro autori arrivano qui da soli. ')+(al.length?al.join(', ')+'. ':'')+'Fatto con FotoZine.'};
function initSpreads(){
 const n=S.pagine/2,sp=Array.from({length:n},()=>[]);
 sp[0].push({id:uid(),k:'tx',x:P+M,y:H*.66,w:P-2*M,size:'titolo',font:'serif',t:S.nome,by:'auto'});
 sp[n-1].push({id:uid(),k:'colo',x:P+M,y:H-M-58,w:P-2*M,size:'didascalia',font:'sans',t:'',by:'auto'});
 if(S.chi==='gruppo'){const fa=albumFoto().filter(f=>f.chi==='A').slice(0,2);if(fa[0])sp[2].push(fit(fa[0],M,M+20,P-2*M,null,'A'));if(fa[1])sp[2].push(fit(fa[1],P+M+30,M+40,P-2*M-60,null,'A'))}
 S.spreads=sp;S.sp=1;S.sel=[];S.undo=[]}
function ensure(step){ // jumping ahead in the trial fills what the earlier steps would have set
 if(step>=2)S.creato=true;
 if(step>=3&&!S.tavolo.length)S.tavolo=albumFoto().slice(0,10).map(f=>f.id);
 if(step>=3&&(!S.spreads||S.spreads.length!==S.pagine/2))initSpreads()}
const pushUndo=snap=>{S.undo.push(snap);if(S.undo.length>60)S.undo.shift()};
const snapNow=()=>JSON.stringify(S.spreads);
function undo(){const s=S.undo.pop();if(!s)return toast('Non c\'è niente da annullare.');S.spreads=JSON.parse(s);S.sel=S.sel.filter(id=>get(id));drawDesk()}
let toastT;function toast(t,act){S.toast={t,act};clearTimeout(toastT);toastT=setTimeout(()=>{S.toast=null;if(S.step===3)drawHint()},act?6000:3500);if(S.step===3)drawHint();else{const h=$('.hint',app);if(h)h.remove();app.querySelector('.vw').insertAdjacentHTML('beforeend',`<div class="hint toast" role="status">${ic('info')}<span>${esc(t)}</span></div>`);setTimeout(()=>$('.toast',app)?.remove(),3500)}}

// ---------- screens ----------
const stepsBar=now=>`<div class="grp mid"><ol class="steps">${['Scegli le foto','Impagina','Esporta'].map((t,i)=>`${i?'<li class="sep"></li>':''}<li class="${i+2<now?'done':i+2===now?'now':''}"><button data-act="go" data-v="${i+2}"${i+2===now?' aria-current="step"':''}><b>${i+2<now?ic('check'):i+1}</b>${t}</button></li>`).join('')}</ol></div>`;
const people=()=>`<span class="people"><span class="av p0" title="Tu">Tu</span>${S.chi==='gruppo'?'<span class="av p1" title="Anna, sta lavorando alle pagine 4-5">A</span>':''}</span>`;
const back=v=>`<button class="back" data-act="go" data-v="${v}" aria-label="Indietro">${ic('back')}</button>`;

function vNumeri(){
 const mio=S.creato?`<button class="issue" data-act="go" data-v="3"><span class="pg"><span class="ph f3 full" style="position:absolute;inset:0"></span><span class="cov-t">${esc(S.nome.split('·').pop().trim())}</span></span><span class="i-meta"><span class="i-name">${esc(S.nome)}</span><span class="note">${S.pagine} pagine, cambiato ora</span>${S.chi==='gruppo'?`<span class="here"><span class="people"><span class="av sm p1">A</span></span>Anna ci lavora ora</span>`:''}<span class="btn">Apri</span></span></button>`:'';
 const vec=`<button class="issue" data-act="toast" data-v="Nella prova si apre solo il numero che crei tu."><span class="pg"><span class="ph g3 m-mar"></span><span class="cov-t dark">Prova</span></span><span class="i-meta"><span class="i-name">Numero 0 · Prova</span><span class="note">8 pagine, PDF esportato il 2 dicembre</span><span class="btn">Apri</span></span></button>`;
 return`<header class="bar"><div class="grp"><span class="logo">FotoZine</span></div><div class="grp end">${people()}<button class="btn pri" data-act="go" data-v="1">${ic('plus')}Nuovo numero</button></div></header>
<main class="body"><div class="guide"><h1 class="h1">I tuoi numeri</h1><p class="lead">Apri un numero per continuare a lavorarci, oppure creane uno nuovo.</p></div>
<h2 class="h2" style="margin-bottom:14px">Del gruppo</h2><div class="issues">${S.chi==='gruppo'?mio:''}${vec}<button class="add" data-act="go" data-v="1">${ic('plus')}Nuovo numero</button></div>
<section class="mine"><h2 class="h2">${ic('lock')}Solo tuoi</h2><p class="note">Li vedi solo tu. Puoi passarli al gruppo quando vuoi.</p><div class="issues">${S.chi==='io'?mio:''}<button class="issue" data-act="toast" data-v="Nella prova si apre solo il numero che crei tu."><span class="pg"><span class="ph f8 m-small"></span><span class="cov-t dark">Copertine</span></span><span class="i-meta"><span class="i-name">Prove di copertina</span><span class="note">8 pagine</span><span class="btn">Apri</span></span></button></div></section></main>`}

function vNuovo(){
 const fo=albumFoto().length,ok=S.nome.trim()&&S.album.length;
 return`<header class="bar"><div class="grp">${back(0)}<span class="ttl">Nuovo numero</span></div></header>
<main class="body"><div class="guide"><h1 class="h1">Nuovo numero</h1><p class="lead">Dagli un nome, scegli quante pagine e da quali album prendere le foto. Tutto si può cambiare anche dopo.</p></div>
<div class="setup"><div>
<div class="fld"><label class="lbl" for="nome">Nome</label><input class="big-in" id="nome" type="text" value="${esc(S.nome)}" autocomplete="off"></div>
<div class="fld" role="radiogroup" aria-labelledby="pp-l"><span class="lbl" id="pp-l">Pagine, a gruppi di 4 perché il libretto è fatto di fogli piegati</span><div class="pages">${[8,12,16,20,24].map(n=>`<label class="${S.pagine===n?'on':''}"><input class="vh" type="radio" name="pp" value="${n}"${S.pagine===n?' checked':''}>${n}<span>${n/4} fogli A4</span></label>`).join('')}</div></div>
<div class="fld" role="radiogroup" aria-labelledby="chi-l"><span class="lbl" id="chi-l">Chi ci lavora</span><div class="choice sm">${[['gruppo','group','Il gruppo','Tutti alla pari, anche insieme dal vivo.'],['io','lock','Solo io','Lo vedi solo tu, finché non lo passi al gruppo.']].map(([v,i,t,n])=>`<label class="opt${S.chi===v?' on':''}"><input class="vh" type="radio" name="chi" value="${v}"${S.chi===v?' checked':''}><span class="opt-i">${ic(i)}</span><span><b>${t}</b><span class="note">${n}</span></span><span class="tick">${S.chi===v?ic('check'):''}</span></label>`).join('')}</div></div>
</div><div><span class="lbl" style="display:block;margin-bottom:8px">Foto da questi album</span><div class="al-list">${ALB.map(a=>{const on=S.album.includes(a.id);return`<label class="album row-a${on?' on':''}"><input class="vh" type="checkbox" name="al" value="${a.id}"${on?' checked':''}><span class="mosaic">${a.foto.slice(0,3).map(f=>`<span class="ph ${f.cls}"></span>`).join('')}</span><span class="al-t"><b>${a.nome}</b><span class="note">${a.foto.length} foto, ${a.quando}</span><br><span class="al-state">${on?'Preso':'Clic per prenderlo'}</span></span><span class="tick">${on?ic('check'):''}</span></label>`}).join('')}</div></div></div></main>
<footer class="foot"><button class="btn ghost" data-act="go" data-v="0">Annulla</button><span class="note" id="riass">${S.album.length?`${S.pagine} pagine A5, ${S.album.length} album, ${fo} foto. Dopo: scegli le foto.`:'Prendi almeno un album: le foto del numero arrivano da lì.'}</span><button class="btn pri big" data-act="crea"${ok?'':' aria-disabled="true"'}>Crea il numero${ic('arrow')}</button></footer>`}

function vFoto(){
 const al=ALB.filter(a=>S.album.includes(a.id)&&(S.filtro==='tutti'||S.filtro===a.id));
 return`<header class="bar"><div class="grp">${back(0)}<span class="ttl">${esc(S.nome)}</span></div>${stepsBar(2)}<div class="grp end"><span class="tray-n"><b>${S.tavolo.length}</b> foto sul tavolo</span><button class="btn pri" data-act="go" data-v="3"${S.tavolo.length?'':' aria-disabled="true"'}>Impagina${ic('arrow')}</button></div></header>
<main class="body"><div class="guide"><h1 class="h1">Scegli le foto del numero</h1><p class="lead">Fai clic sulle foto che vuoi usare: vanno sul tavolo, da cui poi le metti nelle pagine. Le hai scelte e non ti convincono? Un altro clic e tornano qui.</p></div>
<div class="tools">${[['tutti','Tutti gli album'],...ALB.filter(a=>S.album.includes(a.id)).map(a=>[a.id,`${a.nome}, ${a.foto.length}`])].map(([v,t])=>`<button class="chip${S.filtro===v?' on':''}" data-act="filtro" data-v="${v}" aria-pressed="${S.filtro===v}">${esc(t)}</button>`).join('')}<span class="chip ord">In ordine di cuori</span></div>
${al.map(a=>`<h2 class="h3">${a.nome}</h2><div class="grid">${[...a.foto].sort((x,y)=>y.cuori-x.cuori).map(f=>{const on=S.tavolo.includes(f.id),u=used(f.id);return`<button class="tw${on?' on':''}" data-act="tavolo" data-v="${f.id}" aria-pressed="${on}" aria-label="Foto di ${NOMI[f.chi]}, ${f.cuori} cuori${on?', sul tavolo':''}"><span class="th"><span class="ph ${f.cls} full"></span><span class="chk">${on?ic('check'):''}</span>${f.cuori?`<span class="cnt">${ic('heart')}${f.cuori}</span>`:''}</span><span class="tw-n">${NOMI[f.chi]}${u?' · '+volte(u):''}</span></button>`}).join('')}</div>`).join('')}</main>`}

function vScrivania(){
 return`<header class="bar"><div class="grp">${back(0)}<span class="ttl">${esc(S.nome)}</span><span class="sub" id="sub"></span></div>${stepsBar(3)}<div class="grp end">${people()}<button class="btn" data-act="go" data-v="4">Esporta${ic('arrow')}</button></div></header>
<aside class="lib" aria-label="Foto sul tavolo"><button class="btn pri wide" data-act="testo">${ic('text')}Aggiungi un testo</button><h2 class="h3">Sul tavolo, ${S.tavolo.length} foto</h2><p class="note small" style="margin-top:-8px">Trascinale sulla pagina, dove vuoi.</p>
<div class="lib-g">${S.tavolo.map(id=>{const f=FOTO[id],u=used(id);return`<button class="tt" data-f="${id}" aria-label="Metti sulla pagina la foto di ${NOMI[f.chi]}${u?', '+volte(u):''}"><span class="ph ${f.cls} full"></span>${u?`<span class="cnt">${u}</span>`:''}</button>`}).join('')}</div>
<h2 class="h3">Parti da un modello</h2><div class="tpl-row">${TPL.map((t,i)=>`<button data-act="modello" data-v="${i}"><span class="pg">${t.ico}</span>${t.nome}</button>`).join('')}</div></aside>
<section class="desk" aria-label="Doppia pagina"><div class="dtools"><button class="btn" data-act="undo">${ic('undo')}Annulla</button><button class="sw${S.guide?' on':''}" data-act="guide" role="switch" aria-checked="${S.guide}">Guide di stampa<i></i></button></div>
<div class="big" id="big"><span class="pg"></span><span class="pg"></span><div class="layer" id="layer"></div><div class="ov" id="ov"></div></div><div id="hint"></div></section>
<aside class="insp" id="insp" aria-live="polite"></aside><footer class="strip" id="strip"></footer>`}

const TPL=[
 {nome:'Margine',ico:'<span class="ph m-mar"></span>',f:[[.12,.1,.76,.66],[1.12,.1,.76,.66]]},
 {nome:'Al vivo',ico:'<span class="ph full"></span>',f:[[1,-BL/H,1+BL/P,1+2*BL/H]],t:[[.12,.78,.76,'didascalia','Una notte in giro per la città, a gennaio.']]},
 {nome:'Due foto',ico:'<span class="ph m-two1"></span><span class="ph m-two2"></span>',f:[[.1,.08,.8,.41],[.1,.51,.8,.41],[1.12,.1,.76,.66]]},
 {nome:'Testo',ico:'<span class="m-txt"></span>',f:[[1.12,.1,.76,.66]],t:[[.14,.12,.72,'titolo','Di notte'],[.14,.32,.72,'testo','Siamo usciti alle nove, con il treppiede e poca voglia di tornare.']]}];

function vEsporta(){
 const n=S.pagine,iss=issues(),casa=S.dove==='casa';
 const fogli=Array.from({length:n/4},(_,i)=>`<div class="imp-r"><span>Foglio ${i+1}</span><span class="a4"><b>${n-2*i}</b><b${i?'':' class="c"'}>${1+2*i}</b></span><span class="a4"><b>${2+2*i}</b><b>${n-1-2*i}</b></span></div>`).join('');
 return`<header class="bar"><div class="grp">${back(0)}<span class="ttl">${esc(S.nome)}</span></div>${stepsBar(4)}<div class="grp end"><button class="btn pri" data-act="pdf">${ic('dl')}Esporta il PDF</button></div></header>
<main class="body cols"><div><div class="guide"><h1 class="h1">Dove stampi?</h1><p class="lead">Prima guarda le cose da sistemare, poi scegli: a casa esce il libretto da stampare fronte-retro su A4, in copisteria le pagine in ordine con l'abbondanza.</p></div>
<h2 class="h3">Da sistemare</h2><div class="card list">${iss.map(([d,t,sp,id])=>`<div class="li"><i class="dot ${d}"></i><span>${t}</span>${sp!=null?`<button class="btn ghost" data-act="vai" data-v="${sp}" data-id="${id||''}">Vai alla pagina${ic('arrow')}</button>`:''}</div>`).join('')}</div>
<div class="ex-opts" role="radiogroup" aria-label="Dove stampi">${[['casa','printer','A casa',`Libretto su ${n/4} fogli A4 fronte-retro: si volta sul lato corto, poi si piega e si spilla.`],['copisteria','shop','In copisteria',`Le ${n} pagine A5 in ordine, con 3 mm di abbondanza per il taglio.`]].map(([v,i,t,d])=>`<label class="opt${S.dove===v?' on':''}"><input class="vh" type="radio" name="dove" value="${v}"${S.dove===v?' checked':''}><span class="opt-i">${ic(i)}</span><span><b>${t}</b><span class="note">${d}</span></span><span class="tick">${S.dove===v?ic('check'):''}</span></label>`).join('')}</div>
<p class="rowi note">${ic('folder')}Il PDF va nella cartella «Fanzine», dove lo vede anche l'archivio di FrameClub.</p><p class="warnrow" style="margin-top:12px">${ic('warn')}Stampa dal PDF, non dalla finestra del browser: sposterebbe la pagina di qualche millimetro.</p></div>
<aside class="card imp">${casa?`<div class="imp-h"><h2 class="h3" style="margin:0">Come escono i fogli</h2></div><p class="note">Ogni foglio A4 porta quattro pagine: due davanti e due dietro.</p><div class="imp-r"><span></span><span>Davanti</span><span>Dietro</span></div>${fogli}<p class="note" style="margin-top:14px">Il foglio ${n/4} sta al centro: lì passano i punti metallici.</p>`
 :`<div class="imp-h"><h2 class="h3" style="margin:0">Le pagine in ordine</h2></div><p class="note">Un PDF di ${n} pagine A5, ognuna con 3 mm di abbondanza e i segni di taglio.</p><div class="pgs">${Array.from({length:n},(_,i)=>`<span>${i+1}</span>`).join('')}</div>`}</aside></main>`}

function issues(){
 const out=[];S.spreads.forEach((sp,i)=>{
  const ph=sp.filter(x=>x.k==='ph');
  ph.forEach(x=>{const p=ppi(x),[d]=lev(p);if(d!=='ok')out.push([d,`<b>Pagine ${label(i).split(',')[0]}</b>: ${d==='no'?'foto troppo grande per i suoi pixel':'foto al limite'}, ${p} ppi`,i,x.id])});
  sp.filter(x=>x.k!=='ph').forEach(x=>{const el=x.h||40,pg=x.x+x.w/2<P?0:P;if(x.x<pg+M-1||x.x+x.w>pg+P-M+1||x.y<M-1||x.y+el>H-M+1)out.push(['lim',`<b>Pagine ${label(i).split(',')[0]}</b>: testo troppo vicino al taglio`,i,x.id])});
  if(i&&!sp.length)out.push(['lim',`<b>Pagine ${label(i)}</b>: ancora vuote`,i])});
 if(!out.length)out.push(['ok','Foto e testi a posto, colophon pronto']);
 return out.slice(0,6)}

const VIEWS=[vNumeri,vNuovo,vFoto,vScrivania,vEsporta];
function go(step){
 ensure(step);S.step=step;S.sel=[];S.pan=null;S.edit=null;
 app.innerHTML=`<div class="vw">${VIEWS[step]()}</div>`;
 if(step===3)drawDesk();
 $$('.pv ol button').forEach((b,i)=>{if(i===step)b.setAttribute('aria-current','step');else b.removeAttribute('aria-current')})}

// ---------- desk ----------
function itemHtml(it,k=1,mini=false){
 if(it.k==='ph')return mini?`<span class="ph ${FOTO[it.f].cls}" style="${photoCss(it,k)}"></span>`:`<div class="it ph ${FOTO[it.f].cls}${S.pan===it.id?' pan':''}" data-id="${it.id}" style="${photoCss(it)}" role="img" aria-label="Foto di ${NOMI[FOTO[it.f].chi]}"></div>`;
 const t=it.k==='colo'?colophon()+(it.t?'\n'+it.t:''):it.t,fs=SIZES[it.size][1]*PT;
 if(mini)return`<span class="ln" style="left:${it.x*k}px;top:${it.y*k}px;width:${it.w*k}px;height:${Math.max(2,(it.h||fs*1.3)*k)}px"></span>`;
 return`<div class="it tx ${it.font}" data-id="${it.id}" style="left:${it.x}px;top:${it.y}px;width:${it.w}px;font-size:${fs}px;font-weight:${it.size==='titolo'?500:400}">${esc(t)}</div>`}
function drawDesk(){
 const sp=S.spreads[S.sp],pn=S.sp?[2*S.sp,2*S.sp+1]:[S.pagine,1];
 $('#sub').textContent=S.sp?'Pagine '+pn.join('-'):'Copertina e retro';
 $('#layer').innerHTML=sp.map(it=>itemHtml(it)).join('');
 $$('#layer .tx').forEach(el=>{const it=get(el.dataset.id);it.h=el.offsetHeight});
 drawOv();drawInsp();drawStrip();drawHint();
 if(S.sp===2)S.visto.anna=true}
function guides(){return S.guide?`<i class="gd-b"></i><i class="gd-s" style="left:${M}px"></i><i class="gd-s" style="left:${P+M}px"></i><i class="gd-f"></i><span class="gd-l" style="left:-7px;top:-26px">Abbondanza 3 mm</span><span class="gd-l" style="left:${P}px;top:-36px;transform:translateX(-50%)">Piega</span><span class="gd-l" style="left:${2*P-M}px;top:-26px;transform:translateX(-100%)">Margine sicuro</span>`:''}
function drawOv(snaps=[],marq){
 const sel=S.sel.map(get).filter(Boolean);let h=guides();
 if(sel.length){const b=bbox(sel);h+=`<span class="selbox" style="left:${b.x}px;top:${b.y}px;width:${b.w}px;height:${b.h}px">${sel.length===1&&!S.edit?(sel[0].k==='ph'?['nw','ne','sw','se','n','s','w','e']:['w','e']).map(d=>`<i data-h="${d}"></i>`).join(''):''}</span>`;
  if(sel.length===1&&sel[0].k==='ph'){const p=ppi(sel[0]),[d,t]=lev(p);h+=`<span class="badge" style="left:${b.x+b.w-96}px;top:${b.y+10}px"><i class="dot ${d}"></i>${p} ppi</span>`}}
 snaps.forEach(s=>{h+=s.ax==='x'?`<i class="snapy" style="left:${s.v}px"></i>`:`<i class="snapx" style="top:${s.v}px"></i>`});
 if(snaps[0])h+=`<span class="snap-t" style="left:${snaps[0].lx}px;top:${snaps[0].ly}px">${snaps[0].t}</span>`;
 if(marq)h+=`<span class="marq" style="left:${marq.x}px;top:${marq.y}px;width:${marq.w}px;height:${marq.h}px"></span>`;
 if(S.chi==='gruppo'&&S.sp===2)h+=`<span class="cur live" style="left:${P+80}px;top:120px">${CUR}<b>A</b></span>`;
 $('#ov').innerHTML=h}
const bbox=l=>{const x=Math.min(...l.map(i=>i.x)),y=Math.min(...l.map(i=>i.y)),r=Math.max(...l.map(i=>i.x+i.w)),b=Math.max(...l.map(i=>i.y+(i.h||20)));return{x,y,w:r-x,h:b-y}};
function drawInsp(){
 const sel=S.sel.map(get).filter(Boolean),it=sel[0];let h;
 if(!sel.length){const ph=S.spreads[S.sp].filter(i=>i.k==='ph'),bad=ph.filter(i=>ppi(i)<240).length;
  h=`<h2 class="h3">${label(S.sp)}</h2><p class="note">Trascina una foto dal tavolo dove vuoi sulla pagina, poi spostala e allargala: le guide e la calamita la tengono in ordine. Se preferisci, parti da un modello.</p>
  ${ph.length?`<div class="${bad?'sema':'sema ok-s'}" style="${bad?'':'background:#f1efea;color:#1c1b19'}"><i class="dot ${bad?'lim':'ok'}"></i><span>${bad?`<b>${bad} ${bad>1?'foto':'foto'} al limite.</b> Selezionala per vedere che cosa fare.`:'Tutte le foto di queste pagine si stampano bene.'}</span></div>`:''}
  <dl class="keys"><dt>Clic</dt><dd>scegli; con ⇧ o ⌘ ne aggiungi altre</dd><dt>Trascina</dt><dd>sul vuoto: un rettangolo sceglie più cose</dd><dt>Frecce</dt><dd>spostano di 1 mm, con ⇧ di 10</dd><dt>⌘Z</dt><dd>annulla il tuo ultimo gesto</dd><dt>Canc</dt><dd>toglie dalla pagina</dd></dl>`}
 else if(sel.length>1)h=`<h2 class="h3">${sel.length} cose scelte</h2><p class="note">Spostale insieme trascinandole o con le frecce. La calamita allinea il gruppo intero.</p><div class="acts col"><button class="btn" data-act="togli">Togli dalla pagina</button></div>`;
 else if(it.k==='ph'){const p=ppi(it),[d,t]=lev(p),f=FOTO[it.f],al=ALB.find(a=>a.id===f.al);
  h=`<h2 class="h3">Foto</h2><div class="sema" style="${d==='ok'?'background:#f1efea;color:#1c1b19':''}"><i class="dot ${d}"></i><span><b>${t}.</b> ${p} punti per pollice a questa misura${d==='ok'?'.':d==='lim'?': un po\' più piccola si stampa meglio.':': rimpiccioliscila o scegline un\'altra.'}</span></div>
  <div class="dims"><div class="fld"><span class="lbl">Larghezza</span><span class="ro">${Math.round(it.w/MM)} mm</span></div><div class="fld"><span class="lbl">Altezza</span><span class="ro">${Math.round(it.h/MM)} mm</span></div></div>
  <p class="note">Le proporzioni restano: se tiri un lato, la foto si ritaglia e non si deforma. Doppio clic per spostarla dentro la cornice.</p>
  <div class="acts col"><button class="btn" data-act="vivo">Porta al vivo</button><button class="btn" data-act="intera">Rimetti la foto intera</button><button class="btn ghost" data-act="togli">Togli dalla pagina</button></div><p class="note small">Foto di ${NOMI[f.chi]}, ${al.nome}.${it.by==='A'?' L\'ha messa Anna.':''}</p>`}
 else if(it.k==='colo')h=`<h2 class="h3">Colophon</h2><p class="note">FotoZine lo scrive da sola con gli autori e gli album delle foto usate nel numero, e lo aggiorna quando cambi le foto.</p><div class="fld"><label class="lbl" for="riga">Una riga in più</label><input id="riga" class="ro" style="border:0;width:100%" value="${esc(it.t)}" placeholder="Per esempio: stampato in 30 copie"></div>`;
 else h=`<h2 class="h3">Testo</h2><div class="fld"><span class="lbl">Carattere</span><div class="seg">${[['serif','Con grazie'],['sans','Senza grazie']].map(([v,t])=>`<button class="chip${it.font===v?' on':''}" data-act="font" data-v="${v}" aria-pressed="${it.font===v}">${t}</button>`).join('')}</div></div>
  <div class="fld"><span class="lbl">Misura</span><div class="seg">${Object.entries(SIZES).map(([v,[t,pt]])=>`<button class="chip${it.size===v?' on':''}" data-act="size" data-v="${v}" aria-pressed="${it.size===v}">${t}, ${pt} pt</button>`).join('')}</div></div>
  <div class="fld"><label class="lbl" for="tx">Testo</label><textarea id="tx">${esc(it.t)}</textarea></div>
  <p class="note">Si aggancia ai margini e alle foto come le foto. Non scende sotto i 7 punti, che stampati non si leggono. Doppio clic sul testo per scriverlo sulla pagina.</p><div class="acts col"><button class="btn ghost" data-act="togli">Togli dalla pagina</button></div>`;
 $('#insp').innerHTML=h}
function drawStrip(){
 const k=44/P;
 $('#strip').innerHTML=`<span class="strip-h"><b>Tutte le pagine</b>${S.pagine} pagine, a due a due come nel libretto</span>`+S.spreads.map((sp,i)=>{
  const warn=sp.some(x=>x.k==='ph'&&ppi(x)<240);
  return`<button class="mini${i===S.sp?' on':''}" data-act="apri" data-v="${i}" aria-label="Apri ${label(i)}"${i===S.sp?' aria-current="true"':''}><span class="pp"><span class="pg"></span><span class="pg"></span><span class="lay">${sp.map(it=>itemHtml(it,k,true)).join('')}</span><i class="fold"></i>${S.chi==='gruppo'&&i===2?'<span class="av sm p1">A</span>':''}${warn?`<span class="ic w">${ic('warn')}</span>`:''}</span>${label(i)}</button>`}).join('')}
function hintText(){
 const mine=k=>all().some(i=>i.k===k&&i.by==='Tu');
 if(!mine('ph'))return'Trascina una foto dal tavolo dove vuoi sulla pagina.';
 if(!S.visto.mosso)return'Spostala, o allargala dagli angoli: le linee viola la allineano ai margini e alle altre foto.';
 if(!mine('tx'))return'Aggiungi un testo, poi scrivilo con un doppio clic sulla pagina.';
 if(S.chi==='gruppo'&&!S.visto.anna)return'Anna sta lavorando alle pagine 4-5: aprile dalla striscia qui sotto.';
 return'Le altre pagine sono nella striscia qui sotto. Quando il numero ti piace, Esporta.'}
function drawHint(){const t=S.toast;$('#hint').innerHTML=t?`<div class="hint toast" role="status">${ic('info')}<span>${esc(t.t)}</span>${t.act?`<button class="btn" data-act="undo">Annulla</button>`:''}</div>`:`<div class="hint" role="status">${ic('info')}<span>${esc(hintText())}</span></div>`}

// ---------- snapping ----------
function lines(ex){
 const xs=[[0,'al bordo'],[M,'agganciata al margine'],[P/2,'al centro della pagina'],[P-M,'agganciata al margine'],[P,'alla piega'],[P+M,'agganciata al margine'],[1.5*P,'al centro della pagina'],[2*P-M,'agganciata al margine'],[2*P,'al bordo']],
  ys=[[0,'al bordo'],[M,'agganciata al margine'],[H/2,'al centro della pagina'],[H-M,'agganciata al margine'],[H,'al bordo']];
 S.spreads[S.sp].filter(i=>!ex.includes(i.id)).forEach(i=>{xs.push([i.x,'allineata'],[i.x+i.w,'allineata']);ys.push([i.y,'allineata'],[i.y+(i.h||0),'allineata'])});
 return{xs,ys}}
function snapAxis(cands,ls,k){let best=null;cands.forEach(c=>ls.forEach(([v,t])=>{const d=v-c;if(Math.abs(d)<=SNAP/k&&(!best||Math.abs(d)<Math.abs(best.d)))best={d,v,t}}));return best}

// ---------- pointer on the desk ----------
let drag=null;
const pt=e=>{const r=$('#big').getBoundingClientRect(),k=r.width/(2*P);return{x:(e.clientX-r.left)/k,y:(e.clientY-r.top)/k,k}};
app.addEventListener('pointerdown',e=>{
 if(S.step!==3||e.button)return;
 const tt=e.target.closest('.tt'),it=e.target.closest('.it'),hd=e.target.closest('.selbox i'),desk=e.target.closest('.desk');
 if(tt)return startTray(e,tt);
 if(e.target.closest('.dtools,.hint,button'))return;
 if(hd)return startResize(e,hd.dataset.h);
 if(it){if(it.isContentEditable)return;const id=it.dataset.id;
  if(S.pan===id)return startPan(e,get(id));
  if(e.shiftKey||e.metaKey||e.ctrlKey){S.sel=S.sel.includes(id)?S.sel.filter(x=>x!==id):[...S.sel,id];drawOv();drawInsp();return}
  if(!S.sel.includes(id))S.sel=[id];S.pan=null;return startMove(e)}
 if(desk){if(S.edit)return;S.pan=null;startMarq(e)}});
function track(move,up){const mv=e=>move(e),u=e=>{removeEventListener('pointermove',mv);removeEventListener('pointerup',u);removeEventListener('pointercancel',u);up(e)};addEventListener('pointermove',mv);addEventListener('pointerup',u);addEventListener('pointercancel',u)}
function startMove(e){
 e.preventDefault();const s=pt(e),before=snapNow(),sel=S.sel.map(get),o=sel.map(i=>[i.x,i.y]),b0=bbox(sel),ls=lines(S.sel);let moved=false;drawOv();drawInsp();
 track(ev=>{const p=pt(ev);let dx=p.x-s.x,dy=p.y-s.y;if(!moved&&Math.hypot(dx,dy)*p.k<3)return;moved=true;
  const b={x:b0.x+dx,y:b0.y+dy},sx=snapAxis([b.x,b.x+b0.w/2,b.x+b0.w],ls.xs,p.k),sy=snapAxis([b.y,b.y+b0.h/2,b.y+b0.h],ls.ys,p.k),sn=[];
  if(sx){dx+=sx.d;sn.push({ax:'x',v:sx.v,t:sx.t,lx:sx.v+6,ly:b0.y+dy-22})}if(sy){dy+=sy.d;sn.push({ax:'y',v:sy.v,t:sy.t,lx:b0.x+dx,ly:sy.v-22})}
  sel.forEach((i,n)=>{i.x=o[n][0]+dx;i.y=o[n][1]+dy;const el=$(`#layer [data-id="${i.id}"]`);el.style.left=i.x+'px';el.style.top=i.y+'px'});drawOv(sn)},
 ()=>{if(moved){pushUndo(before);S.visto.mosso=true}drawDesk()})}
function startResize(e,d){
 e.preventDefault();e.stopPropagation();const it=get(S.sel[0]),before=snapNow(),o={...it},a=o.w/(o.h||1),ls=lines([it.id]);let moved=false;const tx=it.k!=='ph';
 track(ev=>{const p=pt(ev);moved=true;let{x,y,w,h}=o;const sn=[];
  if(d.includes('e')||d.includes('w')){let ex=d.includes('e')?p.x:p.x;const s=snapAxis([ex],ls.xs,p.k);if(s){ex+=s.d;sn.push({ax:'x',v:s.v,t:s.t,lx:s.v+6,ly:o.y-22})}
   if(d.includes('e'))w=Math.max(20,ex-o.x);else{w=Math.max(20,o.x+o.w-ex);x=o.x+o.w-w}}
  if(!tx&&(d.includes('n')||d.includes('s'))&&d.length===1){let ey=p.y;const s=snapAxis([ey],ls.ys,p.k);if(s){ey+=s.d;sn.push({ax:'y',v:s.v,t:s.t,lx:o.x,ly:s.v-22})}
   if(d==='s')h=Math.max(20,ey-o.y);else{h=Math.max(20,o.y+o.h-ey);y=o.y+o.h-h}}
  if(!tx&&d.length===2){h=w/a;if(d.includes('n'))y=o.y+o.h-h}
  Object.assign(it,{x,y,w,h:tx?it.h:h});const el=$(`#layer [data-id="${it.id}"]`);
  if(tx){el.style.left=x+'px';el.style.width=w+'px';it.h=el.offsetHeight}else el.setAttribute('style',photoCss(it));drawOv(sn)},
 ()=>{if(moved){pushUndo(before);S.visto.mosso=true}drawDesk()})}
function startPan(e,it){
 e.preventDefault();const s=pt(e),before=snapNow(),o=[it.ox,it.oy];
 track(ev=>{const p=pt(ev);it.ox=Math.min(100,Math.max(0,o[0]-(p.x-s.x)/2));it.oy=Math.min(100,Math.max(0,o[1]-(p.y-s.y)/2));$(`#layer [data-id="${it.id}"]`).setAttribute('style',photoCss(it))},()=>{pushUndo(before);drawOv()})}
function startMarq(e){
 const s=pt(e),add=e.shiftKey||e.metaKey||e.ctrlKey,base=add?S.sel:[];let m=null;
 track(ev=>{const p=pt(ev);m={x:Math.min(s.x,p.x),y:Math.min(s.y,p.y),w:Math.abs(p.x-s.x),h:Math.abs(p.y-s.y)};
  const hit=S.spreads[S.sp].filter(i=>i.x<m.x+m.w&&i.x+i.w>m.x&&i.y<m.y+m.h&&i.y+(i.h||20)>m.y).map(i=>i.id);S.sel=[...new Set([...base,...hit])];drawOv([],m)},
 ()=>{if(!m)S.sel=base;drawOv();drawInsp()})}
let justDragged=false;
function startTray(e,tt){
 e.preventDefault();const f=FOTO[tt.dataset.f],s=[e.clientX,e.clientY],k=parseFloat(getComputedStyle(wrap).getPropertyValue('--k'))||1;let g=null;
 track(ev=>{if(!g&&Math.hypot(ev.clientX-s[0],ev.clientY-s[1])<4)return;
  if(!g){g=document.createElement('div');g.className='drag-ph ph '+f.cls;g.style.transform=`scale(${k})`;document.body.append(g)}
  g.style.left=ev.clientX-48*k+'px';g.style.top=ev.clientY-32*k+'px'},
 ev=>{if(!g)return;g.remove();justDragged=true;setTimeout(()=>justDragged=false,0);
  const r=$('#big').getBoundingClientRect();if(ev.clientX<r.left||ev.clientX>r.right||ev.clientY<r.top||ev.clientY>r.bottom)return toast('Lasciala sopra la pagina per metterla lì.');
  const p=pt(ev),w=f.w>f.h?150:105;place(f,p.x-w/2,p.y-w*f.h/f.w/2,w)})}
function place(f,x,y,w){const before=snapNow(),it=fit(f,x,y,w);S.spreads[S.sp].push(it);pushUndo(before);S.sel=[it.id];drawDesk();$(`.lib-g [data-f="${f.id}"]`)?.focus?.()}

// ---------- actions ----------
const ACT={
 go:b=>go(+b.dataset.v),toast:b=>toast(b.dataset.v),
 crea:()=>{S.creato=true;S.spreads=null;S.tavolo=S.tavolo.filter(id=>S.album.includes(FOTO[id].al));go(2)},
 filtro:b=>{S.filtro=b.dataset.v;go(2)},
 tavolo:b=>{const id=b.dataset.v;S.tavolo=S.tavolo.includes(id)?S.tavolo.filter(x=>x!==id):[...S.tavolo,id];const y=$('.body',app).scrollTop;go(2);$('.body',app).scrollTop=y;$(`[data-v="${id}"]`,app)?.focus();$('.vw',app).style.animation='none'},
 testo:()=>{const before=snapNow(),it={id:uid(),k:'tx',x:M+10,y:H-M-70,w:P-2*M-20,size:'testo',font:'serif',t:'Una notte in giro per la città, a gennaio.',by:'Tu'};S.spreads[S.sp].push(it);pushUndo(before);S.sel=[it.id];drawDesk()},
 modello:b=>{if(!S.tavolo.length)return toast('Prima metti qualche foto sul tavolo.');const t=TPL[+b.dataset.v],before=snapNow(),pool=[...S.tavolo].sort((a,c)=>used(a)-used(c));
  const items=t.f.map(([x,y,w,h],n)=>{const f=FOTO[pool[n%pool.length]];return{...fit(f,x*P,y*H,w*P,h*H)}});
  (t.t||[]).forEach(([x,y,w,size,txt])=>items.push({id:uid(),k:'tx',x:x*P,y:y*H,w:w*P,size,font:'serif',t:txt,by:'Tu'}));
  S.spreads[S.sp]=[...S.spreads[S.sp].filter(i=>i.by==='auto'),...items];pushUndo(before);S.sel=[];drawDesk();toast('Modello messo: ora sposta e cambia quello che vuoi.',true)},
 undo:()=>{S.toast=null;undo()},guide:()=>{S.guide=!S.guide;const b=$('.sw',app);b.classList.toggle('on',S.guide);b.setAttribute('aria-checked',S.guide);drawOv()},
 apri:b=>{S.sp=+b.dataset.v;S.sel=[];S.pan=null;drawDesk()},
 togli:()=>{const before=snapNow(),n=S.sel.length;S.spreads[S.sp]=S.spreads[S.sp].filter(i=>!S.sel.includes(i.id)||i.k==='colo');S.sel=[];pushUndo(before);drawDesk();toast(n>1?'Tolte dalla pagina.':'Tolta dalla pagina.',true)},
 vivo:()=>{const it=get(S.sel[0]),before=snapNow(),r=it.x+it.w/2>=P;Object.assign(it,{x:r?P:-BL,y:-BL,w:P+BL,h:H+2*BL});pushUndo(before);drawDesk()},
 intera:()=>{const it=get(S.sel[0]),f=FOTO[it.f],before=snapNow();it.h=it.w*f.h/f.w;it.ox=it.oy=50;pushUndo(before);drawDesk()},
 font:b=>{const it=get(S.sel[0]);pushUndo(snapNow());it.font=b.dataset.v;drawDesk()},
 size:b=>{const it=get(S.sel[0]);pushUndo(snapNow());it.size=b.dataset.v;drawDesk()},
 vai:b=>{go(3);S.sp=+b.dataset.v;S.sel=b.dataset.id?[b.dataset.id]:[];drawDesk()},
 pdf:()=>{const casa=S.dove==='casa',n=S.pagine;app.querySelector('.vw').insertAdjacentHTML('beforeend',`<div class="veil" data-act="chiudi"></div><div class="sheet" role="dialog" aria-modal="true" aria-labelledby="sh-t"><h2 id="sh-t">PDF pronto</h2><p class="lead">${esc(S.nome)}, ${casa?'libretto A4':'pagine in ordine'}.pdf è nella cartella «Fanzine».</p><ol>${casa?`<li>Stampa fronte-retro su ${n/4} fogli A4, voltando sul lato corto.</li><li>Piega i fogli a metà, uno dentro l'altro.</li><li>Spilla al centro, sulla piega.</li>`:`<li>Porta il PDF in copisteria: ${n} pagine A5 con 3 mm di abbondanza.</li><li>Chiedi la stampa fronte-retro, la piega e i punti metallici.</li>`}</ol><div class="acts"><button class="btn" data-act="chiudi">Torna a Esporta</button><button class="btn" data-act="go" data-v="0">Torna ai numeri</button></div></div>`);$('.sheet .btn',app).focus()},
 chiudi:()=>{$('.veil',app)?.remove();$('.sheet',app)?.remove()}};
app.addEventListener('click',e=>{const b=e.target.closest('[data-act]');if(!b||justDragged)return;
 if(S.step===3&&b.classList.contains('tt'))return;
 if(b.getAttribute('aria-disabled')==='true')return;e.preventDefault();ACT[b.dataset.act]?.(b,e)});
app.addEventListener('click',e=>{const tt=e.target.closest('.tt');if(!tt||justDragged||S.step!==3)return;const f=FOTO[tt.dataset.f],c=S.spreads[S.sp].filter(i=>i.k==='ph').length,w=f.w>f.h?190:140;place(f,(c%2?P:0)+(P-w)/2,(H-w*f.h/f.w)/2,w)});
app.addEventListener('dblclick',e=>{const el=e.target.closest('.it');if(!el||S.step!==3)return;const it=get(el.dataset.id);
 if(it.k==='ph'){S.pan=S.pan===it.id?null:it.id;S.sel=[it.id];drawDesk();toast(S.pan?'Trascina per spostare la foto dentro la cornice. Clic fuori per finire.':'Fatto.');return}
 if(it.k!=='tx')return;S.edit=it.id;S.sel=[it.id];drawOv();el.contentEditable='true';el.focus();getSelection().selectAllChildren(el);
 el.addEventListener('blur',()=>{const before=snapNow();it.t=el.innerText.trim()||'Testo';el.contentEditable='false';S.edit=null;pushUndo(before);drawDesk()},{once:true})});
app.addEventListener('change',e=>{const t=e.target;
 if(t.name==='pp'){S.pagine=+t.value;S.spreads=null;go(1)}if(t.name==='chi'){S.chi=t.value;S.spreads=null;go(1)}
 if(t.name==='al'){S.album=t.checked?[...S.album,t.value]:S.album.filter(x=>x!==t.value);S.filtro='tutti';go(1)}
 if(t.name==='dove'){S.dove=t.value;go(4)}});
app.addEventListener('input',e=>{const t=e.target;
 if(t.id==='nome'){S.nome=t.value;const ok=S.nome.trim()&&S.album.length;$('[data-act=crea]',app).toggleAttribute('aria-disabled',!ok)}
 if(t.id==='tx'||t.id==='riga'){const it=get(S.sel[0]);it.t=t.value;$('#layer').innerHTML=S.spreads[S.sp].map(i=>itemHtml(i)).join('');$$('#layer .tx').forEach(el=>get(el.dataset.id).h=el.offsetHeight);drawOv();drawStrip()}});
app.addEventListener('focusout',e=>{if(e.target.id==='tx'||e.target.id==='riga')pushUndo(snapNow())});
addEventListener('keydown',e=>{
 if(S.step!==3||e.target.closest('input,textarea,[contenteditable=true]'))return;
 const mod=e.metaKey||e.ctrlKey;
 if(mod&&e.key.toLowerCase()==='z'){e.preventDefault();undo();return}
 if(mod&&e.key.toLowerCase()==='a'){e.preventDefault();S.sel=S.spreads[S.sp].map(i=>i.id);drawOv();drawInsp();return}
 if(e.key==='Escape'){S.sel=[];S.pan=null;drawDesk();return}
 if(!S.sel.length)return;
 if(e.key==='Backspace'||e.key==='Delete'){e.preventDefault();ACT.togli();return}
 const d={ArrowLeft:[-1,0],ArrowRight:[1,0],ArrowUp:[0,-1],ArrowDown:[0,1]}[e.key];if(!d)return;e.preventDefault();
 const st=(e.shiftKey?10:1)*MM;pushUndo(snapNow());S.sel.map(get).forEach(i=>{i.x+=d[0]*st;i.y+=d[1]*st});S.visto.mosso=true;drawDesk()});

// ---------- trial frame ----------
$('.pv ol').innerHTML=STEPS.map((s,i)=>`<li><button data-go="${i}"><b>${i+1}</b>${s}</button></li>`).join('');
$('.pv ol').addEventListener('click',e=>{const b=e.target.closest('[data-go]');if(b)go(+b.dataset.go)});
$('#ricomincia').addEventListener('click',()=>{S=fresh();go(0)});
function fitWin(){const top=$('.pv').offsetHeight,k=Math.max(.5,Math.min(1,(innerWidth-32)/1280,(innerHeight-top-24)/800));wrap.style.setProperty('--k',k);wrap.style.width=1280*k+'px';wrap.style.height=800*k+'px';$('.pv').style.width=Math.max(1280*k,320)+'px'}
addEventListener('resize',fitWin);fitWin();go(0);
}
