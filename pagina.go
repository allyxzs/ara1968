package main

// Trilingual page (EN default, PT/ES selector, localStorage).
const paginaHTML = `<!DOCTYPE html>
<html lang="en"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>Middle Eastern Mezze Planner · ara1968</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;background:radial-gradient(900px 500px at 85% -10%,#22d3ee33,transparent),#0b0f17;color:#e8edf5;min-height:100vh}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between;padding:22px clamp(16px,4vw,44px) 6px}
h1{font-size:clamp(26px,4.4vw,42px);margin:0;letter-spacing:-.02em}h1 .num{color:#22d3ee}
.sub{color:#9fb0c7;margin:6px 0 0;font-size:clamp(14px,2vw,17px)}
.langs{display:flex;gap:6px;background:#141d2d;border:1px solid #26344c;border-radius:999px;padding:5px}
.langs button{border:0;background:transparent;color:#9fb0c7;padding:7px 15px;border-radius:999px;cursor:pointer;font-weight:700}
.langs button.on{background:#22d3ee;color:#0b0f17}
main{padding:18px clamp(16px,4vw,44px) 34px;max-width:1180px;margin:0 auto}
.card{background:linear-gradient(160deg,#16202f,#101826);border:1px solid #26344c;border-radius:22px;padding:22px;box-shadow:0 18px 44px #0008;backdrop-filter:blur(6px)}
.hero{text-align:center}.hero svg{max-width:100%;height:auto}.hero p{color:#22d3ee;font-weight:700;margin:8px 0 0}
.form{display:grid;grid-template-columns:1fr 1fr;gap:14px;margin-top:4px}
label{display:flex;flex-direction:column;gap:7px;font-size:13px;font-weight:700;color:#9fb0c7;text-transform:uppercase;letter-spacing:.06em}
input,select{background:#0d1420;border:1px solid #2b3c58;color:#e8edf5;border-radius:13px;padding:12px 13px;font-size:16px;width:100%}
.actions{display:flex;flex-wrap:wrap;gap:11px;margin-top:18px}
button.go{background:#22d3ee;color:#0b0f17;border:0;border-radius:999px;padding:13px 26px;font-size:16px;font-weight:800;cursor:pointer}
button.ghost{background:transparent;color:#22d3ee;border:1.5px solid #22d3ee;border-radius:999px;padding:12px 22px;font-size:15px;font-weight:700;cursor:pointer}
.note{margin-top:16px;background:#22d3ee14;border:1px solid #22d3ee55;border-radius:14px;padding:12px 15px;color:#d7e1ef;font-size:14px}
h2{margin:0 0 14px;font-size:20px}.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(158px,1fr));gap:12px}
.stat{background:#0d1420;border:1px solid #26344c;border-radius:16px;padding:14px}.stat b{display:block;font-size:26px;color:#22d3ee;word-break:break-word}
.stat span{font-size:12px;color:#9fb0c7;text-transform:uppercase;letter-spacing:.06em;font-weight:700}
.warn{grid-column:1/-1;background:#2a1a12;border:1px solid #b4530955;border-radius:14px;padding:12px 15px;color:#fcd9b8}
footer{padding:0 clamp(16px,4vw,44px) 26px;color:#7286a0;font-size:13px;text-align:center}
.wrap{display:grid;grid-template-columns:minmax(300px,7fr) minmax(260px,5fr);gap:22px}@media(max-width:760px){.wrap{grid-template-columns:1fr}}.form{grid-template-columns:1fr}.hero svg{width:100%;height:auto}
</style></head><body>
<header><div><h1><span class="num">ara1968</span> <span id="t-title"></span></h1><p class="sub" id="t-subtitle"></p></div>
<nav class="langs" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<main><div class="wrap">
<section class="card hero"><svg viewBox="0 0 320 200" width="320" height="200" role="img" aria-label="hero"><circle cx="160" cy="100" r="92" fill="#101826" stroke="#22d3ee" stroke-width="3"/><circle cx="160" cy="100" r="78" fill="none" stroke="#26344c" stroke-width="2"/><circle cx="160" cy="100" r="30" fill="#1b2637" stroke="#f5d9a8" stroke-width="3"/><circle cx="160" cy="100" r="23" fill="#f5d9a8" opacity="0.8"/><circle cx="156" cy="96" r="3" fill="#f8fafc" opacity="0.8"/><circle cx="160" cy="38" r="21" fill="#1b2637" stroke="#a78bfa" stroke-width="3"/><circle cx="160" cy="38" r="14" fill="#a78bfa" opacity="0.8"/><circle cx="156" cy="34" r="3" fill="#f8fafc" opacity="0.8"/><circle cx="222" cy="69" r="21" fill="#1b2637" stroke="#4ade80" stroke-width="3"/><circle cx="222" cy="69" r="14" fill="#4ade80" opacity="0.8"/><circle cx="218" cy="65" r="3" fill="#f8fafc" opacity="0.8"/><circle cx="222" cy="131" r="21" fill="#1b2637" stroke="#f87171" stroke-width="3"/><circle cx="222" cy="131" r="14" fill="#f87171" opacity="0.8"/><circle cx="218" cy="127" r="3" fill="#f8fafc" opacity="0.8"/><circle cx="160" cy="162" r="21" fill="#1b2637" stroke="#f8fafc" stroke-width="3"/><circle cx="160" cy="162" r="14" fill="#f8fafc" opacity="0.8"/><circle cx="156" cy="158" r="3" fill="#f8fafc" opacity="0.8"/><circle cx="98" cy="131" r="21" fill="#1b2637" stroke="#334155" stroke-width="3"/><circle cx="98" cy="131" r="14" fill="#334155" opacity="0.8"/><circle cx="94" cy="127" r="3" fill="#f8fafc" opacity="0.8"/><circle cx="98" cy="69" r="21" fill="#1b2637" stroke="#fb923c" stroke-width="3"/><circle cx="98" cy="69" r="14" fill="#fb923c" opacity="0.8"/><circle cx="94" cy="65" r="3" fill="#f8fafc" opacity="0.8"/><path d="M160 78 l14 12 l-14 12 l-14 -12 z" fill="#22d3ee" opacity="0.9"/></svg><p id="t-hero"></p><div class="note" id="t-note"></div></section>
<section class="card"><form class="form" id="form"></form>
<div class="actions"><button class="go" id="run"></button><button class="ghost" id="demo"></button></div></section>
</div>
<section class="card" style="margin-top:22px"><h2 id="t-result"></h2><div class="grid" id="out"></div></section>
</main><footer id="t-footer"></footer>
<script>
var I18N={"en": {"title": "Middle Eastern Mezze Planner", "subtitle": "Mezze spreads, breads and salads, planned for the whole table", "hero": "The round table, bowls in a circle", "run": "Plan the mezze", "demo": "Load demo", "result": "Table plan", "note": "Serve dips at room temperature with warm pita and good olive oil.", "footer": "Local and private · 127.0.0.1 only · zero dependencies", "f_guests": "Guests", "f_style": "Style", "f_appetite": "Appetite", "opt_classic": "Classic", "opt_levantine": "Levantine", "opt_greek": "Greek", "opt_turkish": "Turkish", "opt_light": "Light", "opt_standard": "Standard", "opt_feast": "Feast", "r_style": "Style", "r_guests": "Guests", "r_dip_one": "First dip", "r_dip_one_g": "First dip (g)", "r_dip_two": "Second dip", "r_dip_two_g": "Second dip (g)", "r_salad": "Salad", "r_salad_g": "Salad (g)", "r_olives_g": "Olives (g)", "r_cheese": "Cheese", "r_cheese_g": "Cheese (g)", "r_pita_count": "Pita breads", "r_total_g": "Total (g)", "r_warnings": "Warnings", "v_classic": "Classic", "v_levantine": "Levantine", "v_greek": "Greek", "v_turkish": "Turkish", "w_warm_pita": "Warm the pita and keep it wrapped in cloth.", "w_room_temp_dips": "Take dips out of the fridge 30 minutes before serving.", "w_leftovers": "Feast quantities: plan containers, mezze keeps well for lunch.", "w_big_table": "Big table: split each dip into two bowls, one per end.", "v_hummus": "Hummus", "v_baba_ghanoush": "Baba ghanoush", "v_tabbouleh": "Tabbouleh", "v_feta": "Feta", "v_muhammara": "Muhammara", "v_fattoush": "Fattoush", "v_halloumi": "Halloumi", "v_tzatziki": "Tzatziki", "v_melitzanosalata": "Melitzanosalata", "v_greek_salad": "Greek salad", "v_haydari": "Haydari", "v_acili_ezme": "Acılı ezme", "v_coban_salad": "Çoban salad", "v_beyaz_peynir": "Beyaz peynir"}, "pt": {"title": "Middle Eastern Mezze Planner", "subtitle": "Pastas, pães e saladas de mezze, planejados para a mesa toda", "hero": "A mesa redonda, tigelas em círculo", "run": "Planejar o mezze", "demo": "Carregar demo", "result": "Plano da mesa", "note": "Sirva as pastas em temperatura ambiente, com pita quente e bom azeite.", "footer": "Local e privado · só 127.0.0.1 · zero dependências", "f_guests": "Convidados", "f_style": "Estilo", "f_appetite": "Apetite", "opt_classic": "Clássico", "opt_levantine": "Levantino", "opt_greek": "Grego", "opt_turkish": "Turco", "opt_light": "Leve", "opt_standard": "Padrão", "opt_feast": "Banquete", "r_style": "Estilo", "r_guests": "Convidados", "r_dip_one": "Primeira pasta", "r_dip_one_g": "Primeira pasta (g)", "r_dip_two": "Segunda pasta", "r_dip_two_g": "Segunda pasta (g)", "r_salad": "Salada", "r_salad_g": "Salada (g)", "r_olives_g": "Azeitonas (g)", "r_cheese": "Queijo", "r_cheese_g": "Queijo (g)", "r_pita_count": "Pães pita", "r_total_g": "Total (g)", "r_warnings": "Alertas", "v_classic": "Clássico", "v_levantine": "Levantino", "v_greek": "Grego", "v_turkish": "Turco", "w_warm_pita": "Aqueça o pita e mantenha enrolado em pano.", "w_room_temp_dips": "Tire as pastas da geladeira 30 minutos antes de servir.", "w_leftovers": "Quantidades de banquete: prepare potes, mezze vira ótimo almoço.", "w_big_table": "Mesa grande: divida cada pasta em duas tigelas, uma por ponta.", "v_hummus": "Hummus", "v_baba_ghanoush": "Baba ghanoush", "v_tabbouleh": "Tabbouleh", "v_feta": "Feta", "v_muhammara": "Muhammara", "v_fattoush": "Fattoush", "v_halloumi": "Halloumi", "v_tzatziki": "Tzatziki", "v_melitzanosalata": "Melitzanosalata", "v_greek_salad": "Salada grega", "v_haydari": "Haydari", "v_acili_ezme": "Acılı ezme", "v_coban_salad": "Salada çoban", "v_beyaz_peynir": "Beyaz peynir"}, "es": {"title": "Middle Eastern Mezze Planner", "subtitle": "Cremas, panes y ensaladas de mezze, planificados para toda la mesa", "hero": "La mesa redonda, cuencos en círculo", "run": "Planificar el mezze", "demo": "Cargar demo", "result": "Plan de la mesa", "note": "Sirve las cremas a temperatura ambiente, con pita caliente y buen aceite de oliva.", "footer": "Local y privado · solo 127.0.0.1 · cero dependencias", "f_guests": "Invitados", "f_style": "Estilo", "f_appetite": "Apetito", "opt_classic": "Clásico", "opt_levantine": "Levantino", "opt_greek": "Griego", "opt_turkish": "Turco", "opt_light": "Ligero", "opt_standard": "Estándar", "opt_feast": "Banquete", "r_style": "Estilo", "r_guests": "Invitados", "r_dip_one": "Primera crema", "r_dip_one_g": "Primera crema (g)", "r_dip_two": "Segunda crema", "r_dip_two_g": "Segunda crema (g)", "r_salad": "Ensalada", "r_salad_g": "Ensalada (g)", "r_olives_g": "Aceitunas (g)", "r_cheese": "Queso", "r_cheese_g": "Queso (g)", "r_pita_count": "Panes pita", "r_total_g": "Total (g)", "r_warnings": "Avisos", "v_classic": "Clásico", "v_levantine": "Levantino", "v_greek": "Griego", "v_turkish": "Turco", "w_warm_pita": "Calienta el pita y mantenlo envuelto en un paño.", "w_room_temp_dips": "Saca las cremas de la nevera 30 minutos antes de servir.", "w_leftovers": "Cantidades de banquete: prepara recipientes, el mezze es gran almuerzo.", "w_big_table": "Mesa grande: divide cada crema en dos cuencos, uno por extremo.", "v_hummus": "Hummus", "v_baba_ghanoush": "Baba ghanoush", "v_tabbouleh": "Tabbouleh", "v_feta": "Feta", "v_muhammara": "Muhammara", "v_fattoush": "Fattoush", "v_halloumi": "Halloumi", "v_tzatziki": "Tzatziki", "v_melitzanosalata": "Melitzanosalata", "v_greek_salad": "Ensalada griega", "v_haydari": "Haydari", "v_acili_ezme": "Acılı ezme", "v_coban_salad": "Ensalada çoban", "v_beyaz_peynir": "Beyaz peynir"}};
var FIELDS=[{"id": "guests", "type": "number", "options": null, "default": 6}, {"id": "style", "type": "select", "options": ["classic", "levantine", "greek", "turkish"], "default": "classic"}, {"id": "appetite", "type": "select", "options": ["light", "standard", "feast"], "default": "standard"}];
var lang=localStorage.getItem("ara1968-lang")||"en";
if(!I18N[lang])lang="en";
function t(k){return I18N[lang][k]||k;}
function buildForm(){
  var f=document.getElementById("form");f.innerHTML="";
  FIELDS.forEach(function(fd){
    var lab=document.createElement("label");lab.textContent=t("f_"+fd.id);
    var inp;
    if(fd.type==="select"){inp=document.createElement("select");
      fd.options.forEach(function(o){var op=document.createElement("option");op.value=o;op.textContent=t("opt_"+o);inp.appendChild(op);});
    }else{inp=document.createElement("input");inp.type="number";inp.step="any";}
    inp.id="in-"+fd.id;inp.value=fd.default;lab.appendChild(inp);f.appendChild(lab);
  });
}
function applyLang(){
  document.documentElement.lang=lang==="pt"?"pt-BR":lang;
  ["title","subtitle","hero","note","result","footer"].forEach(function(k){
    document.getElementById("t-"+k).textContent=t(k);});
  document.getElementById("run").textContent=t("run");
  document.getElementById("demo").textContent=t("demo");
  document.querySelectorAll(".langs button").forEach(function(b){
    b.classList.toggle("on",b.dataset.lang===lang);});
  var vals={};FIELDS.forEach(function(fd){var el=document.getElementById("in-"+fd.id);if(el)vals[fd.id]=el.value;});
  buildForm();
  FIELDS.forEach(function(fd){if(vals[fd.id]!==undefined)document.getElementById("in-"+fd.id).value=vals[fd.id];});
}
function fmt(v){
  if(Array.isArray(v))return v.map(function(x){var a=t("w_"+x);if(a!=="w_"+x)return a;
    var b=t("v_"+x);return b!=="v_"+x?b:x;}).join(" · ");
  if(v&&typeof v==="object")return Object.keys(v).map(function(k){return k.replace(/_/g," ")+": "+v[k];}).join(" · ");
  if(typeof v==="string"){var s=t("v_"+v);return s!=="v_"+v?s:v;}
  return String(v);
}
function render(data){
  var out=document.getElementById("out");out.innerHTML="";
  Object.keys(data).forEach(function(k){
    if(k==="warnings"&&(!data[k]||!data[k].length))return;
    var d=document.createElement("div");
    if(k==="warnings"){d.className="warn";d.textContent=t("r_warnings")+": "+fmt(data[k]);}
    else{d.className="stat";var b=document.createElement("b");b.textContent=fmt(data[k]);
      var s=document.createElement("span");s.textContent=t("r_"+k)!=="r_"+k?t("r_"+k):k.replace(/_/g," ");
      d.appendChild(b);d.appendChild(s);}
    out.appendChild(d);
  });
}
function payload(){
  var p={};FIELDS.forEach(function(fd){var v=document.getElementById("in-"+fd.id).value;
    p[fd.id]=fd.type==="select"?v:Number(v);});return p;
}
document.getElementById("run").addEventListener("click",function(){
  fetch("/api/mezze",{method:"POST",headers:{"Content-Type":"application/json"},body:JSON.stringify(payload())})
    .then(function(r){return r.json();}).then(render);
});
document.getElementById("demo").addEventListener("click",function(){
  fetch("/api/demo").then(function(r){return r.json();}).then(render);
});
document.querySelectorAll(".langs button").forEach(function(b){
  b.addEventListener("click",function(){lang=b.dataset.lang;
    localStorage.setItem("ara1968-lang",lang);applyLang();});
});
applyLang();
fetch("/api/demo").then(function(r){return r.json();}).then(render);
</script></body></html>
`
