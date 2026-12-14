/* pannello.js: regolare griglia e misure per classe sopra un mockup HTML o una pagina web, con lo stesso
   tokens.json della prova guidata. Uso: <script src="pannello.js"></script> in fondo alla pagina.
   La pagina usa le variabili --griglia-*, --spazio-*, --pulsante-*, --campo-*, --riga-*, --scheda-*,
   --pannello-*, --miniatura-* e --accento (elenco nel README). Generato da sorgenti/build.py: non si modifica a mano. */
(()=>{
/* ── classi e griglia: un solo elenco per la prova guidata e per pannello.js (build.py lo copia in tutti e due) ──
   Ogni misura: [chiave, classe, misura, min, max, passo, partenza]. Nel CSS diventa --<classe>-<misura>,
   nei token classi.<classe>.<misura> (griglia.<misura> per la griglia), in Swift Tema.<Classe>.<misura>. */
const MISURE=[
 ["u","griglia","unita",2,8,1,4],["gb","griglia","barra",0,320,10,200],["gm","griglia","margine",8,64,2,20],
 ["pa","pulsante","altezza",20,48,1,24],["pc","pulsante","corpo",11,18,1,13],["pr","pulsante","angolo",0,24,1,6],
 ["ca","campo","altezza",22,48,1,28],["cr","campo","angolo",0,24,1,6],
 ["ra","riga","altezza",24,56,1,30],["rr","riga","angolo",0,24,1,6],
 ["ss","scheda","spazio",4,32,1,12],["sr","scheda","angolo",0,28,1,8],
 ["nr","pannello","angolo",0,32,1,12],
 ["t","miniatura","larghezza",90,240,10,150],["mr","miniatura","angolo",0,24,1,6]];
const NOMI_CLASSI={griglia:"Griglia",pulsante:"Pulsante",campo:"Campo",riga:"Riga di elenco",scheda:"Scheda",pannello:"Pannello e finestra",miniatura:"Miniatura"};
const NOMI_MISURE={unita:"Unità di spazio",barra:"Barra laterale",margine:"Margine",altezza:"Altezza",corpo:"Corpo",angolo:"Angolo",spazio:"Spazio interno",larghezza:"Larghezza"};
const PARTENZA_MISURE=Object.fromEntries(MISURE.map(m=>[m[0],m[6]]));
const LIMITI_MISURE=Object.fromEntries(MISURE.map(m=>[m[0],[m[3],m[4]]]));
const GRADINI=["minimo","piccolo","medio","grande"],gradini=u=>[u,u*2,u*3,u*5];
/* tiene solo i numeri validi, riportati nei limiti */
function limita(o){const v={};if(!o||typeof o!=="object")return v;
 Object.entries(LIMITI_MISURE).forEach(([k,[a,b]])=>{const n=parseFloat(o[k]);if(Number.isFinite(n))v[k]=Math.min(b,Math.max(a,Math.round(n)))});return v}
/* le variabili CSS che i mockup e la prova guidata usano: [nome, valore] */
function variabili(T){const g=gradini(T.u);
 return [...MISURE.map(([k,c,m])=>[`--${c}-${m}`,T[k]+"px"]),...GRADINI.map((n,i)=>[`--spazio-${n}`,g[i]+"px"])]}
/* token DTCG: spazio (i quattro gradini), griglia, classi */
function tokenMisure(T){const px=n=>({$type:"dimension",$value:n+"px"}),g=gradini(T.u),o={spazio:{},griglia:{},classi:{}};
 GRADINI.forEach((n,i)=>o.spazio[n]=px(g[i]));
 MISURE.forEach(([k,c,m])=>{if(c==="griglia")o.griglia[m]=px(T[k]);else(o.classi[c]??={})[m]=px(T[k])});return o}
const pxDi=x=>{const m=String(x?.$value??"").match(/^\s*(-?[\d.]+)\s*(px|rem|em)?\s*$/);return m?+m[1]*(m[2]&&m[2]!=="px"?16:1):NaN};
/* dai token alle misure; senza griglia.unita vale spazio.minimo (token di prima delle classi) */
function daTokenMisure(j){const v={};
 MISURE.forEach(([k,c,m])=>{const n=pxDi(c==="griglia"?j?.griglia?.[m]:j?.classi?.[c]?.[m]);if(Number.isFinite(n))v[k]=n});
 if(v.u===undefined){const n=pxDi(j?.spazio?.minimo);if(Number.isFinite(n))v.u=n}
 return limita(v)}

const radice=document.documentElement,chiave="pannello-misure:"+location.pathname,esa=/^#[0-9a-f]{6}$/i;
let importato=null;
/* si parte dai valori che la pagina ha già: aprire il pannello non cambia il mockup */
/* le variabili si leggono su :root (px, rem o em); i gradini --spazio-* della pagina si tengono finché non si tocca l'unità;
   un valore fuori dai limiti dei cursori si segnala, non si cambia in silenzio */
let spazioPagina={},fuori=[];
function dallaPagina(){const cs=getComputedStyle(radice),v={},num=n=>pxDi({$value:cs.getPropertyValue(n)});fuori=[];spazioPagina={};
 MISURE.forEach(([k,c,m])=>{const n=num(`--${c}-${m}`);if(!Number.isFinite(n))return;v[k]=n;
  const[a,b]=LIMITI_MISURE[k];if(n<a||n>b)fuori.push(`--${c}-${m} ${n}px`)});
 GRADINI.forEach(g=>{const n=num("--spazio-"+g);if(Number.isFinite(n))spazioPagina[g]={$type:"dimension",$value:n+"px"}});
 if(v.u===undefined&&spazioPagina.minimo)v.u=num("--spazio-minimo");
 const a=cs.getPropertyValue("--accento").trim();return {...PARTENZA_MISURE,...limita(v),acc:esa.test(a)?a.toLowerCase():null}}
/* scelti: solo i valori toccati, che sono gli unici che il pannello scrive nella pagina */
let T=dallaPagina(),scelti={};
try{const s=JSON.parse(localStorage.getItem(chiave)||"{}");scelti=limita(s);if(esa.test(s.acc))scelti.acc=s.acc}catch(_){}
Object.assign(T,scelti);

const host=document.createElement("pannello-misure");
/* in linea e !important: le regole della pagina (div{position:relative}, *{…}) non devono spostarlo */
host.style.cssText="all:initial!important;position:fixed!important;right:16px!important;bottom:16px!important;z-index:2147483647!important;display:block!important";
const sh=host.attachShadow({mode:"open"});
let h="",cl="";
MISURE.forEach(([k,c,m,a,b,p])=>{if(c!==cl){h+=`<h3>${NOMI_CLASSI[c]}</h3>`;cl=c}const n=NOMI_MISURE[m];
 h+=`<label class="cur"><span>${n}</span><input type="range" data-k="${k}" min="${a}" max="${b}" step="${p}" aria-label="${NOMI_CLASSI[c]}, ${n.toLowerCase()}"><input type="number" data-k="${k}" min="${a}" max="${b}" step="${p}" aria-label="${NOMI_CLASSI[c]}, ${n.toLowerCase()} in px"></label>`});
sh.innerHTML=`<style>
*{box-sizing:border-box}:host{all:initial;position:fixed;right:16px;bottom:16px;z-index:2147483647;font:400 13px/1.35 -apple-system,BlinkMacSystemFont,"Helvetica Neue",sans-serif;color:#1d1d1f}
button{font:inherit;color:inherit;cursor:pointer;border:1px solid rgb(0 0 0/.15);background:#fff;border-radius:8px;height:30px;padding:0 10px}
#apri{box-shadow:0 4px 14px rgb(0 0 0/.18);font-weight:500}
#p{display:none;width:300px;max-height:min(78vh,720px);overflow:auto;background:#fcfbf9;border:1px solid rgb(0 0 0/.12);border-radius:14px;box-shadow:0 18px 50px -12px rgb(0 0 0/.35);padding:12px 14px}
:host([aperto]) #p{display:block}:host([aperto]) #apri{display:none}
header{display:flex;align-items:center;justify-content:space-between;margin-bottom:4px}h2{font-size:15px;font-weight:600;margin:0}
h3{font-size:12px;font-weight:600;color:#6e6e73;margin:12px 0 4px}
.cur{display:grid;grid-template-columns:96px 1fr 52px;gap:8px;align-items:center;min-height:30px}
.cur input[type=number]{width:52px;height:26px;border:1px solid rgb(0 0 0/.15);border-radius:6px;padding:0 4px;font:inherit;font-variant-numeric:tabular-nums}
.az{display:flex;flex-wrap:wrap;gap:6px;margin-top:12px}#stato{min-height:18px;color:#6e6e73;margin:8px 0 0}
:focus-visible{outline:2px solid #0a7aff;outline-offset:2px}
</style>
<button id="apri" aria-expanded="false">Misure</button>
<section id="p" aria-label="Pannello delle misure">
 <header><h2>Misure</h2><button id="chiudi" aria-label="Chiudi il pannello">Chiudi</button></header>
 ${h}<h3>Colore</h3><label class="cur"><span>Accento</span><input type="color" id="acc" aria-label="Colore d'accento"></label>
 <div class="az"><button id="copia">Copia token</button><button id="scarica">Scarica tokens.json</button><button id="apriT">Apri token</button><button id="pagina">Valori della pagina</button></div>
 <input type="file" id="f" accept=".json,application/json" hidden><p id="stato" role="status"></p>
</section>`;
const $=q=>sh.querySelector(q),$$=q=>sh.querySelectorAll(q),stato=t=>$("#stato").textContent=t;

function mostra(){$$("input[data-k]").forEach(i=>i.value=T[i.dataset.k]);$("#acc").value=T.acc||"#0a7aff"}
function applica(){const tocca=new Set(MISURE.filter(m=>m[0] in scelti).map(m=>`--${m[1]}-${m[2]}`));
 if("u" in scelti)GRADINI.forEach(n=>tocca.add("--spazio-"+n));
 variabili(T).forEach(([n,v])=>{if(tocca.has(n))radice.style.setProperty(n,v)});if(scelti.acc)radice.style.setProperty("--accento",scelti.acc);
 mostra();try{localStorage.setItem(chiave,JSON.stringify(scelti))}catch(_){}}
const cambia=v=>{Object.assign(scelti,v);Object.assign(T,v);applica()};
/* i token: quelli aperti (con ciò che il pannello non regola, come curve e icone) più i valori di qui sopra */
function token(){const t=tokenMisure(T),o=structuredClone(importato||{});
 o.$description??=`${document.title||"Pagina"}: valori regolati con pannello.js`;
 o.spazio={...o.spazio,...t.spazio,...("u" in scelti?{}:spazioPagina)};o.griglia={...o.griglia,...t.griglia};o.classi??={};
 Object.entries(t.classi).forEach(([c,v])=>o.classi[c]={...o.classi[c],...v});
 if(T.acc)o.colore={...o.colore,accento:{$type:"color",$value:T.acc}};return JSON.stringify(o,null,2)}

sh.addEventListener("input",e=>{const k=e.target.dataset.k;
 if(k){const n=+e.target.value,[a,b]=LIMITI_MISURE[k];if(e.target.value===""||n<a||n>b)return;cambia({[k]:n})}
 else if(e.target.id==="acc")cambia({acc:e.target.value})});
sh.addEventListener("change",e=>{const k=e.target.dataset.k;if(k)cambia(limita({[k]:e.target.value}))});
const apri=v=>{v?host.setAttribute("aperto",""):host.removeAttribute("aperto");$("#apri").setAttribute("aria-expanded",v);(v?$("#chiudi"):$("#apri")).focus()};
$("#apri").onclick=()=>{apri(true);if(fuori.length&&!Object.keys(scelti).length)stato(`Fuori dai limiti dei cursori: ${fuori.join(", ")}. Se li tocchi, rientrano nei limiti.`)};$("#chiudi").onclick=()=>apri(false);
$("#copia").onclick=async()=>{try{await navigator.clipboard.writeText(token());stato("Token copiati.")}catch(_){stato("Copia non permessa qui: usa «Scarica».")}};
$("#scarica").onclick=()=>{const a=document.createElement("a");a.href=URL.createObjectURL(new Blob([token()],{type:"application/json"}));a.download="tokens.json";a.click();setTimeout(()=>URL.revokeObjectURL(a.href),1000);stato("Scaricato tokens.json.")};
$("#apriT").onclick=()=>$("#f").click();
$("#f").onchange=e=>{const f=e.target.files[0];e.target.value="";if(!f)return;f.text().then(t=>{let j;try{j=JSON.parse(t)}catch(_){return stato("Il file non è un JSON valido.")}
 const v=daTokenMisure(j),a=j?.colore?.accento?.$value;if(esa.test(a))v.acc=a.toLowerCase();
 if(!Object.keys(v).length)return stato("Nel file non ci sono token che conosco.");
 importato=j;cambia(v);stato(`Aperti ${Object.keys(v).length} valori dai token.`)})};
$("#pagina").onclick=()=>{[...variabili(T).map(v=>v[0]),"--accento"].forEach(n=>radice.style.removeProperty(n));
 try{localStorage.removeItem(chiave)}catch(_){}scelti={};T=dallaPagina();mostra();stato("Tornati i valori scritti nella pagina.")};

/* finché non si tocca niente la pagina resta com'è: si riapplicano solo valori già regolati */
const monta=()=>{document.body.append(host);applica()};
document.body?monta():addEventListener("DOMContentLoaded",monta);
})();
