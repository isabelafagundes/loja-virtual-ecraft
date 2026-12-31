/* eCraft — esboço de interface. Só para ver e testar o visual: nada aqui é a loja de verdade. */

const ic = (n, cls = "icone") => `<svg class="${cls}" aria-hidden="true"><use href="#ic-${n}"/></svg>`;

const SIMBOLOS = `
<svg width="0" height="0" style="position:absolute" aria-hidden="true" focusable="false"><defs>
  <!-- motivo de flor (inspirado na logo) -->
  <symbol id="flor" viewBox="0 0 100 100">
    <g fill="var(--p, currentColor)">
      <path id="petala" d="M45 46C28 48 10 40 11 14C14 9 22 9 28 11C42 15 48 28 45 46Z"/>
      <use href="#petala" transform="rotate(90 50 50)"/>
      <use href="#petala" transform="rotate(180 50 50)"/>
      <use href="#petala" transform="rotate(270 50 50)"/>
    </g>
    <circle cx="50" cy="50" r="7" fill="var(--c, currentColor)"/>
  </symbol>
  <symbol id="flor-logo" viewBox="0 0 100 100">
    <rect width="100" height="100" rx="20" fill="currentColor"/>
    <g style="--p:#fff;--c:currentColor"><use href="#flor" x="9" y="9" width="82" height="82"/></g>
    <g fill="#fff"><rect x="47" y="0" width="6" height="11"/><rect x="47" y="89" width="6" height="11"/><rect x="0" y="47" width="11" height="6"/><rect x="89" y="47" width="11" height="6"/></g>
  </symbol>
  <!-- ilustrações provisórias de produto -->
  <symbol id="i-stencil" viewBox="0 0 120 120">
    <rect x="22" y="12" width="76" height="96" rx="6" fill="#fff" stroke="currentColor" stroke-width="3"/>
    <use href="#flor" x="33" y="36" width="54" height="54"/>
  </symbol>
  <symbol id="i-caneta" viewBox="0 0 120 120">
    <g transform="rotate(-38 60 60)">
      <rect x="48" y="8" width="24" height="74" rx="7" fill="#fff" stroke="currentColor" stroke-width="3"/>
      <rect x="48" y="8" width="24" height="22" rx="7" fill="currentColor"/>
      <path d="M48 82h24L60 108z" fill="currentColor"/>
      <rect x="48" y="52" width="24" height="6" fill="currentColor" opacity=".35"/>
    </g>
  </symbol>
  <symbol id="i-pincel" viewBox="0 0 120 120">
    <g transform="rotate(32 60 60)">
      <rect x="53" y="4" width="14" height="58" rx="7" fill="#fff" stroke="currentColor" stroke-width="3"/>
      <rect x="51" y="60" width="18" height="18" fill="currentColor"/>
      <path d="M51 78C51 96 57 106 60 114C63 106 69 96 69 78Z" fill="currentColor"/>
    </g>
  </symbol>
  <symbol id="i-termo" viewBox="0 0 120 120">
    <path d="M22 14h56l22 22v70a4 4 0 0 1-4 4H26a4 4 0 0 1-4-4z" fill="#fff" stroke="currentColor" stroke-width="3" stroke-linejoin="round"/>
    <path d="M78 14v22h22" fill="none" stroke="currentColor" stroke-width="3" stroke-linejoin="round"/>
    <path d="M34 58q7-9 14 0t14 0 14 0M34 76q7-9 14 0t14 0 14 0M34 94q7-9 14 0t14 0" fill="none" stroke="currentColor" stroke-width="4" stroke-linecap="round"/>
  </symbol>
  <symbol id="i-kit" viewBox="0 0 120 120">
    <use href="#i-pincel" x="-26" y="6" width="88" height="88"/>
    <use href="#i-pincel" x="0" y="14" width="96" height="96"/>
    <use href="#i-pincel" x="30" y="6" width="88" height="88"/>
  </symbol>
  <symbol id="i-saldao" viewBox="0 0 120 120">
    <path d="M14 56 60 10h46v46L60 102z" fill="#fff" stroke="currentColor" stroke-width="3" stroke-linejoin="round"/>
    <circle cx="86" cy="32" r="7" fill="currentColor"/>
    <path d="M40 66l20-20M52 78l20-20" stroke="currentColor" stroke-width="4" stroke-linecap="round"/>
  </symbol>
  <!-- ícones de interface -->
  <symbol id="ic-lupa" viewBox="0 0 24 24"><circle cx="11" cy="11" r="7"/><path d="m20 20-3.500-3.500"/></symbol>
  <symbol id="ic-carrinho" viewBox="0 0 24 24"><circle cx="9" cy="20" r="1.500"/><circle cx="18" cy="20" r="1.500"/><path d="M2 3h3l2.600 12.400a1 1 0 0 0 1 .8h8.900a1 1 0 0 0 1-.8L20 7H6"/></symbol>
  <symbol id="ic-usuario" viewBox="0 0 24 24"><circle cx="12" cy="8" r="4"/><path d="M4 21c0-4 3.600-7 8-7s8 3 8 7"/></symbol>
  <symbol id="ic-coracao" viewBox="0 0 24 24"><path d="M20.800 4.600a5.500 5.500 0 0 0-7.800 0L12 5.700l-1-1.100a5.500 5.500 0 0 0-7.800 7.800l1 1.100L12 21.200l7.800-7.700 1-1.100a5.500 5.500 0 0 0 0-7.800z"/></symbol>
  <symbol id="ic-caminhao" viewBox="0 0 24 24"><path d="M1 6h13v10H1z"/><path d="M14 9h4l4 4v3h-8"/><circle cx="6" cy="18" r="2"/><circle cx="18" cy="18" r="2"/></symbol>
  <symbol id="ic-cartao" viewBox="0 0 24 24"><rect x="2" y="5" width="20" height="14" rx="2"/><path d="M2 10h20"/></symbol>
  <symbol id="ic-escudo" viewBox="0 0 24 24"><path d="M12 2 4 5v6c0 5 3.400 9 8 11 4.600-2 8-6 8-11V5z"/><path d="m9 12 2 2 4-4"/></symbol>
  <symbol id="ic-menu" viewBox="0 0 24 24"><path d="M4 6h16M4 12h16M4 18h16"/></symbol>
  <symbol id="ic-ajuda" viewBox="0 0 24 24"><circle cx="12" cy="12" r="10"/><path d="M9.100 9a3 3 0 0 1 5.800 1c0 2-3 3-3 3"/><path d="M12 17h.010"/></symbol>
  <symbol id="ic-seta" viewBox="0 0 24 24"><path d="M5 12h14M13 6l6 6-6 6"/></symbol>
  <symbol id="ic-chev" viewBox="0 0 24 24"><path d="M9 5l7 7-7 7"/></symbol>
  <symbol id="ic-etiqueta" viewBox="0 0 24 24"><path d="M3 4.5A1.5 1.5 0 0 1 4.5 3h6.9a1.5 1.5 0 0 1 1.06.44l7.1 7.1a1.5 1.5 0 0 1 0 2.12l-6.9 6.9a1.5 1.5 0 0 1-2.12 0l-7.1-7.1A1.5 1.5 0 0 1 3 11.4z"/><circle cx="8" cy="8" r="1.3"/></symbol>
  <symbol id="ic-tel" viewBox="0 0 24 24"><path d="M22 16.900v3a2 2 0 0 1-2.200 2 19.800 19.800 0 0 1-8.600-3.100 19.500 19.500 0 0 1-6-6A19.800 19.800 0 0 1 2.100 4.200 2 2 0 0 1 4.100 2h3a2 2 0 0 1 2 1.700c.1 1 .4 1.900.7 2.800a2 2 0 0 1-.5 2.100L8.100 9.900a16 16 0 0 0 6 6l1.300-1.300a2 2 0 0 1 2.100-.4c.9.300 1.800.6 2.800.7A2 2 0 0 1 22 16.900z"/></symbol>
  <symbol id="ic-alerta" viewBox="0 0 24 24"><path d="M12 3 2 20h20z"/><path d="M12 10v4M12 17h.010"/></symbol>
  <symbol id="ic-x" viewBox="0 0 24 24"><path d="M6 6l12 12M18 6 6 18"/></symbol>
</defs></svg>`;

function cabecalho(pagina) {
  const itens = [
    ["Stencils", "lista.html?d=stencils"], ["Canetas de tecido", "lista.html?d=canetas"], ["Pincéis", "lista.html?d=pinceis"], ["Termocolantes", "lista.html?d=termocolantes"],
  ];
  const lis = itens.map(([t, h]) => `<li><a href="${h}"${pagina === t ? ' aria-current="page"' : ""}>${t}</a></li>`).join("");
  return `
  <div class="barra-topo"><div class="wrap"><ul>
    <li>${ic("caminhao")} Frete grátis acima de R$100</li>
    <li>${ic("cartao")} Até 3x sem juros</li>
    <li class="so-desk">${ic("escudo")} Compra segura</li>
  </ul>
  <button class="zoom-link" id="btn-zoom" type="button" aria-label="Aumentar o tamanho das letras"><b aria-hidden="true">A+</b> Aumentar letra</button></div></div>
  <div class="topo-caixa"><header class="topo">
    <div class="topo-fundo"><div class="wrap topo-linha">
      <a class="logo" href="index.html" aria-label="eCraft, página inicial"><img src="assets/logo.png" alt="eCraft — Stencils e Pintura"></a>
      <form class="busca" role="search" action="lista.html">
        <label class="so-leitor" for="q">Buscar produtos</label>
        <input id="q" name="q" type="search" placeholder="O que procura?" autocomplete="off">
        <button type="submit">${ic("lupa")}<span>Buscar</span></button>
        <div class="sugestoes" id="sugestoes" hidden></div>
      </form>
      <div class="acoes">
        <a class="acao esconde-mobile" href="conta.html">${ic("usuario")}<span class="txt" data-conta>Entrar</span></a>
        <a class="acao esconde-mobile" href="lista.html?favoritos=1">${ic("coracao")}<span class="txt">Favoritos</span></a>
        <a class="acao" href="carrinho.html">${ic("carrinho")}<span class="num" hidden></span><span class="txt">Carrinho</span></a>
        <button class="acao btn-menu" id="btn-menu" type="button" aria-expanded="false" aria-controls="deptos">${ic("menu")}<span class="txt">Menu</span></button>
      </div>
    </div></div>
    <nav class="deptos" id="deptos" aria-label="Departamentos">
      <div class="wrap"><ul>${lis}
        <li><a class="saldao" href="lista.html?d=saldao"${pagina === "Saldão" ? ' aria-current="page"' : ""}><svg class="icone" aria-hidden="true"><use href="#ic-etiqueta"/></svg>Saldão</a></li>
        <li class="so-gaveta"><a href="conta.html">${ic("usuario")}<span data-conta>Entrar</span></a></li>
        <li class="so-gaveta"><a href="lista.html?favoritos=1">${ic("coracao")}Favoritos</a></li>
      </ul></div>
    </nav>
  </header></div>`;
}

/* na hora de fechar a compra o topo fica só com o essencial */
function cabecalhoSimples() {
  return `<header class="topo-simples"><div class="wrap">
    <a class="logo" href="index.html" aria-label="eCraft, página inicial"><img src="assets/logo.png" alt="eCraft — Stencils e Pintura"></a>
    <span class="segura">${ic("escudo")} Compra segura</span>
    <button class="zoom-link" id="btn-zoom" type="button" aria-label="Aumentar o tamanho das letras"><b aria-hidden="true">A+</b> Aumentar letra</button>
  </div></header>`;
}

function rodape() {
  return `
  <footer class="rodape">
    <div class="wrap">
      <div>
        <a class="logo" href="index.html"><img src="assets/logo.png" alt="eCraft — Stencils e Pintura"></a>
        <p>Stencils feitos por nós e tudo para o seu artesanato: canetas de tecido, pincéis e termocolantes.</p>
      </div>
      <div><h4>Departamentos</h4><ul><li><a href="lista.html?d=stencils">Stencils</a></li><li><a href="lista.html?d=canetas">Canetas de tecido</a></li><li><a href="lista.html?d=pinceis">Pincéis</a></li><li><a href="lista.html?d=termocolantes">Termocolantes</a></li><li><a href="lista.html?d=saldao">Saldão</a></li></ul></div>
      <div><h4>Ajuda</h4><ul><li><a href="ajuda.html#comprar">Como comprar</a></li><li><a href="ajuda.html#entregas">Entregas e prazos</a></li><li><a href="ajuda.html#trocas">Trocas e devoluções</a></li><li><a href="ajuda.html#duvidas">Dúvidas frequentes</a></li></ul></div>
      <div><h4>Fale com a gente</h4><ul><li><a href="ajuda.html#contato">WhatsApp: (a definir)</a></li><li><a href="ajuda.html#contato">E-mail: (a definir)</a></li></ul>
        <p style="margin-top:.75rem">Pague com Pix, cartão, boleto ou saldo do Mercado Pago.</p></div>
    </div>
    <div class="wrap base"><span>© 2026 eCraft. Razão social e CNPJ: a definir. · Esboço de interface: produtos, preços e imagens são exemplos.</span><span><a href="ajuda.html#privacidade">Privacidade</a> · <a href="ajuda.html#termos">Termos de uso</a> · <button class="link" type="button" id="recomecar">Recomeçar a demonstração</button></span></div>
  </footer>`;
}

function ajuda() {
  return `
  <button class="ajuda-btn" id="ajuda-btn" type="button" aria-expanded="false" aria-controls="ajuda-painel">${ic("ajuda")}<span class="longo">Precisa de ajuda?</span><span class="curto">Ajuda</span></button>
  <section class="ajuda-painel" id="ajuda-painel" aria-labelledby="ajuda-t" role="dialog" aria-modal="false">
    <h2 id="ajuda-t">Como podemos ajudar?</h2>
    <p>Escolha uma opção:</p>
    <ul>
      <li><a href="ajuda.html#comprar">Como comprar, passo a passo ${ic("seta")}</a></li>
      <li><a href="ajuda.html#pix">Como pagar com Pix ${ic("seta")}</a></li>
      <li><a href="ajuda.html#duvidas">Dúvidas frequentes ${ic("seta")}</a></li>
      <li><a class="zap" href="ajuda.html#contato">${ic("tel")} Falar pelo WhatsApp</a></li>
    </ul>
    <button class="fechar" type="button" id="ajuda-fechar">Fechar</button>
  </section>`;
}

document.addEventListener("DOMContentLoaded", () => {
  const b = document.body;
  b.insertAdjacentHTML("afterbegin", SIMBOLOS);
  document.getElementById("slot-topo")?.insertAdjacentHTML("afterbegin", b.dataset.topo === "simples" ? cabecalhoSimples() : cabecalho(b.dataset.pagina));
  document.getElementById("slot-rodape")?.insertAdjacentHTML("afterbegin", rodape());
  b.insertAdjacentHTML("beforeend", ajuda());

  // texto maior: 3 níveis, lembrado no navegador
  const niveis = [1, 1.15, 1.3];
  let n = Number(localStorage.getItem("ecraft-zoom") || 0);
  const aplica = () => { document.documentElement.style.setProperty("--zoom", niveis[n]); localStorage.setItem("ecraft-zoom", n); };
  aplica();
  document.getElementById("btn-zoom")?.addEventListener("click", () => { n = (n + 1) % niveis.length; aplica(); });

  // menu no celular
  const bm = document.getElementById("btn-menu"), nav = document.getElementById("deptos");
  bm?.addEventListener("click", () => { const a = nav.classList.toggle("aberto"); bm.setAttribute("aria-expanded", a); });

  // topo de vidro: fica fixo e, ao rolar, encolhe para uma linha (departamentos vão para o botão Menu)
  const topo = document.querySelector(".topo");
  if (topo) {
    const mede = () => { if (!topo.classList.contains("rolou")) document.documentElement.style.setProperty("--topo-h", topo.offsetHeight + "px"); };
    const rola = () => {
      const era = topo.classList.contains("rolou"), agora = scrollY > (era ? 120 : 260);
      if (era === agora) return;
      topo.classList.toggle("rolou", agora);
      nav.classList.remove("aberto"); bm.setAttribute("aria-expanded", "false");
    };
    new ResizeObserver(mede).observe(topo);
    addEventListener("scroll", rola, { passive: true });
    mede(); rola();
  }

  // reflexo da foto do banner atrás do topo, para o vidro ter o que mostrar sem cobrir o rosto
  document.querySelectorAll(".hero-foto img").forEach((img) => {
    const r = img.cloneNode(); r.classList.add("reflexo"); r.alt = ""; img.after(r);
  });

  // ajuda
  const ab = document.getElementById("ajuda-btn"), ap = document.getElementById("ajuda-painel");
  const alterna = (v) => { ap.classList.toggle("aberto", v); ab.setAttribute("aria-expanded", v); };
  ab.addEventListener("click", () => alterna(!ap.classList.contains("aberto")));
  document.getElementById("ajuda-fechar").addEventListener("click", () => { alterna(false); ab.focus(); });
  document.addEventListener("keydown", (e) => { if (e.key === "Escape") alterna(false); });


  // carrossel do banner: troca devagar e pausa ao passar o mouse/foco; sem troca automática se o aparelho pede menos movimento
  const car = document.getElementById("carrossel");
  if (car) {
    const slides = [...car.querySelectorAll(".slide")], pontos = [...car.querySelectorAll(".ponto")];
    const caixa = document.getElementById("slides");
    const reduz = matchMedia("(prefers-reduced-motion: reduce)").matches;
    let i = 0, timer = null, pausadoPorMim = reduz, pausadoTemp = false;
    const vai = (n) => {
      i = (n + slides.length) % slides.length;
      slides.forEach((s, k) => s.classList.toggle("ativo", k === i));
      pontos.forEach((p, k) => { p.classList.toggle("ativo", k === i); k === i ? p.setAttribute("aria-current", "true") : p.removeAttribute("aria-current"); });
    };
    const para = () => { clearInterval(timer); timer = null; };
    const toca = () => { para(); if (!pausadoPorMim && !pausadoTemp) timer = setInterval(() => vai(i + 1), 8000); };
    const atualiza = () => { caixa.setAttribute("aria-live", pausadoPorMim ? "polite" : "off"); toca(); };
    document.getElementById("car-prox").addEventListener("click", () => { vai(i + 1); toca(); });
    document.getElementById("car-ant").addEventListener("click", () => { vai(i - 1); toca(); });
    pontos.forEach((p, k) => p.addEventListener("click", () => { vai(k); toca(); }));
    car.addEventListener("mouseenter", () => { pausadoTemp = true; toca(); });
    car.addEventListener("mouseleave", () => { pausadoTemp = false; toca(); });
    car.addEventListener("focusin", () => { pausadoTemp = true; toca(); });
    car.addEventListener("focusout", () => { pausadoTemp = false; toca(); });
    let x0 = null;
    car.addEventListener("touchstart", (e) => { x0 = e.touches[0].clientX; }, { passive: true });
    car.addEventListener("touchend", (e) => { if (x0 === null) return; const dx = e.changedTouches[0].clientX - x0; if (Math.abs(dx) > 50) { vai(i + (dx < 0 ? 1 : -1)); toca(); } x0 = null; });
    atualiza();
  }

  // número do carrinho, nome da conta e favoritos acompanham o que está guardado
  const pinta = () => {
    const e = Loja.ler(), n = Loja.totais(e).n;
    document.querySelectorAll(".acao .num").forEach((x) => { x.textContent = n; x.hidden = !n; });
    document.querySelectorAll("[data-conta]").forEach((x) => { x.textContent = e.conta ? "Minha conta" : "Entrar"; });
  };
  document.addEventListener("loja:mudou", pinta);
  addEventListener("pageshow", (e) => { if (e.persisted) location.reload(); });
  pinta(); pintaFavoritos();
  document.getElementById("recomecar")?.addEventListener("click", () => Loja.recomecar());

  // busca: mais buscados ao tocar, produtos ao digitar
  const form = document.querySelector(".busca"), q = document.getElementById("q"), sug = document.getElementById("sugestoes");
  if (form) {
    q.value = param("q") || "";
    const mostra = () => {
      const t = q.value.trim(), achou = t ? buscaProdutos(t).slice(0, 4) : [];
      sug.innerHTML = t
        ? achou.map((p) => `<a href="produto.html?id=${p.id}"><span class="mini-foto">${foto(p.fotos[0][0])}</span>${p.nome}</a>`).join("") || "<p>Nada com esse nome ainda. Tente outra palavra.</p>"
        : `<p>Mais buscados</p>${MAIS_BUSCADOS.map((m) => `<a href="lista.html?q=${encodeURIComponent(m)}">${ic("lupa")}${m}</a>`).join("")}`;
      sug.hidden = false;
    };
    q.addEventListener("focus", mostra); q.addEventListener("input", mostra);
    form.addEventListener("focusout", (e) => { if (!form.contains(e.relatedTarget)) sug.hidden = true; });
    form.addEventListener("keydown", (e) => { if (e.key === "Escape") { sug.hidden = true; } });
    sug.addEventListener("mousedown", (e) => e.preventDefault()); // o clique não tira o foco antes de abrir o link
    form.addEventListener("submit", (e) => { if (!q.value.trim()) { e.preventDefault(); q.focus(); } });
  }
});
