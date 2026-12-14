package main

// indexHTML é a central telefônica do Eco: painel escuro de baquelite
// com parafusos, placa de latão, luzes piloto que acendem e piscam por
// severidade, conectores com cabos desenhados em SVG, etiquetas
// datilografadas e a fita de papel do teletipo onde os ecos são
// impressos. Fontes do sistema, nenhum recurso externo: offline.
const indexHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 413 Eco — central de logs</title>
<style>
  * { box-sizing: border-box; }
  body {
    margin: 0; padding: 28px 16px 48px;
    background:
      repeating-linear-gradient(90deg, #3a2c1e 0 118px, #34281b 118px 120px),
      #3a2c1e;
    font-family: "Courier New", Courier, monospace; color: #e8dcc0;
  }
  .painel {
    max-width: 980px; margin: 0 auto; position: relative;
    background: radial-gradient(120% 90% at 50% 0%, #26201a 0%, #171310 55%, #100d0a 100%);
    border: 3px solid #4a3a2a; border-radius: 22px;
    box-shadow: 0 24px 60px rgba(0,0,0,.65), inset 0 1px 0 rgba(255,235,200,.14);
    padding: 34px 40px 30px;
  }
  .parafuso {
    position: absolute; width: 16px; height: 16px; border-radius: 50%;
    background: radial-gradient(circle at 35% 30%, #a68d64, #5c4a30 70%);
    box-shadow: inset 0 -2px 3px rgba(0,0,0,.6);
  }
  .parafuso::after {
    content: ""; position: absolute; left: 1px; right: 1px; top: 7px; height: 2px;
    background: #2e2418; transform: rotate(38deg);
  }
  .p1 { top: 14px; left: 14px; } .p2 { top: 14px; right: 14px; }
  .p3 { bottom: 14px; left: 14px; } .p4 { bottom: 14px; right: 14px; }
  .topo { display: flex; flex-wrap: wrap; gap: 20px; align-items: stretch; }
  .placa {
    background: linear-gradient(180deg, #a07f45, #8a6d3b 55%, #75592d);
    border: 2px solid #5c4630; border-radius: 8px; padding: 14px 22px 12px;
    color: #241a0e; box-shadow: inset 0 1px 0 rgba(255,240,200,.55), 0 3px 8px rgba(0,0,0,.5);
  }
  .placa h1 { margin: 0; font-size: 34px; letter-spacing: 5px; font-weight: bold; }
  .placa p { margin: 3px 0 0; font-size: 13px; letter-spacing: 1px; }
  .resumo {
    flex: 1; min-width: 260px; align-self: center; text-align: right;
    font-size: 15px; line-height: 1.7; color: #cbbd97;
  }
  .resumo b { color: #ffb224; font-size: 19px; }
  .etiqueta {
    display: inline-block; background: #e8dcc0; color: #3a2f22;
    padding: 3px 10px 2px; font-size: 11px; letter-spacing: 2px;
    box-shadow: 0 1px 3px rgba(0,0,0,.55); transform: rotate(-.6deg);
  }
  .luzes {
    display: flex; flex-wrap: wrap; gap: 8px 4px; justify-content: space-between;
    margin: 30px 2px 6px; padding: 18px 14px 14px;
    border: 1px solid #33291e; border-radius: 14px;
    background: linear-gradient(180deg, rgba(255,235,200,.05), rgba(0,0,0,.25));
  }
  .piloto { width: 118px; text-align: center; }
  .lampada {
    width: 46px; height: 46px; margin: 0 auto 8px; border-radius: 50%;
    background: #241c14; border: 3px solid #5c4630; position: relative;
    box-shadow: inset 0 3px 8px rgba(0,0,0,.8);
  }
  .lampada i {
    position: absolute; inset: 6px; border-radius: 50%; display: block;
    background: var(--cor); opacity: .14;
  }
  .lampada i::after {
    content: ""; position: absolute; top: 4px; left: 7px; width: 9px; height: 9px;
    border-radius: 50%; background: rgba(255,255,255,.65);
  }
  .piloto.acesa .lampada i { opacity: 1; box-shadow: 0 0 22px var(--cor), 0 0 46px var(--cor); }
  .piloto.piscando .lampada i { animation: pisca .85s steps(2, start) infinite; }
  .piloto.piscando-lento .lampada i { animation: pisca 1.9s ease-in-out infinite; }
  @keyframes pisca { 50% { opacity: .18; box-shadow: none; } }
  .piloto .nome { font-size: 11px; letter-spacing: 2px; color: #a79b8a; }
  .piloto .conta { font-size: 22px; font-weight: bold; color: #f2e8cf; margin-top: 2px; }
  .linha-cabos { display: block; width: 100%; height: 86px; margin-top: 2px; }
  .mesa {
    display: flex; flex-wrap: wrap; gap: 14px; align-items: end;
    margin: 10px 2px 22px;
  }
  .mesa label { display: block; margin-bottom: 7px; }
  .mesa input {
    width: min(520px, 78vw); padding: 11px 13px; font: inherit; font-size: 15px;
    color: #f2e8cf; background: #0e0b08; border: 2px solid #5c4630; border-radius: 8px;
    box-shadow: inset 0 2px 6px rgba(0,0,0,.85);
  }
  .mesa input:focus { outline: 2px solid #ffb224; outline-offset: 1px; }
  .botao {
    font: inherit; font-size: 14px; letter-spacing: 1px; cursor: pointer;
    padding: 11px 18px; border-radius: 8px; border: 2px solid #5c4630;
    background: linear-gradient(180deg, #a07f45, #75592d); color: #1d1408; font-weight: bold;
    box-shadow: 0 3px 0 #3a2c16, 0 6px 12px rgba(0,0,0,.5);
  }
  .botao:active { transform: translateY(2px); box-shadow: 0 1px 0 #3a2c16; }
  .botao.claro { background: linear-gradient(180deg, #e8dcc0, #cbbd97); }
  #aviso { min-height: 20px; color: #ffb224; font-size: 14px; margin: 0 2px 12px; }
  .fita {
    position: relative; background:
      repeating-linear-gradient(180deg, transparent 0 27px, rgba(140,110,70,.14) 27px 28px),
      linear-gradient(180deg, #f6eed6, #f2e8cf 40%, #eadfc2);
    color: #33302a; border-radius: 3px; padding: 26px 44px 30px;
    box-shadow: 0 14px 34px rgba(0,0,0,.55);
  }
  .fita::before, .fita::after {
    content: ""; position: absolute; top: 0; bottom: 0; width: 22px;
    background-image: radial-gradient(circle, #b7a67f 3.2px, transparent 3.8px);
    background-size: 22px 26px; background-position: center 8px;
  }
  .fita::before { left: 4px; } .fita::after { right: 4px; }
  .fita h2 { margin: 0 0 4px; font-size: 14px; letter-spacing: 3px; color: #6b5a44; font-weight: normal; }
  .eco { padding: 11px 0 9px; border-bottom: 1px dashed rgba(107,90,68,.45); }
  .eco:last-child { border-bottom: none; }
  .eco .cabeca { font-size: 15.5px; line-height: 1.45; word-break: break-word; }
  .eco .vezes { font-weight: bold; font-size: 19px; }
  .eco .nivel { font-weight: bold; letter-spacing: 1px; }
  .eco .barra { height: 7px; margin: 6px 0 5px; background: var(--cor); max-width: 100%; }
  .eco .detalhe { font-size: 12.5px; color: #6b5a44; line-height: 1.55; word-break: break-word; }
  .horas { margin-top: 22px; }
  .horas .trilho { display: flex; align-items: end; gap: 10px; height: 92px; margin-top: 12px; }
  .hora { flex: 1; text-align: center; min-width: 44px; }
  .hora .coluna {
    margin: 0 auto; width: 34px; background: repeating-linear-gradient(180deg, #ffb224 0 7px, #8a6d3b 7px 9px);
    border: 1px solid #5c4630; min-height: 3px;
  }
  .hora.pico .coluna { background: repeating-linear-gradient(180deg, #e5484d 0 7px, #7a2e30 7px 9px); }
  .hora .rotulo { font-size: 11px; margin-top: 6px; color: #cbbd97; word-break: break-all; }
  .hora .valor { font-size: 14px; font-weight: bold; color: #f2e8cf; }
  .rodape { margin-top: 24px; text-align: center; font-size: 12.5px; color: #8a7a5f; line-height: 1.7; }
  @media (max-width: 640px) {
    .painel { padding: 26px 18px 22px; }
    .resumo { text-align: left; }
    .fita { padding: 22px 34px 26px; }
    .piloto { width: 86px; }
  }
</style>
</head>
<body>
<main class="painel">
  <span class="parafuso p1"></span><span class="parafuso p2"></span>
  <span class="parafuso p3"></span><span class="parafuso p4"></span>

  <div class="topo">
    <div class="placa">
      <h1>ECO · 413</h1>
      <p>O erro que volta, contado pelo eco</p>
      <p>CENTRAL DE LOGS — LINHA LOCAL, SEM SAÍDA</p>
    </div>
    <div class="resumo" id="resumo">ligando a central…</div>
  </div>

  <section class="luzes" id="luzes" aria-label="Luzes piloto por severidade"></section>

  <svg class="linha-cabos" viewBox="0 0 900 86" preserveAspectRatio="none" aria-hidden="true">
    <g fill="none" stroke-linecap="round" stroke-width="5">
      <path d="M70 6 C 60 66, 190 72, 205 10" stroke="#e5484d"/>
      <path d="M205 10 C 215 74, 340 70, 355 8" stroke="#f76b15"/>
      <path d="M355 8 C 365 68, 490 74, 505 10" stroke="#ffb224"/>
      <path d="M505 10 C 515 72, 640 68, 655 8" stroke="#46a758"/>
      <path d="M655 8 C 665 66, 790 72, 805 10" stroke="#3e9bdc"/>
    </g>
    <g fill="#0e0b08" stroke="#8a6d3b" stroke-width="3">
      <circle cx="70" cy="8" r="11"/><circle cx="205" cy="10" r="11"/>
      <circle cx="355" cy="8" r="11"/><circle cx="505" cy="10" r="11"/>
      <circle cx="655" cy="8" r="11"/><circle cx="805" cy="10" r="11"/>
    </g>
    <g fill="#cbbd97">
      <circle cx="70" cy="8" r="3.5"/><circle cx="205" cy="10" r="3.5"/>
      <circle cx="355" cy="8" r="3.5"/><circle cx="505" cy="10" r="3.5"/>
      <circle cx="655" cy="8" r="3.5"/><circle cx="805" cy="10" r="3.5"/>
    </g>
  </svg>

  <div class="mesa">
    <div>
      <label class="etiqueta" for="caminho">ARQUIVO OU PASTA DE LOGS NESTE DISCO</label>
      <input id="caminho" type="text" placeholder="/var/log/meu-app  ou  ~/projeto/app.log" autocomplete="off" spellcheck="false">
    </div>
    <button class="botao" id="ligar" type="button">Ligar a linha</button>
    <button class="botao claro" id="demo" type="button">Ouvir a demo</button>
  </div>
  <p id="aviso" role="status"></p>

  <section class="fita" aria-label="Fita do teletipo com os ecos">
    <h2>*** FITA DO TELETIPO — ECOS, DO MAIS OUVIDO PARA O MENOS ***</h2>
    <div id="ecos">aguardando a primeira transmissão…</div>
  </section>

  <section class="horas" aria-label="Linhas por hora">
    <span class="etiqueta">MOVIMENTO DA CENTRAL, HORA A HORA</span>
    <div class="trilho" id="horas"></div>
  </section>

  <p class="rodape">
    painel de baquelite · luzes piloto por severidade · fita de teletipo<br>
    100% local em 127.0.0.1:4130 — nenhum log sai desta máquina, nada é executado.
  </p>
</main>

<script>
"use strict";
var CORES = {FATAL:"#e5484d", ERROR:"#f76b15", WARN:"#ffb224", INFO:"#46a758",
             DEBUG:"#3e9bdc", TRACE:"#8e8ea0", DESCONHECIDO:"#a79b8a"};
var ORDEM = ["FATAL","ERROR","WARN","INFO","DEBUG","TRACE","DESCONHECIDO"];

function esc(s) {
  return String(s == null ? "" : s).replace(/[&<>"']/g, function (c) {
    return {"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c];
  });
}

function desenhar(rep) {
  document.getElementById("resumo").innerHTML =
    "fonte <b>" + esc(rep.source) + "</b><br>" +
    esc(rep.total_lines) + " linhas · " + esc(rep.groups.length) + " assinaturas<br>" +
    "pico <b>" + esc(rep.peak_hour) + "</b> com " + esc(rep.peak_count) + " linhas";

  var luzes = "";
  ORDEM.forEach(function (sev) {
    var n = rep.by_severity[sev] || 0;
    if (sev === "TRACE" && n === 0) return;
    var classe = "piloto";
    if (n > 0) classe += " acesa";
    if (n > 0 && (sev === "FATAL" || sev === "ERROR")) classe += " piscando";
    if (n > 0 && sev === "WARN") classe += " piscando-lento";
    luzes += '<div class="' + classe + '" style="--cor:' + CORES[sev] + '">' +
      '<div class="lampada"><i></i></div>' +
      '<div class="nome">' + sev + '</div>' +
      '<div class="conta">' + n + '</div></div>';
  });
  document.getElementById("luzes").innerHTML = luzes;

  var max = 1;
  rep.groups.forEach(function (g) { if (g.count > max) max = g.count; });
  var fita = "";
  rep.groups.forEach(function (g) {
    var largura = Math.max(2, Math.round(g.count * 100 / max));
    fita += '<article class="eco" style="--cor:' + (CORES[g.severity] || "#a79b8a") + '">' +
      '<div class="cabeca"><span class="vezes">' + g.count + '×</span> ' +
      '<span class="nivel" style="color:' + (CORES[g.severity] || "#a79b8a") + '">[' + esc(g.severity) + ']</span> ' +
      esc(g.signature) + '</div>' +
      '<div class="barra" style="width:' + largura + '%"></div>' +
      '<div class="detalhe">primeira: ' + esc(g.first) + ' · última: ' + esc(g.last) +
      ' · em ' + esc((g.files || []).join(", ")) + '<br>exemplo mascarado: ' + esc(g.example) + '</div>' +
      '</article>';
  });
  document.getElementById("ecos").innerHTML = fita || "nenhum eco: o log estava vazio.";

  var maxHora = 1;
  rep.by_hour.forEach(function (b) { if (b.count > maxHora) maxHora = b.count; });
  var horas = "";
  rep.by_hour.forEach(function (b) {
    var altura = Math.max(3, Math.round(b.count * 62 / maxHora));
    horas += '<div class="hora' + (b.hour === rep.peak_hour ? " pico" : "") + '">' +
      '<div class="valor">' + b.count + '</div>' +
      '<div class="coluna" style="height:' + altura + 'px"></div>' +
      '<div class="rotulo">' + esc(b.hour) + '</div></div>';
  });
  document.getElementById("horas").innerHTML = horas;

  var aviso = document.getElementById("aviso");
  aviso.textContent = (rep.warnings && rep.warnings.length)
    ? "avisos da central: " + rep.warnings.join(" · ") : "";
}

function chamar(url, opcoes) {
  var aviso = document.getElementById("aviso");
  aviso.textContent = "escutando a linha…";
  fetch(url, opcoes).then(function (r) {
    return r.json().then(function (dados) {
      if (!r.ok) throw new Error(dados.error || ("HTTP " + r.status));
      desenhar(dados);
    });
  }).catch(function (e) { aviso.textContent = "linha muda: " + e.message; });
}

document.getElementById("demo").addEventListener("click", function () { chamar("/api/demo"); });
document.getElementById("ligar").addEventListener("click", function () {
  var caminho = document.getElementById("caminho").value.trim();
  if (!caminho) {
    document.getElementById("aviso").textContent = "digite o arquivo ou a pasta de logs antes de ligar a linha.";
    return;
  }
  chamar("/api/scan", {
    method: "POST", headers: {"Content-Type": "application/json"},
    body: JSON.stringify({path: caminho})
  });
});
document.getElementById("caminho").addEventListener("keydown", function (e) {
  if (e.key === "Enter") document.getElementById("ligar").click();
});
chamar("/api/demo");
</script>
</body>
</html>
`
