package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1520 — Meeting Minutes Keeper</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 500px at 12% -10%,#e7c87333,transparent),radial-gradient(800px 500px at 110% 110%,#e7c87322,transparent),#0b0d12;color:#f4f1ea}
.wrap{max-width:1180px;margin:auto;padding:22px}header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#e8e2d4;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#e7c873,#ffffff);color:#171207}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#cfc8b8;max-width:760px;line-height:1.55}
.grid{display:grid;grid-template-columns:minmax(280px,440px) 1fr;gap:18px;margin-top:22px}@media(max-width:840px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);margin-top:18px}.grid .card{margin-top:0}
.big{font-size:72px;font-weight:800;line-height:1;color:#e7c873}.big small{font-size:22px;color:#cfc8b8}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px}.kpi b{font-size:30px;display:block;overflow-wrap:anywhere}.kpi span{color:#cfc8b8;font-size:13px;text-transform:uppercase;letter-spacing:.06em}
.row{padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #e7c873}
.row .top{display:flex;flex-wrap:wrap;gap:8px;justify-content:space-between}.row p{margin:6px 0;color:#cfc8b8}
.tag{border:1px solid #e7c873;color:#e7c873;border-radius:999px;padding:2px 10px;font-size:13px;font-weight:700;white-space:nowrap}
.bar{height:10px;border-radius:99px;background:rgba(255,255,255,.14);overflow:hidden;margin-top:8px}.bar i{display:block;height:100%;background:linear-gradient(90deg,#e7c873,#fff)}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#0d0f14;color:#f4f1ea;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#e7c873,#ffffff);color:#171207;cursor:pointer;margin-top:12px}
.note{color:#bdb4a0;font-size:14px;line-height:1.55;margin-top:16px}ul{line-height:1.6;padding-left:20px}
.notebook{display:grid;grid-template-columns:1fr 14px 1fr;gap:0;background:linear-gradient(180deg,#2a2113,#191207);border:1px solid #e7c87355;border-radius:18px;padding:18px 14px;box-shadow:inset 0 0 40px #0009}.spine{background:linear-gradient(90deg,transparent,#e7c87366,transparent)}.page{display:grid;gap:14px;padding:4px 10px;background:repeating-linear-gradient(180deg,transparent 0 26px,#e7c87322 26px 27px)}.page i{display:block;height:10px;border-radius:99px;background:#e7c87333}.page i.hot{background:linear-gradient(90deg,#e7c873,#fff2c9);box-shadow:0 0 14px #e7c87388}.page i:nth-child(2){width:78%}.page i:nth-child(4){width:62%}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1520</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card"><h2 data-i18n="hero"></h2><div class="notebook"><div class="page left"><i></i><i></i><i></i><i class="hot"></i><i></i></div><div class="spine"></div><div class="page right"><i></i><i class="hot"></i><i></i><i></i><i></i></div></div>
<p class="note" data-i18n="score"></p><div class="big"><span id="score">–</span><small>/100</small></div>
<div class="bar"><i id="scorebar" style="width:0%"></i></div></section>
<section class="card"><h2 data-i18n="metrics"></h2><div class="kpis" id="kpis"></div>
<h2 data-i18n="warnings"></h2><ul id="warnings"></ul>
<h2 data-i18n="steps"></h2><ul id="steps"></ul></section>
</div>
<section class="card"><h2 data-i18n="items"></h2><div id="items"></div></section>
<section class="card"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input" aria-label="JSON"></textarea><br><button class="btn" id="run" data-i18n="run"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p><p class="note" data-i18n="footer"></p>
</div>
<script id="i18n-data" type="application/json">{"en": {"title": "Meeting Minutes Keeper", "subtitle": "An open notebook for meeting minutes: every decision gets an owner, a due date and a status — and overdue or unassigned items surface at a glance. Private and offline.", "hero": "Decisions notebook", "score": "Score", "metrics": "Indicators", "items": "Items", "warnings": "Warnings", "steps": "Next steps", "try": "Try your own data", "tryhint": "Paste JSON like the example (decisions with owner, due and status) and analyze locally.", "run": "Analyze locally", "limits": "Honest limits: an organizer for minutes you write, not legal advice and not an official record. Formal validity of minutes depends on your bylaws, internal rules and applicable law — confirm requirements with a qualified professional when it matters.", "ok": "Analysis updated.", "err": "Invalid JSON or data.", "none": "None.", "footer": "Local and private · 127.0.0.1 only · no external network", "total": "Decisions", "done": "Done", "open": "Open", "overdue": "Overdue", "owners": "Owners", "completion": "Completion %", "done_s": "done", "open_s": "open", "overdue_s": "overdue", "unassigned": "unassigned", "no_owner": "A decision has no owner — assign one before closing the minutes.", "no_due": "A decision has no due date — set one so it can be tracked.", "overdue_open": "An open decision is past its due date — review it first.", "no_attendees": "No attendees recorded — minutes should say who was present.", "empty_decisions": "No decisions recorded.", "assign_owners": "Assign an owner to every open decision", "set_due_dates": "Set a due date for every open decision", "review_overdue": "Review overdue items at the next meeting", "share_minutes": "Share the minutes with all attendees"}, "pt": {"title": "Guardião de Atas", "subtitle": "Um caderno aberto para atas de reunião: cada decisão ganha responsável, prazo e status — e itens vencidos ou sem dono aparecem de imediato. Privado e offline.", "hero": "Caderno de decisões", "score": "Pontuação", "metrics": "Indicadores", "items": "Itens", "warnings": "Alertas", "steps": "Próximos passos", "try": "Teste com seus dados", "tryhint": "Cole JSON como o exemplo (decisões com responsável, prazo e status) e analise localmente.", "run": "Analisar localmente", "limits": "Limites honestos: organizador das atas que você escreve, não é aconselhamento jurídico nem registro oficial. A validade formal de uma ata depende da convenção, do regimento e da lei aplicável — confirme os requisitos com um profissional qualificado quando importar.", "ok": "Análise atualizada.", "err": "JSON ou dados inválidos.", "none": "Nenhum.", "footer": "Local e privado · só 127.0.0.1 · sem rede externa", "total": "Decisões", "done": "Concluídas", "open": "Abertas", "overdue": "Vencidas", "owners": "Responsáveis", "completion": "Conclusão %", "done_s": "concluída", "open_s": "aberta", "overdue_s": "vencida", "unassigned": "sem dono", "no_owner": "Uma decisão está sem responsável — atribua antes de fechar a ata.", "no_due": "Uma decisão está sem prazo — defina para poder acompanhar.", "overdue_open": "Uma decisão aberta passou do prazo — revise primeiro.", "no_attendees": "Nenhum participante registrado — a ata deve dizer quem estava presente.", "empty_decisions": "Nenhuma decisão registrada.", "assign_owners": "Atribua um responsável a cada decisão aberta", "set_due_dates": "Defina prazo para cada decisão aberta", "review_overdue": "Revise os itens vencidos na próxima reunião", "share_minutes": "Compartilhe a ata com todos os participantes"}, "es": {"title": "Guardián de Actas", "subtitle": "Un cuaderno abierto para actas de reunión: cada decisión tiene responsable, plazo y estado — y los elementos vencidos o sin dueño se ven al instante. Privado y sin conexión.", "hero": "Cuaderno de decisiones", "score": "Puntuación", "metrics": "Indicadores", "items": "Elementos", "warnings": "Avisos", "steps": "Próximos pasos", "try": "Prueba con tus datos", "tryhint": "Pega JSON como el ejemplo (decisiones con responsable, plazo y estado) y analiza localmente.", "run": "Analizar localmente", "limits": "Límites honestos: organizador de las actas que escribes, no es asesoramiento jurídico ni registro oficial. La validez formal de un acta depende de los estatutos, el reglamento y la ley aplicable — confirma los requisitos con un profesional cualificado cuando importe.", "ok": "Análisis actualizado.", "err": "JSON o datos no válidos.", "none": "Ninguno.", "footer": "Local y privado · solo 127.0.0.1 · sin red externa", "total": "Decisiones", "done": "Hechas", "open": "Abiertas", "overdue": "Vencidas", "owners": "Responsables", "completion": "Finalización %", "done_s": "hecha", "open_s": "abierta", "overdue_s": "vencida", "unassigned": "sin dueño", "no_owner": "Una decisión no tiene responsable — asígnalo antes de cerrar el acta.", "no_due": "Una decisión no tiene plazo — fíjalo para poder seguirla.", "overdue_open": "Una decisión abierta superó su plazo — revísala primero.", "no_attendees": "Sin asistentes registrados — el acta debe decir quién estuvo presente.", "empty_decisions": "Sin decisiones registradas.", "assign_owners": "Asigna un responsable a cada decisión abierta", "set_due_dates": "Fija un plazo para cada decisión abierta", "review_overdue": "Revisa los elementos vencidos en la próxima reunión", "share_minutes": "Comparte el acta con todos los asistentes"}}</script>
<script>
const I18N=JSON.parse(document.getElementById("i18n-data").textContent);
let lang=localStorage.getItem("ara1520-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function esc(s){return String(s).replace(/[&<>"]/g,c=>({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;"}[c]));}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function render(){const t=I18N[lang],d=data;
 document.getElementById("score").textContent=d.score;
 document.getElementById("scorebar").style.width=Math.max(0,Math.min(100,d.score))+"%";
 document.getElementById("kpis").innerHTML=d.metrics.map(m=>'<div class="kpi"><span>'+esc(t[m.label]||m.label)+'</span><b>'+esc(m.value)+'</b></div>').join("");
 document.getElementById("warnings").innerHTML=d.warnings.length?d.warnings.map(w=>"<li>"+esc(t[w]||w)+"</li>").join(""):"<li>"+esc(t.none)+"</li>";
 document.getElementById("steps").innerHTML=d.steps.length?d.steps.map(w=>"<li>"+esc(t[w]||w)+"</li>").join(""):"<li>"+esc(t.none)+"</li>";
 document.getElementById("items").innerHTML=d.items.map(it=>'<div class="row"><div class="top"><strong>'+esc(t[it.title]||it.title)+'</strong><span class="tag">'+esc(t[it.status]||it.status)+'</span></div><p>'+esc(it.detail)+'</p><div class="bar"><i style="width:'+Math.max(0,Math.min(100,it.value))+'%"></i></div></div>').join("");}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1520-lang",lang);apply();});
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/minutes",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({"meeting": "Condominium board — December", "reference_date": "2026-12-18", "attendees": ["Ana", "Bruno", "Carla", "Diego"], "decisions": [{"text": "Approve elevator maintenance contract", "owner": "Ana", "due": "2026-12-20", "status": "done"}, {"text": "Publish updated pool rules", "owner": "Bruno", "due": "2026-12-10", "status": "done"}, {"text": "Get three quotes for facade painting", "owner": "Carla", "due": "2026-12-12", "status": "open"}, {"text": "Schedule annual assembly", "owner": "Diego", "due": "2027-01-15", "status": "open"}, {"text": "Review garage camera coverage", "owner": "", "due": "", "status": "open"}]},null,2);
apply();
</script></body></html>
`
