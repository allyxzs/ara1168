package main

const paginaHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 1168 — Caregiver Support</title>
<style>
*{box-sizing:border-box}
body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;color:#ede9fe;background:radial-gradient(900px 500px at 85% -10%,#4c1d95 0,transparent 55%),radial-gradient(700px 420px at -10% 30%,#312e81 0,transparent 55%),#150f26;min-height:100vh;overflow-x:hidden}
.wrap{max-width:1080px;margin:0 auto;padding:22px 18px 60px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.brand{display:flex;gap:12px;align-items:center;min-width:0}
.logo{width:52px;height:52px;flex:0 0 auto}
h1{font-size:clamp(22px,4vw,34px);margin:0;line-height:1.1}
.sub{color:#c4b5fd;margin:4px 0 0;max-width:560px}
.lang{display:flex;gap:6px;background:rgba(255,255,255,.07);border:1px solid rgba(196,181,253,.35);padding:5px;border-radius:999px;backdrop-filter:blur(10px)}
.lang button{border:0;cursor:pointer;padding:8px 14px;border-radius:999px;background:transparent;color:#ddd6fe;font-weight:700}
.lang button.on{background:#c4b5fd;color:#2e1065;box-shadow:0 0 18px rgba(196,181,253,.55)}
nav{display:flex;flex-wrap:wrap;gap:8px;margin:20px 0}
nav span{padding:8px 16px;border-radius:999px;border:1px solid rgba(196,181,253,.4);background:rgba(255,255,255,.06);color:#ddd6fe;font-size:14px}
.cloud{position:relative;border-radius:120px 120px 42px 42px;padding:38px clamp(20px,5vw,56px) 34px;background:linear-gradient(145deg,rgba(196,181,253,.28),rgba(76,29,149,.35));border:1px solid rgba(221,214,254,.45);backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35),inset 0 1px 0 rgba(255,255,255,.35)}
.cloud:before,.cloud:after{content:"";position:absolute;border-radius:50%;background:inherit;border:1px solid rgba(221,214,254,.35);z-index:-1}
.cloud:before{width:220px;height:220px;left:6%;top:-70px}
.cloud:after{width:160px;height:160px;right:10%;top:-48px}
.hero{display:flex;flex-wrap:wrap;gap:26px;align-items:center;justify-content:space-between}
.big{font-size:clamp(72px,14vw,128px);font-weight:800;line-height:.95;color:#fff;text-shadow:0 0 34px rgba(196,181,253,.8)}
.big small{font-size:26px;color:#c4b5fd}
.pill{display:inline-block;padding:7px 16px;border-radius:999px;background:#7c3aed;color:#fff;font-weight:700;box-shadow:0 0 20px rgba(167,139,250,.65)}
.note{color:#ddd6fe;max-width:420px;line-height:1.55}
.grid{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(210px,100%),1fr));gap:16px;margin:22px 0}
.card{border-radius:34px 34px 34px 12px;padding:20px;background:rgba(255,255,255,.07);border:1px solid rgba(196,181,253,.3);backdrop-filter:blur(12px)}
.card:nth-child(even){border-radius:34px 34px 12px 34px;transform:translateY(8px)}
.card b{font-size:36px;display:block;color:#fff}
.card span{color:#c4b5fd;font-size:14px}
.cols{display:grid;grid-template-columns:repeat(auto-fit,minmax(min(320px,100%),1fr));gap:18px}
.panel{border-radius:36px;padding:24px;background:rgba(30,20,58,.72);border:1px solid rgba(196,181,253,.32);backdrop-filter:blur(14px)}
.panel h2{margin:0 0 16px;font-size:21px}
label{display:block;color:#ddd6fe;font-size:14px;margin:12px 0 5px}
input{width:100%;padding:12px 14px;border-radius:16px;border:1px solid rgba(196,181,253,.4);background:rgba(255,255,255,.08);color:#fff;font-size:16px}
button.go{margin-top:18px;width:100%;padding:14px;border:0;border-radius:999px;background:linear-gradient(90deg,#a78bfa,#f0abfc);color:#2e1065;font-weight:800;font-size:16px;cursor:pointer;box-shadow:0 0 24px rgba(240,171,252,.45)}
ul{margin:0;padding:0;list-style:none}
li{display:flex;flex-wrap:wrap;gap:6px;justify-content:space-between;padding:11px 14px;margin:8px 0;border-radius:20px;background:rgba(255,255,255,.06);border:1px solid rgba(196,181,253,.22)}
li b{color:#c4b5fd;white-space:nowrap}
.rec li{justify-content:flex-start;color:#ede9fe}
.disclaimer{margin-top:22px;padding:18px 22px;border-radius:28px;background:rgba(253,164,175,.12);border:1px solid rgba(253,164,175,.45);color:#ffe4e6;line-height:1.55}
footer{color:#a78bfa;text-align:center;margin-top:26px;font-size:14px}
@media(max-width:560px){.cloud{border-radius:64px 64px 32px 32px}.card:nth-child(even){transform:none}}
</style>
</head>
<body>
<div class="wrap">
<header>
  <div class="brand">
    <svg class="logo" viewBox="0 0 100 100" aria-hidden="true"><g fill="#c4b5fd"><circle cx="34" cy="58" r="20"/><circle cx="55" cy="42" r="26"/><circle cx="72" cy="60" r="17"/><rect x="18" y="52" width="68" height="26" rx="13"/></g><path d="M50 78c-10-8-16-13-16-20a8 8 0 0 1 16-3 8 8 0 0 1 16 3c0 7-6 12-16 20z" fill="#7c3aed"/></svg>
    <div><h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p></div>
  </div>
  <div class="lang" role="group" aria-label="Language">
    <button type="button" data-lang="en">EN</button><button type="button" data-lang="pt">PT</button><button type="button" data-lang="es">ES</button>
  </div>
</header>
<nav><span data-i18n="navOverview"></span><span data-i18n="navPlan"></span><span data-i18n="navBreaks"></span></nav>

<section class="cloud">
  <div class="hero">
    <div>
      <div data-i18n="loadLabel"></div>
      <div class="big"><span id="score">–</span><small>/100</small></div>
      <span class="pill" id="band">–</span>
    </div>
    <p class="note" data-i18n="cloudNote"></p>
  </div>
</section>

<section class="grid">
  <div class="card"><b id="projected">–</b><span data-i18n="projected"></span></div>
  <div class="card"><b id="delegable">–</b><span data-i18n="delegable"></span></div>
  <div class="card"><b id="relief">–</b><span data-i18n="relief"></span></div>
  <div class="card"><b id="network">–</b><span data-i18n="network"></span></div>
  <div class="card"><b id="coverage">–</b><span data-i18n="coverage"></span></div>
  <div class="card"><b id="deficit">–</b><span data-i18n="breakDeficit"></span></div>
</section>

<div class="cols">
  <section class="panel">
    <h2 data-i18n="formTitle"></h2>
    <label data-i18n="caregiver"></label><input id="f-caregiver" value="Marina">
    <label data-i18n="hours"></label><input id="f-hours" type="number" min="0" max="168" value="42">
    <label data-i18n="sleep"></label><input id="f-sleep" type="number" min="0" max="24" step="0.5" value="6.5">
    <label data-i18n="breaks"></label><input id="f-breaks" type="number" min="0" max="70" value="3">
    <label data-i18n="delegableInput"></label><input id="f-delegable" type="number" min="0" step="0.5" value="18">
    <label data-i18n="networkInput"></label><input id="f-network" type="number" min="0" step="0.5" value="13">
    <button class="go" id="build" type="button" data-i18n="build"></button>
    <p id="err" role="alert"></p>
  </section>
  <section class="panel">
    <h2 data-i18n="assignments"></h2><ul id="assign"></ul>
    <h2 style="margin-top:22px" data-i18n="breakPlan"></h2><ul id="breakplan"></ul>
    <h2 style="margin-top:22px" data-i18n="recommendations"></h2><ul class="rec" id="recs"></ul>
  </section>
</div>

<p class="disclaimer" data-i18n="disclaimer"></p>
<footer data-i18n="footer"></footer>
</div>
<script>
const I18N = {
en: {"title":"ARA 1168 — Caregiver Support","subtitle":"Map the load, share what can be shared, and protect your pauses — locally and privately.","navOverview":"Load overview","navPlan":"Weekly relief plan","navBreaks":"Breaks","loadLabel":"Caregiver load score","projected":"Projected score after relief","delegable":"Delegable hours / week","relief":"Relief hours assigned","network":"Support-network hours","coverage":"Delegable coverage","breakDeficit":"Missing breaks / week","formTitle":"Your week, in soft layers","caregiver":"Caregiver name","hours":"Care hours per week","sleep":"Sleep hours per night","breaks":"Real breaks per week","delegableInput":"Delegable task hours","networkInput":"Hours helpers can offer","build":"Build my relief plan","assignments":"Who takes what","breakPlan":"Break plan (one pause a day)","recommendations":"Gentle next steps","disclaimer":"Important: this is a practical planning aid only. It does not replace health, medical or psychosocial professionals, diagnosis or treatment. If you feel overwhelmed, unsafe or unable to continue, please seek professional help or local support services.","footer":"ARA 1168 · runs only on 127.0.0.1:11680 · no cloud, no telemetry","cloudNote":"Like layers of cloud, care gets lighter when it is spread out: delegate what others can do, keep a daily pause, and let the network carry part of the sky.","light":"Light","moderate":"Moderate","heavy":"Heavy","overload":"Overload","mon":"Monday","tue":"Tuesday","wed":"Wednesday","thu":"Thursday","fri":"Friday","sat":"Saturday","sun":"Sunday","walk":"walk outside","rest":"real rest","social":"time with someone","longer_pause":"longer pause","delegate_more":"Some delegable hours still have no helper — ask one more person or service.","confirm_assignments":"Confirm each assignment with the helper, with day and time.","schedule_breaks":"Put the daily pauses in the calendar like appointments.","expand_network":"Grow the support network: family, neighbours, community or local services.","protect_sleep":"Protect sleep: consider night cover on some days.","seek_support":"Load is very high — please look for professional or psychosocial support soon.","keep_rhythm":"Rhythm looks sustainable — keep the pauses and check in weekly.","taskCore":"Core care","taskErrands":"Errands and transport","taskHome":"Home tasks","taskAdmin":"Paperwork and calls","helperA":"Helper A","helperB":"Helper B","helperC":"Helper C","minutes":"min","hoursUnit":"h","errorMsg":"Please check the numbers and try again."},
pt: {"title":"ARA 1168 — Apoio de Cuidadores","subtitle":"Mapeie a carga, compartilhe o que pode ser compartilhado e proteja suas pausas — local e privado.","navOverview":"Visão da carga","navPlan":"Plano semanal de alívio","navBreaks":"Pausas","loadLabel":"Índice de carga do cuidador","projected":"Índice projetado após o alívio","delegable":"Horas delegáveis / semana","relief":"Horas de alívio atribuídas","network":"Horas da rede de apoio","coverage":"Cobertura do delegável","breakDeficit":"Pausas faltando / semana","formTitle":"Sua semana, em camadas suaves","caregiver":"Nome do cuidador","hours":"Horas de cuidado por semana","sleep":"Horas de sono por noite","breaks":"Pausas reais por semana","delegableInput":"Horas de tarefas delegáveis","networkInput":"Horas que ajudantes podem oferecer","build":"Montar meu plano de alívio","assignments":"Quem assume o quê","breakPlan":"Plano de pausas (uma por dia)","recommendations":"Próximos passos gentis","disclaimer":"Importante: isto é apenas um apoio prático de planejamento. Não substitui profissionais de saúde, médicos ou de apoio psicossocial, diagnóstico ou tratamento. Se você se sentir sobrecarregado, inseguro ou incapaz de continuar, busque ajuda profissional ou serviços locais de apoio.","footer":"ARA 1168 · roda só em 127.0.0.1:11680 · sem nuvem, sem telemetria","cloudNote":"Como camadas de nuvem, o cuidado fica mais leve quando se espalha: delegue o que outros podem fazer, mantenha uma pausa diária e deixe a rede carregar parte do céu.","light":"Leve","moderate":"Moderada","heavy":"Pesada","overload":"Sobrecarga","mon":"Segunda","tue":"Terça","wed":"Quarta","thu":"Quinta","fri":"Sexta","sat":"Sábado","sun":"Domingo","walk":"caminhada lá fora","rest":"descanso de verdade","social":"tempo com alguém","longer_pause":"pausa mais longa","delegate_more":"Algumas horas delegáveis ainda não têm ajudante — peça a mais uma pessoa ou serviço.","confirm_assignments":"Confirme cada atribuição com o ajudante, com dia e hora.","schedule_breaks":"Coloque as pausas diárias na agenda como compromissos.","expand_network":"Amplie a rede de apoio: família, vizinhos, comunidade ou serviços locais.","protect_sleep":"Proteja o sono: considere cobertura noturna em alguns dias.","seek_support":"A carga está muito alta — busque apoio profissional ou psicossocial em breve.","keep_rhythm":"O ritmo parece sustentável — mantenha as pausas e revise toda semana.","taskCore":"Cuidado central","taskErrands":"Compras e transporte","taskHome":"Tarefas da casa","taskAdmin":"Papelada e ligações","helperA":"Ajudante A","helperB":"Ajudante B","helperC":"Ajudante C","minutes":"min","hoursUnit":"h","errorMsg":"Confira os números e tente de novo."},
es: {"title":"ARA 1168 — Apoyo a Cuidadores","subtitle":"Mapea la carga, comparte lo que se puede compartir y protege tus pausas — local y privado.","navOverview":"Vista de la carga","navPlan":"Plan semanal de alivio","navBreaks":"Pausas","loadLabel":"Índice de carga del cuidador","projected":"Índice proyectado tras el alivio","delegable":"Horas delegables / semana","relief":"Horas de alivio asignadas","network":"Horas de la red de apoyo","coverage":"Cobertura de lo delegable","breakDeficit":"Pausas faltantes / semana","formTitle":"Tu semana, en capas suaves","caregiver":"Nombre del cuidador","hours":"Horas de cuidado por semana","sleep":"Horas de sueño por noche","breaks":"Pausas reales por semana","delegableInput":"Horas de tareas delegables","networkInput":"Horas que pueden ofrecer las ayudas","build":"Crear mi plan de alivio","assignments":"Quién asume qué","breakPlan":"Plan de pausas (una al día)","recommendations":"Próximos pasos amables","disclaimer":"Importante: esto es solo una ayuda práctica de planificación. No sustituye a profesionales de salud, médicos o de apoyo psicosocial, ni el diagnóstico o tratamiento. Si te sientes abrumado, inseguro o incapaz de continuar, busca ayuda profesional o servicios locales de apoyo.","footer":"ARA 1168 · funciona solo en 127.0.0.1:11680 · sin nube, sin telemetría","cloudNote":"Como capas de nube, el cuidado se aligera cuando se reparte: delega lo que otros pueden hacer, mantén una pausa diaria y deja que la red cargue parte del cielo.","light":"Ligera","moderate":"Moderada","heavy":"Pesada","overload":"Sobrecarga","mon":"Lunes","tue":"Martes","wed":"Miércoles","thu":"Jueves","fri":"Viernes","sat":"Sábado","sun":"Domingo","walk":"paseo al aire libre","rest":"descanso real","social":"tiempo con alguien","longer_pause":"pausa más larga","delegate_more":"Algunas horas delegables aún no tienen ayuda: pide a una persona o servicio más.","confirm_assignments":"Confirma cada asignación con la persona, con día y hora.","schedule_breaks":"Pon las pausas diarias en la agenda como citas.","expand_network":"Amplía la red de apoyo: familia, vecinos, comunidad o servicios locales.","protect_sleep":"Protege el sueño: considera cobertura nocturna algunos días.","seek_support":"La carga es muy alta: busca apoyo profesional o psicosocial pronto.","keep_rhythm":"El ritmo parece sostenible: mantén las pausas y revísalo cada semana.","taskCore":"Cuidado central","taskErrands":"Recados y transporte","taskHome":"Tareas del hogar","taskAdmin":"Trámites y llamadas","helperA":"Ayuda A","helperB":"Ayuda B","helperC":"Ayuda C","minutes":"min","hoursUnit":"h","errorMsg":"Revisa los números e inténtalo de nuevo."}
};
let lang = localStorage.getItem("ara1168-lang") || "en";
if (!I18N[lang]) lang = "en";
let last = null;
function t(k){ return I18N[lang][k] || k; }
function render(p){
  last = p;
  document.getElementById("score").textContent = p.load_score;
  document.getElementById("band").textContent = t(p.band);
  document.getElementById("projected").textContent = p.projected_score + "/100";
  document.getElementById("delegable").textContent = p.delegable_hours + t("hoursUnit");
  document.getElementById("relief").textContent = p.relief_hours + t("hoursUnit");
  document.getElementById("network").textContent = p.network_hours + t("hoursUnit");
  document.getElementById("coverage").textContent = p.coverage_pct + "%";
  document.getElementById("deficit").textContent = p.break_deficit;
  document.getElementById("assign").innerHTML = p.assignments.map(function(a){
    return "<li><span>" + a.task + " → " + a.helper + "</span><b>" + a.hours + t("hoursUnit") + "</b></li>";
  }).join("");
  document.getElementById("breakplan").innerHTML = p.break_plan.map(function(b){
    return "<li><span>" + t(b.day) + " · " + t(b.kind) + "</span><b>" + b.minutes + " " + t("minutes") + "</b></li>";
  }).join("");
  document.getElementById("recs").innerHTML = p.recommendations.map(function(r){
    return "<li>" + t(r) + "</li>";
  }).join("");
}
function applyLang(next){
  lang = next;
  localStorage.setItem("ara1168-lang", lang);
  document.documentElement.lang = lang === "pt" ? "pt-BR" : lang;
  document.title = t("title");
  document.querySelectorAll("[data-i18n]").forEach(function(el){ el.textContent = t(el.dataset.i18n); });
  document.querySelectorAll("[data-lang]").forEach(function(b){ b.classList.toggle("on", b.dataset.lang === lang); });
  if (last) render(last);
}
document.querySelectorAll("[data-lang]").forEach(function(b){
  b.addEventListener("click", function(){ applyLang(b.dataset.lang); });
});
document.getElementById("build").addEventListener("click", function(){
  const hours = parseFloat(document.getElementById("f-hours").value) || 0;
  const delegable = Math.min(parseFloat(document.getElementById("f-delegable").value) || 0, hours);
  const net = parseFloat(document.getElementById("f-network").value) || 0;
  const body = {
    caregiver: document.getElementById("f-caregiver").value || "Caregiver",
    hours_per_week: hours,
    sleep_hours: parseFloat(document.getElementById("f-sleep").value) || 0,
    breaks_per_week: parseInt(document.getElementById("f-breaks").value, 10) || 0,
    tasks: [
      {name: t("taskCore"), hours: Math.round((hours - delegable) * 10) / 10, delegable: false},
      {name: t("taskErrands"), hours: Math.round(delegable * 0.4 * 10) / 10, delegable: true},
      {name: t("taskHome"), hours: Math.round(delegable * 0.35 * 10) / 10, delegable: true},
      {name: t("taskAdmin"), hours: Math.round(delegable * 0.25 * 10) / 10, delegable: true}
    ],
    network: [
      {name: t("helperA"), hours_available: Math.round(net * 0.5 * 10) / 10},
      {name: t("helperB"), hours_available: Math.round(net * 0.3 * 10) / 10},
      {name: t("helperC"), hours_available: Math.round(net * 0.2 * 10) / 10}
    ]
  };
  fetch("/api/plan", {method: "POST", headers: {"Content-Type": "application/json"}, body: JSON.stringify(body)})
    .then(function(r){ if (!r.ok) throw new Error("bad"); return r.json(); })
    .then(function(p){ document.getElementById("err").textContent = ""; render(p); })
    .catch(function(){ document.getElementById("err").textContent = t("errorMsg"); });
});
applyLang(lang);
fetch("/api/demo").then(function(r){ return r.json(); }).then(render);
</script>
</body>
</html>
`
