package main

// uiHTML é a mesa de detetive: tampo de madeira escura, folha de dossiê
// envelhecida levemente torta à esquerda, quadro de cortiça com pistas
// alfinetadas à direita, barbante vermelho ligando os alfinetes, lupa
// sobre o termo investigado, fichas datilografadas para cada resultado e
// o carimbo CASO Nº 440. Sem CDN, sem fonte externa — só pilhas do
// sistema e CSS/SVG desenhados à mão.
const uiHTML = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 440 · Lupa — mesa de detetive</title>
<style>
  * { box-sizing: border-box; }
  body {
    margin: 0; min-height: 100vh; color: #2e2114;
    font-family: Georgia, "Times New Roman", serif;
    background:
      repeating-linear-gradient(90deg, rgba(0,0,0,.16) 0 2px, transparent 2px 118px),
      repeating-linear-gradient(0deg, rgba(255,214,150,.035) 0 3px, transparent 3px 7px),
      linear-gradient(160deg, #4a3420, #33220f 55%, #241708);
    padding: 26px 18px 44px;
  }
  .mesa { max-width: 1120px; margin: 0 auto; display: grid;
    grid-template-columns: minmax(0, 1.75fr) minmax(250px, 1fr); gap: 30px; align-items: start; }
  @media (max-width: 820px) { .mesa { grid-template-columns: 1fr; } }

  /* ---- folha do dossiê ---- */
  .dossie {
    position: relative; transform: rotate(-.7deg);
    background:
      radial-gradient(circle at 88% 12%, rgba(120,72,20,.20) 0 34px, transparent 36px),
      radial-gradient(circle at 88% 12%, transparent 0 40px, rgba(120,72,20,.28) 41px 44px, transparent 46px),
      repeating-linear-gradient(0deg, transparent 0 31px, rgba(140,110,60,.22) 31px 32px),
      linear-gradient(175deg, #f3e7c6, #ead9ae 70%, #e2cd97);
    border: 1px solid #c9b384; box-shadow: 0 18px 38px rgba(0,0,0,.55);
    padding: 34px 40px 38px 64px;
  }
  .dossie::before { content: ""; position: absolute; top: 0; bottom: 0; left: 44px;
    border-left: 2px solid rgba(179,84,63,.55); }
  .clipe { position: absolute; top: -16px; left: 58px; width: 26px; height: 62px;
    border: 5px solid #9aa0a4; border-radius: 14px; transform: rotate(9deg);
    box-shadow: 2px 3px 4px rgba(0,0,0,.35); }
  h1 { margin: 0; font-size: 40px; letter-spacing: .5px; }
  h1 .num { color: #a52a1e; }
  .slogan { margin: 2px 0 4px; font-style: italic; color: #6b5233; font-size: 18px; }
  .ficha-cabecalho { font-family: "Courier New", monospace; font-size: 13px; color: #6b5233;
    border-top: 1px dashed #a98d55; border-bottom: 1px dashed #a98d55; padding: 7px 0; margin: 14px 0 20px; }

  /* lupa sobre o termo */
  .lupa-wrap { position: relative; display: inline-block; margin: 6px 0 2px; }
  .termo-lupa { font-family: "Courier New", monospace; font-weight: bold; font-size: 21px;
    background: rgba(255,244,190,.65); padding: 2px 8px; }
  .lupa { position: absolute; right: -58px; top: -34px; width: 74px; height: 74px; pointer-events: none;
    border: 8px solid #8a6a35; border-radius: 50%;
    background: radial-gradient(circle at 34% 30%, rgba(255,255,255,.5), rgba(255,255,255,.08) 55%);
    box-shadow: inset 0 0 0 2px rgba(90,60,20,.35), 4px 6px 10px rgba(0,0,0,.3); }
  .lupa::after { content: ""; position: absolute; right: -30px; bottom: -34px; width: 15px; height: 52px;
    background: linear-gradient(#6e4a22, #4a2f12); border-radius: 8px; transform: rotate(-42deg); }

  /* formulário datilografado */
  form { margin-top: 26px; font-family: "Courier New", monospace; }
  label { display: block; font-size: 12px; letter-spacing: 2px; color: #6b5233; margin: 14px 0 3px; }
  input { width: 100%; font: inherit; font-size: 17px; color: #2e2114;
    background: transparent; border: 0; border-bottom: 2px dotted #8a6a35; padding: 4px 2px; outline: none; }
  input:focus { border-bottom: 2px solid #a52a1e; background: rgba(255,248,214,.5); }
  button { margin-top: 20px; font-family: "Courier New", monospace; font-weight: bold; letter-spacing: 2px;
    background: #a52a1e; color: #f7ecd2; border: 3px double #f7ecd2; outline: 2px solid #a52a1e;
    padding: 10px 22px; cursor: pointer; transform: rotate(-1.2deg); }
  button:hover { background: #8c1f14; }
  .atalhos { margin-top: 14px; font-size: 13px; }
  .atalhos a { color: #7a3b12; margin-right: 14px; }

  /* fichas de resultado */
  #resultados { margin-top: 30px; }
  .ficha { position: relative; background: linear-gradient(178deg, #fbf4dc, #f1e3ba);
    border: 1px solid #cbb37e; box-shadow: 3px 5px 12px rgba(60,40,10,.28);
    padding: 16px 20px 14px 26px; margin: 0 0 20px; font-family: "Courier New", monospace; }
  .ficha:nth-child(odd) { transform: rotate(-.9deg); margin-right: 26px; }
  .ficha:nth-child(even) { transform: rotate(.8deg); margin-left: 26px; }
  .ficha::before { content: ""; position: absolute; top: -9px; left: 50%; width: 17px; height: 17px;
    border-radius: 50%; background: radial-gradient(circle at 35% 30%, #e88, #a52a1e 65%, #6e150c);
    box-shadow: 2px 3px 4px rgba(0,0,0,.4); }
  .ficha .arq { font-weight: bold; font-size: 17px; }
  .ficha .rel { float: right; color: #a52a1e; font-weight: bold; }
  .ficha .trecho { margin: 8px 0 6px; font-size: 13.5px; color: #43331c; white-space: pre-wrap; word-break: break-word; }
  .ficha .pistas { font-size: 12px; color: #6b5233; }
  .vazio { font-style: italic; color: #6b5233; font-family: Georgia, serif; }

  .carimbo { position: absolute; right: 30px; bottom: 22px; transform: rotate(-11deg);
    border: 4px solid rgba(165,42,30,.85); color: rgba(165,42,30,.9);
    font-family: "Courier New", monospace; font-weight: bold; font-size: 24px; letter-spacing: 2px;
    padding: 5px 16px; mix-blend-mode: multiply; pointer-events: none; }

  /* ---- quadro de cortiça ---- */
  .cortica { position: relative; transform: rotate(1.1deg); padding: 26px 22px 30px;
    background:
      radial-gradient(rgba(90,55,20,.35) 1.2px, transparent 1.6px) 0 0/13px 13px,
      radial-gradient(rgba(210,160,90,.5) 1.4px, transparent 1.9px) 6px 7px/17px 17px,
      linear-gradient(165deg, #b07f45, #96682f);
    border: 12px solid #5d3d1e; box-shadow: 0 16px 34px rgba(0,0,0,.55); }
  .cortica h2 { margin: 0 0 4px; color: #f7ecd2; font-size: 21px; text-shadow: 1px 2px 2px rgba(0,0,0,.45); }
  .cortica .sub { color: #f0dcae; font-style: italic; font-size: 13.5px; margin: 0 0 16px; }
  .pista { position: relative; display: inline-block; margin: 0 10px 16px 0; padding: 7px 12px 6px;
    background: #fbf4dc; border: 1px solid #cbb37e; box-shadow: 2px 4px 8px rgba(50,30,5,.4);
    font-family: "Courier New", monospace; font-size: 14px; cursor: pointer; }
  .pista:nth-child(odd) { transform: rotate(-2deg); }
  .pista:nth-child(even) { transform: rotate(1.6deg); }
  .pista::before { content: ""; position: absolute; top: -7px; left: 50%; width: 12px; height: 12px;
    border-radius: 50%; background: radial-gradient(circle at 35% 30%, #ffe9a8, #c8922a 65%, #7a5510);
    box-shadow: 1px 2px 3px rgba(0,0,0,.45); }
  .pista small { color: #a52a1e; font-weight: bold; }
  .barbante { width: 100%; height: 54px; display: block; margin: 2px 0 8px; }
  .inventario { background: rgba(251,244,220,.94); border: 1px solid #cbb37e; transform: rotate(-1deg);
    padding: 13px 16px; font-family: "Courier New", monospace; font-size: 13.5px; line-height: 1.75;
    box-shadow: 2px 5px 10px rgba(50,30,5,.4); }
  .inventario b { color: #a52a1e; }
  .privacidade { margin-top: 18px; color: #f7ecd2; font-size: 13.5px; font-style: italic;
    text-shadow: 1px 1px 2px rgba(0,0,0,.5); }
</style>
</head>
<body>
<main class="mesa">
  <section class="dossie">
    <div class="clipe"></div>
    <h1>ARA <span class="num">440</span> · Lupa</h1>
    <p class="slogan">Nenhuma pista escapa da lupa.</p>
    <div class="ficha-cabecalho">DEPARTAMENTO DE BUSCA LOCAL · ÍNDICE INVERTIDO · TF-IDF · SINÔNIMOS PT-BR · SEM REDE</div>

    <div class="lupa-wrap"><span class="termo-lupa" id="termoLupa">autenticação de usuário</span><span class="lupa"></span></div>

    <form id="form">
      <label for="q">TERMOS DA INVESTIGAÇÃO</label>
      <input id="q" value="autenticação de usuário" autocomplete="off">
      <label for="dir">PASTA DO PROJETO (VAZIO = EXEMPLO EMBUTIDO)</label>
      <input id="dir" placeholder="examples/loja" autocomplete="off">
      <button type="submit">INVESTIGAR</button>
      <div class="atalhos">
        casos prontos:
        <a href="#" data-q="autenticação de usuário">autenticação</a>
        <a href="#" data-q="cobrança">cobrança</a>
        <a href="#" data-q="cache e expiração">cache</a>
        <a href="#" data-q="relatório de vendas">relatório</a>
      </div>
    </form>

    <div id="resultados"><p class="vazio">Abrindo o dossiê…</p></div>
    <div class="carimbo">CASO Nº 440</div>
  </section>

  <aside class="cortica">
    <h2>Quadro de pistas</h2>
    <p class="sub">termos relacionados, ligados pelo barbante — clique numa pista para segui-la</p>
    <svg class="barbante" viewBox="0 0 300 54" preserveAspectRatio="none" aria-hidden="true">
      <polyline points="18,10 82,40 148,12 214,42 282,14" fill="none" stroke="#a52a1e" stroke-width="2.5"/>
      <circle cx="18" cy="10" r="5" fill="#a52a1e"/><circle cx="82" cy="40" r="5" fill="#c8922a"/>
      <circle cx="148" cy="12" r="5" fill="#a52a1e"/><circle cx="214" cy="42" r="5" fill="#c8922a"/>
      <circle cx="282" cy="14" r="5" fill="#a52a1e"/>
    </svg>
    <div id="pistas"></div>
    <div class="inventario" id="inventario">inventário do índice: …</div>
    <p class="privacidade">Tudo fica nesta mesa: o índice vive na memória, o servidor escuta só em 127.0.0.1:4400 e nenhum termo sai da máquina.</p>
  </aside>
</main>
<script>
const $ = id => document.getElementById(id);
const esc = s => String(s).replace(/[&<>"']/g, c => ({"&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;"}[c]));

async function investigar(q) {
  $("termoLupa").textContent = q;
  const dir = $("dir").value.trim();
  const url = "/api/search?q=" + encodeURIComponent(q) + (dir ? "&dir=" + encodeURIComponent(dir) : "");
  const res = await fetch(url);
  const data = await res.json();
  if (!res.ok) {
    $("resultados").innerHTML = '<p class="vazio">Pista falsa: ' + esc(data.erro || res.status) + "</p>";
    return;
  }
  let html = "";
  if (data.expanded.length)
    html += '<p class="vazio">pistas sinônimas seguidas: ' + esc(data.expanded.join(", ")) + "</p>";
  if (!data.hits.length)
    html += '<p class="vazio">Nenhuma pista encontrada neste projeto. Tente outros termos.</p>';
  data.hits.forEach((h, i) => {
    html += '<article class="ficha"><span class="rel">relevância ' + h.score.toFixed(3) + "</span>" +
      '<span class="arq">' + (i + 1) + ". " + esc(h.path) + "</span>" +
      '<p class="trecho">linha ' + h.line + ": " + esc(h.snippet) + "</p>" +
      '<div class="pistas">termos casados: ' + esc(h.matched.join(", ")) + "</div></article>";
  });
  $("resultados").innerHTML = html;
  $("pistas").innerHTML = data.related.map(r =>
    '<span class="pista" data-q="' + esc(r.term) + '">' + esc(r.term) +
    ' <small>×' + r.files + "</small></span>").join("") ||
    '<span class="pista">sem pistas</span>';
  document.querySelectorAll(".pista[data-q]").forEach(el =>
    el.addEventListener("click", () => { $("q").value = el.dataset.q; investigar(el.dataset.q); }));
  const s = data.stats;
  $("inventario").innerHTML = "INVENTÁRIO DO ÍNDICE<br>arquivos: <b>" + s.files + "</b><br>" +
    "termos únicos: <b>" + s.terms + "</b><br>postagens: <b>" + s.postings + "</b><br>" +
    "ocorrências: <b>" + s.tokens + "</b>";
}
$("form").addEventListener("submit", e => { e.preventDefault(); investigar($("q").value.trim()); });
document.querySelectorAll(".atalhos a").forEach(a =>
  a.addEventListener("click", e => { e.preventDefault(); $("q").value = a.dataset.q; investigar(a.dataset.q); }));
investigar($("q").value);
</script>
</body>
</html>
`
