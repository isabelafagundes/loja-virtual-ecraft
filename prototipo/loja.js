/* eCraft — protótipo: carrinho, favoritos, conta e pedidos guardados só neste navegador. */
const REGRAS = { freteGratis: 100, parcelaMin: 100, parcelas: 3, postagem: 2, pixMin: 30, boletoDias: 3 };
const SITUACOES = ["Aguardando pagamento", "Pagamento confirmado", "Em separação", "Enviado", "Entregue"];

const esc = (t) => String(t ?? "").replace(/[&<>"']/g, (c) => ({ "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c]));
const reais = (v) => "R$ " + v.toFixed(2).replace(".", ",").replace(/\B(?=(\d{3})+(?=,))/g, ".");
const digitos = (t) => String(t ?? "").replace(/\D/g, "");
const semAcento = (t) => String(t).normalize("NFD").replace(/[\u0300-\u036f]/g, "").toLowerCase();
const param = (n) => new URLSearchParams(location.search).get(n);
const produto = (id) => PRODUTOS.find((p) => p.id === id);
const plural = (n, um, varios) => `${n} ${n === 1 ? um : varios}`;

const Loja = {
  chave: "ecraft-demo",
  ler() {
    const vazio = { carrinho: [], cep: "", servico: "economica", favs: [], conta: null, pedidos: [] };
    try { return { ...vazio, ...JSON.parse(localStorage.getItem(this.chave) || "{}") }; } catch { return vazio; }
  },
  muda(fn) {
    const e = this.ler(); fn(e);
    localStorage.setItem(this.chave, JSON.stringify(e));
    document.dispatchEvent(new Event("loja:mudou"));
    return e;
  },
  recomecar() {
    localStorage.removeItem(this.chave);
    ["ecraft-compra", "ecraft-volta"].forEach((k) => sessionStorage.removeItem(k));
    location.href = "index.html";
  },

  /* carrinho com nome, preço e estoque atuais do catálogo */
  itens(e = this.ler()) {
    return e.carrinho.map((c) => {
      const p = produto(c.id), o = p?.op[c.op];
      return o && { ...c, k: `${c.id}|${c.op}`, nome: p.nome, foto: p.fotos[0][0], rotulo: p.rotulo, opcao: o[0], preco: o[1], estoque: o[2] };
    }).filter(Boolean);
  },
  /* devolve quantos realmente entraram, porque o estoque limita */
  adiciona(id, op, q) {
    let entrou = 0;
    this.muda((e) => {
      const max = produto(id).op[op][2];
      let it = e.carrinho.find((c) => c.id === id && c.op === op);
      if (!it) e.carrinho.push(it = { id, op, q: 0 });
      entrou = Math.min(q, max - it.q); it.q += entrou;
    });
    return entrou;
  },

  /* frete de exemplo, por região do CEP. O prazo já soma a postagem. */
  fretes(cep, subtotal) {
    if (digitos(cep).length !== 8) return null;
    const r = +digitos(cep)[0];
    const [v1, a1, b1, v2, a2, b2] = r <= 1 ? [14.9, 3, 5, 22.9, 1, 2] : [2, 3, 4, 8, 9].includes(r) ? [18.9, 4, 6, 29.9, 2, 3] : [24.9, 7, 10, 44.9, 3, 5];
    const p = REGRAS.postagem, gratis = subtotal >= REGRAS.freteGratis;
    return [
      { id: "economica", nome: "Entrega econômica", valor: gratis ? 0 : v1, prazo: `${a1 + p} a ${b1 + p} dias úteis` },
      { id: "rapida", nome: "Entrega rápida (SEDEX)", valor: v2, prazo: `${a2 + p} a ${b2 + p} dias úteis` },
    ];
  },
  totais(e = this.ler()) {
    const itens = this.itens(e), subtotal = itens.reduce((s, i) => s + i.preco * i.q, 0);
    const opcoes = this.fretes(e.cep, subtotal), frete = opcoes?.find((f) => f.id === e.servico) || opcoes?.[0] || null;
    return { itens, n: itens.reduce((s, i) => s + i.q, 0), subtotal, opcoes, frete, total: subtotal + (frete?.valor || 0), falta: Math.max(0, REGRAS.freteGratis - subtotal) };
  },
};

const valorFrete = (f) => (f.valor ? reais(f.valor) : "Grátis");
const parcela = (v) => (v >= REGRAS.parcelaMin ? `ou <b>${REGRAS.parcelas}x de ${reais(v / REGRAS.parcelas)} sem juros</b>` : "");
const foto = (nome, alt = "") => `<img src="assets/${nome}.webp" alt="${esc(alt)}" width="640" height="640">`;

function cartao(p) {
  const selo = p.saldao ? '<span class="selo selo--saldao">Saldão</span>' : p.novo ? '<span class="selo">Novo</span>' : "";
  const preco = p.op[p.padrao][1];
  return `<article class="produto">
    <div class="foto foto--img">${selo}${foto(...p.fotos[0])}</div>
    <button class="fav" type="button" data-fav="${p.id}">${ic("coracao")}<span>Favoritar</span></button>
    <div class="info"><h3><a href="produto.html?id=${p.id}">${p.titulo}</a></h3><p class="preco">${reais(preco)}</p>${parcela(preco) && `<p class="parcela">${parcela(preco)}</p>`}</div>
    <span class="ver-opcoes">Ver opções ${ic("seta")}</span>
  </article>`;
}

function barraFrete(falta) {
  const pct = Math.round(100 - falta / REGRAS.freteGratis * 100);
  return `<div class="falta${falta ? "" : " falta--ok"}">
    <p>${falta ? `Faltam <strong>${reais(falta)}</strong> para o <strong>frete grátis</strong>.` : "<strong>Você ganhou frete grátis</strong> na entrega econômica."}</p>
    <div class="trilho" role="img" aria-label="${pct}% do caminho para o frete grátis"><i style="width:${pct}%"></i></div>
  </div>`;
}

const linhasTotal = (subtotal, frete, total) => `<dl class="contas">
  <div><dt>Produtos</dt><dd>${reais(subtotal)}</dd></div>
  <div><dt>Entrega</dt><dd>${frete ? valorFrete(frete) : "Informe o CEP"}</dd></div>
  <div class="contas-total"><dt>${frete ? "Total" : "Total sem a entrega"}</dt><dd>${reais(total)}</dd></div>
</dl>${parcela(total) && `<p class="parcela">${parcela(total)} no cartão</p>`}`;

const listaItens = (itens) => `<ul class="mini-itens">${itens.map((i) => `<li><span class="mini-foto">${foto(i.foto)}</span><span><strong>${i.nome}</strong><span>${i.rotulo}: ${i.opcao} · ${plural(i.q, "unidade", "unidades")}</span></span><b>${reais(i.preco * i.q)}</b></li>`).join("")}</ul>`;

/* favoritos: só para quem entrou na conta (RF-33) */
function pintaFavoritos() {
  const { favs } = Loja.ler();
  document.querySelectorAll("[data-fav]").forEach((b) => {
    const on = favs.includes(b.dataset.fav), t = on ? "Favoritado" : "Favoritar";
    b.setAttribute("aria-pressed", on);
    b.setAttribute("aria-label", `${t}: ${produto(b.dataset.fav).nome}`);
    const s = b.querySelector("span"); if (s) s.textContent = t;
  });
}
document.addEventListener("click", (ev) => {
  const b = ev.target.closest("[data-fav]"); if (!b) return;
  const id = b.dataset.fav;
  if (!Loja.ler().conta) {
    sessionStorage.setItem("ecraft-volta", JSON.stringify({ url: location.href, fav: id }));
    location.href = "conta.html"; return;
  }
  Loja.muda((e) => { e.favs = e.favs.includes(id) ? e.favs.filter((x) => x !== id) : [...e.favs, id]; });
});
document.addEventListener("loja:mudou", pintaFavoritos);

function buscaProdutos(t) {
  const palavras = semAcento(t).split(/\s+/).filter((p) => !["para", "com", "por", "dos", "das"].includes(p) && (p.length > 2 || /\d/.test(p))).map((p) => p.replace(/(eis|s)$/, ""));
  if (!palavras.length) return [];
  return PRODUTOS.filter((p) => {
    const alvo = semAcento([p.nome, p.titulo, p.cod, DEPTOS[p.d].nome, ...(p.s || []).map((x) => DEPTOS[p.d].subs[x]), p.saldao ? "saldao" : "", p.fotos[0][1], ...p.op.map((o) => o[0])].join(" "));
    return palavras.every((w) => alvo.includes(w));
  });
}
