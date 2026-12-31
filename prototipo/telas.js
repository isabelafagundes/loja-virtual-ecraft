/* eCraft — telas do protótipo. Cada página tem data-tela no <body> e é montada aqui. */
document.addEventListener("DOMContentLoaded", () => {
  const main = document.getElementById("conteudo");
  const $ = (s, r = main) => r.querySelector(s), $$ = (s, r = main) => [...r.querySelectorAll(s)];
  const titulo = (t) => { document.title = `${t} — eCraft (protótipo)`; };
  const migalhas = (...c) => `<nav class="migalhas" aria-label="Onde você está"><ol><li><a href="index.html">Início</a></li>${c.map(([t, h]) => (h ? `<li><a href="${h}">${t}</a></li>` : `<li aria-current="page">${t}</li>`)).join("")}</ol></nav>`;
  const marcaDepto = (d) => {
    document.querySelectorAll(`.deptos a[href="lista.html?d=${d}"]`).forEach((a) => a.setAttribute("aria-current", "page"));
  };
  const flor = '<svg class="vazio-flor" aria-hidden="true"><use href="#flor"/></svg>';
  const carrinhoVazio = '<img class="vazio-desenho" src="assets/carrinho-vazio.webp" alt="" width="480" height="462">';
  const favoritosVazio = '<img class="vazio-desenho" src="assets/favoritos-vazio.webp" alt="" width="450" height="480">';
  const vazio = (t, p, acao, img = flor) => `<div class="vazio">${img}<h2>${t}</h2><p>${p}</p>${acao}</div>`;
  const demo = (t, botoes) => `<aside class="demo" aria-label="Controles da demonstração"><p><strong>Só na demonstração.</strong> ${t}</p><div>${botoes}</div></aside>`;
  const vaiParaTopo = () => { scrollTo({ top: 0, behavior: "instant" }); const h = $("h1"); if (h) { h.tabIndex = -1; h.focus({ preventScroll: true }); } };

  /* ---------- formulários ---------- */
  const campo = (id, rotulo, o = {}) => `<div class="campo ${o.cls || ""}">
    <label for="${id}">${rotulo}${o.opcional ? " <span>(se tiver)</span>" : ""}</label>
    ${o.dica ? `<p class="campo-dica" id="${id}-dica">${o.dica}</p>` : ""}
    <input id="${id}" name="${id}" type="${o.tipo || "text"}" value="${esc(o.valor)}" ${o.modo ? `inputmode="${o.modo}"` : ""} ${o.auto ? `autocomplete="${o.auto}"` : ""} ${o.max ? `maxlength="${o.max}"` : ""} aria-describedby="${o.dica ? id + "-dica " : ""}${id}-erro">
    <p class="campo-erro" id="${id}-erro" hidden></p></div>`;
  const erro = (id, msg) => {
    const i = document.getElementById(id), p = document.getElementById(id + "-erro");
    i.toggleAttribute("aria-invalid", !!msg); if (msg) i.setAttribute("aria-invalid", "true");
    p.hidden = !msg; p.innerHTML = msg ? `${ic("alerta")}<span>${msg}</span>` : "";
  };
  /* regras: { id: valor => mensagem de erro ou "" } */
  const confere = (form, regras) => {
    let primeiro = null;
    for (const [id, fn] of Object.entries(regras)) { const m = fn(form.elements[id].value.trim()); erro(id, m); if (m && !primeiro) primeiro = form.elements[id]; }
    primeiro?.focus(); return !primeiro;
  };
  const mascaras = {
    cep: (d) => d.slice(0, 8).replace(/^(\d{5})(\d)/, "$1-$2"),
    cpf: (d) => d.slice(0, 11).replace(/^(\d{3})(\d)/, "$1.$2").replace(/\.(\d{3})(\d)/, ".$1.$2").replace(/\.(\d{3})(\d)/, ".$1-$2"),
    tel: (d) => d.slice(0, 11).replace(/^(\d{2})(\d)/, "($1) $2").replace(/(\d{4,5})(\d{4})$/, "$1-$2"),
  };
  const mascara = (el, tipo) => el.addEventListener("input", () => { if (el.selectionStart === el.value.length) el.value = mascaras[tipo](digitos(el.value)); });
  const cpfVale = (v) => {
    const d = digitos(v); if (d.length !== 11 || /^(\d)\1+$/.test(d)) return false;
    const dv = (n) => { let s = 0; for (let i = 0; i < n; i++) s += +d[i] * (n + 1 - i); return (s * 10) % 11 % 10; };
    return dv(9) === +d[9] && dv(10) === +d[10];
  };
  const emailVale = (v) => /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(v);
  const ERRO_CEP = "Confira o CEP: ele tem 8 números.";
  const precisa = (m) => (v) => (v ? "" : m);

  const telaLarga = matchMedia("(min-width: 56.0625rem)");

  const telas = {
    /* ---------- departamento, busca, novidades, Saldão e favoritos ---------- */
    lista() {
      const d = param("d"), q = (param("q") || "").trim(), depto = DEPTOS[d], sub = depto?.subs?.[param("s")] ? param("s") : "";
      const ehFav = !!param("favoritos"), e = Loja.ler();
      let base = PRODUTOS, t = "Todos os produtos", frase = "Stencils feitos por nós e tudo para o seu artesanato.";
      if (depto) { base = base.filter((p) => p.d === d); t = depto.nome; frase = depto.frase; if (sub) { base = base.filter((p) => p.s?.includes(sub)); t = `${depto.nome}: ${depto.subs[sub]}`; frase = ""; } }
      else if (d === "saldao") { base = base.filter((p) => p.saldao); t = "Saldão"; frase = "Últimas peças, sempre com preço baixo."; }
      else if (q) { base = buscaProdutos(q); t = `Resultados para “${esc(q)}”`; frase = ""; }
      else if (param("novidades")) { base = base.filter((p) => p.novo); t = "Novidades"; frase = "Chegaram há pouco na loja."; }
      else if (ehFav) { base = base.filter((p) => e.favs.includes(p.id)); t = "Seus favoritos"; frase = ""; }
      titulo(t.replace(/&\w+;|&#39;/g, "")); if (d) marcaDepto(d);

      if (!base.length) {
        const [a, b, c] = ehFav
          ? (e.conta ? ["Você ainda não tem favoritos", "Toque no coração de um produto para guardar aqui.", '<a class="btn btn--grande" href="lista.html">Ver produtos</a>']
            : ["Entre para ver seus favoritos", "Com a sua conta, você guarda os produtos de que gostou.", '<a class="btn btn--grande" href="conta.html">Entrar</a>'])
          : [`Não achamos nada para “${esc(q)}”`, "Confira se a palavra está certa ou escolha um departamento.", `<div class="atalhos">${Object.entries(DEPTOS).map(([k, x]) => `<a class="btn btn--sec" href="lista.html?d=${k}">${x.nome}</a>`).join("")}</div>`];
        main.innerHTML = migalhas([t]) + `<h1 class="so-leitor">${t}</h1>` + vazio(a, b, c, ehFav ? favoritosVazio : flor); return;
      }
      // departamentos ficam só no topo; a lateral filtra dentro do que está aberto
      const faixas = { "": "Todos", "0-20": "Até R$ 20", "20-50": "De R$ 20 a R$ 50", "50-9999": "Acima de R$ 50" };
      const ordens = { "": "Mais relevantes", menor: "Menor preço", maior: "Maior preço", novo: "Novidades primeiro" };
      let faixa = param("preco") in faixas ? param("preco") : "";
      const tipo = (k, nome) => { const n = PRODUTOS.filter((p) => p.d === d && (!k || p.s?.includes(k))).length; return `<li><a href="lista.html?d=${d}${k && `&s=${k}`}" data-tipo="${k}" ${sub === k ? 'aria-current="page"' : ""}><span>${nome}</span><small aria-label="${plural(n, "produto", "produtos")}">${n}</small></a></li>`; };
      const lateral = `<details class="lateral" ${telaLarga.matches ? "open" : ""}><summary><span>Filtrar e ordenar</span><b id="filtro-atual"></b></summary><div class="filtros">
        <div class="ordem"><label for="ordem">Ordenar por</label><select id="ordem">${Object.entries(ordens).map(([k, n]) => `<option value="${k}">${n}</option>`).join("")}</select></div>
        ${depto?.subs ? `<nav aria-labelledby="f-tipo"><h2 id="f-tipo">Tipo</h2><ul>${tipo("", "Todos")}${Object.entries(depto.subs).map(([k, n]) => tipo(k, n)).join("")}</ul></nav>` : ""}
        <div role="group" aria-labelledby="f-preco"><h2 id="f-preco">Preço</h2><ul>${Object.entries(faixas).map(([k, n]) => `<li><button type="button" data-faixa="${k}">${n}</button></li>`).join("")}</ul></div></div></details>`;
      main.innerHTML = `${migalhas(...(sub ? [[depto.nome, `lista.html?d=${d}`], [depto.subs[sub]]] : [[t]]))}
        <div class="lista-corpo">${lateral}<div>
          <header class="lista-topo"><h1>${sub ? depto.subs[sub] : t}</h1>${sub ? `<p>Em ${depto.nome}</p>` : frase ? `<p>${frase}</p>` : ""}</header>
          <p class="lista-n" id="lista-n" role="status"></p>
          <div id="grade"></div></div></div>`;
      telaLarga.addEventListener("change", () => { $(".lateral").open = telaLarga.matches; });
      const preco = (p) => p.op[p.padrao][1];
      const mostra = () => {
        const [a, b] = faixa ? faixa.split("-").map(Number) : [0, Infinity], o = $("#ordem").value;
        const l = base.filter((p) => preco(p) >= a && preco(p) < b);
        if (o === "menor") l.sort((x, y) => preco(x) - preco(y));
        if (o === "maior") l.sort((x, y) => preco(y) - preco(x));
        if (o === "novo") l.sort((x, y) => !!y.novo - !!x.novo);
        $("#lista-n").textContent = plural(l.length, "produto", "produtos");
        $("#grade").innerHTML = l.length ? `<div class="produtos-grade">${l.map(cartao).join("")}</div>`
          : vazio("Nenhum produto nessa faixa de preço", "Tente outra faixa ou veja todos.", '<button class="btn" type="button" id="limpar">Ver todos os preços</button>');
        $("#limpar")?.addEventListener("click", () => escolhe(""));
        pintaFavoritos();
      };
      const escolhe = (v) => {
        faixa = v;
        $$("[data-faixa]").forEach((b) => b.setAttribute("aria-pressed", b.dataset.faixa === v));
        $("#filtro-atual").textContent = [sub && depto.subs[sub], v && faixas[v]].filter(Boolean).join(", ") || "Todos";
        // preço e ordem escolhidos continuam valendo ao trocar de tipo ou voltar de um produto
        const comFiltros = (u) => { const x = new URL(u, location.href); Object.entries({ preco: v, ordem: $("#ordem").value }).forEach(([k, y]) => (y ? x.searchParams.set(k, y) : x.searchParams.delete(k))); return x.href; };
        $$("[data-tipo]").forEach((a) => { a.href = comFiltros(a.href); });
        history.replaceState(null, "", comFiltros(location.href));
        mostra();
      };
      $$("[data-faixa]").forEach((b) => b.addEventListener("click", () => { escolhe(b.dataset.faixa); if (!telaLarga.matches) $(".lateral").open = false; }));
      $("#ordem").value = param("ordem") in ordens ? param("ordem") : "";
      $("#ordem").addEventListener("change", () => { escolhe(faixa); if (!telaLarga.matches) $(".lateral").open = false; });
      escolhe(faixa);
    },

    /* ---------- produto ---------- */
    produto() {
      const p = produto(param("id") || "flores-do-campo");
      if (!p) { main.innerHTML = vazio("Não achamos esse produto", "Ele pode ter saído da loja.", '<a class="btn btn--grande" href="lista.html">Ver produtos</a>'); return; }
      titulo(p.nome); marcaDepto(p.d);
      let op = p.padrao, q = 1;
      const outros = [...PRODUTOS.filter((x) => x.d !== p.d && x.vendido), ...PRODUTOS.filter((x) => x.d === p.d), ...PRODUTOS].filter((x, i, l) => x.id !== p.id && l.indexOf(x) === i).slice(0, 4);
      main.innerHTML = `${migalhas([DEPTOS[p.d].nome, `lista.html?d=${p.d}`], [p.nome])}
        <div class="pagina-produto">
          <div class="galeria">
            <div class="foto foto--img principal">${p.saldao ? '<span class="selo selo--saldao">Saldão</span>' : p.novo ? '<span class="selo">Novo</span>' : ""}${foto(...p.fotos[0])}</div>
            ${p.fotos.length > 1 ? `<div class="miniaturas" role="group" aria-label="Fotos do produto">${p.fotos.map(([f, a], i) => `<button type="button" ${i ? "" : 'aria-current="true"'} aria-label="Foto ${i + 1}: ${a}">${foto(f)}</button>`).join("")}</div>` : ""}
          </div>
          <div class="info-produto">
            <p class="cod">Código ${p.cod}${p.d === "stencils" ? " · Feito pela eCraft" : ""}</p>
            <h1>${p.nome}</h1>
            <p class="preco" id="preco"></p><p class="parcela" id="parcela"></p>
            <p class="pagto">O mesmo preço no Pix, no cartão e no boleto.</p>
            <div class="grupo"><p class="titulo">${p.rotulo}: <span id="escolhida"></span></p>
              <div class="opcoes" role="group" aria-label="Escolha: ${p.rotulo}">${p.op.map(([n, , est], i) => `<button class="opcao" type="button" data-op="${i}" ${est ? "" : `disabled aria-label="${n}, indisponível"`}>${n}${est ? "" : "<small>Indisponível</small>"}</button>`).join("")}</div></div>
            <div class="grupo"><p class="titulo">Quantidade</p>
              <div class="qtd" role="group" aria-label="Quantidade"><button type="button" id="menos" aria-label="Diminuir quantidade">−</button><output id="qtd" aria-live="polite">1</output><button type="button" id="mais" aria-label="Aumentar quantidade">+</button></div>
              <p class="estoque" id="estoque"></p></div>
            <button class="btn btn--grande btn--cheio add" type="button" id="add"></button>
            <div role="status" id="aviso"></div>
            <div class="fav-linha"><button class="btn btn--sec fav" type="button" data-fav="${p.id}">${ic("coracao")}<span>Favoritar</span></button></div>
            <section class="frete" aria-labelledby="frete-t">
              <h2 id="frete-t">${ic("caminhao")} Calcule o frete e o prazo</h2>
              <form id="form-frete" novalidate><label class="so-leitor" for="cep">CEP</label><input id="cep" inputmode="numeric" placeholder="Digite seu CEP" maxlength="9" autocomplete="postal-code" value="${esc(Loja.ler().cep)}" aria-describedby="res-frete"><button class="btn" type="submit">Calcular</button></form>
              <div id="res-frete" role="status"></div><div id="falta"></div>
              <p class="dica">Postamos em até ${REGRAS.postagem} dias úteis. O prazo mostrado já conta isso.</p>
            </section>
          </div>
        </div>
        <div class="detalhes">
          <section><h2>Sobre este produto</h2>${p.texto.map((x) => `<p>${x}</p>`).join("")}</section>
          <section><h2>Medidas e detalhes</h2><dl class="medidas" id="medidas"></dl></section>
        </div>
        <section class="combina"><div class="secao-topo"><h2>Combine com</h2></div><div class="produtos-grade">${outros.map(cartao).join("")}</div></section>
        <div class="compra-fixa" id="fixa" hidden><p><b></b><span></span></p><button class="btn add" type="button">Adicionar</button></div>`;

      const rotuloAdd = `${ic("carrinho")} Adicionar ao carrinho`;
      const mostraFrete = (cepRuim) => {
        const cart = Loja.totais(), soma = cart.subtotal + p.op[op][1] * q, cep = Loja.ler().cep, fr = Loja.fretes(cep, soma);
        $("#res-frete").innerHTML = cepRuim ? `<p class="campo-erro">${ic("alerta")}<span>${ERRO_CEP}</span></p>`
          : fr ? `<ul class="fretes">${fr.map((f) => `<li><span><strong>${f.nome}</strong>Chega em ${f.prazo}</span><b class="${f.valor ? "" : "gratis"}">${valorFrete(f)}</b></li>`).join("")}</ul>` : "";
        $("#falta").innerHTML = barraFrete(Math.max(0, REGRAS.freteGratis - soma)) + (cart.n ? '<p class="dica">Contando o que já está no seu carrinho.</p>' : "");
      };
      const mostra = () => {
        const [n, v, est] = p.op[op];
        $("#preco").textContent = reais(v); $("#parcela").innerHTML = parcela(v); $("#escolhida").textContent = n;
        $$("[data-op]").forEach((b) => b.setAttribute("aria-pressed", +b.dataset.op === op));
        $("#qtd").textContent = q; $("#menos").disabled = q <= 1; $("#mais").disabled = q >= est;
        $("#estoque").textContent = est <= 5 ? `Só ${plural(est, "unidade", "unidades")} em estoque.` : "";
        $("#add").innerHTML = rotuloAdd;
        $("#medidas").innerHTML = [[p.rotulo, n], ...p.ficha].map(([a, b]) => `<dt>${a}</dt><dd>${b}</dd>`).join("");
        $("#fixa b").textContent = reais(v); $("#fixa span").textContent = n;
        mostraFrete();
      };
      $$("[data-op]").forEach((b) => b.addEventListener("click", () => { op = +b.dataset.op; q = 1; $("#aviso").innerHTML = ""; mostra(); }));
      $("#menos").addEventListener("click", () => { q--; mostra(); });
      $("#mais").addEventListener("click", () => { q++; mostra(); });
      $$(".add").forEach((b) => b.addEventListener("click", () => {
        const n = Loja.adiciona(p.id, op, q), pediu = q; q = 1; mostra();
        const msg = n === pediu ? "<strong>Pronto!</strong> Está no seu carrinho." : n ? `<strong>Só temos mais ${n}.</strong> Colocamos ${n === 1 ? "essa unidade" : "essas unidades"} no seu carrinho.` : "Você já colocou no carrinho todas as unidades que temos.";
        $("#aviso").innerHTML = `<div class="aviso-add${n === pediu ? "" : " aviso-add--atencao"}"><p>${msg}</p><div><a class="btn" href="carrinho.html">Ver carrinho</a><a class="btn btn--sec" href="lista.html?d=${p.d}">Continuar comprando</a></div></div>`;
        if (n) $("#add").innerHTML = "✓ Adicionado ao carrinho";
        $("#aviso").scrollIntoView({ block: "nearest" });
      }));
      mascara($("#cep"), "cep");
      $("#form-frete").addEventListener("submit", (ev) => {
        ev.preventDefault(); const v = $("#cep").value, ok = digitos(v).length === 8;
        if (ok) Loja.muda((e) => { e.cep = mascaras.cep(digitos(v)); }); mostraFrete(!ok); if (!ok) $("#cep").focus();
      });
      $$(".miniaturas button").forEach((m, i) => m.addEventListener("click", () => {
        $$(".miniaturas button").forEach((x) => x.removeAttribute("aria-current")); m.setAttribute("aria-current", "true");
        const img = $(".principal img"); img.src = `assets/${p.fotos[i][0]}.webp`; img.alt = p.fotos[i][1];
      }));
      const fixa = () => { const some = $("#add").getBoundingClientRect().bottom > 0; $("#fixa").hidden = some; document.body.classList.toggle("tem-fixa", !some); };
      addEventListener("scroll", fixa, { passive: true }); fixa();
      mostra();
    },

    /* ---------- carrinho ---------- */
    carrinho() {
      titulo("Seu carrinho");
      let removido = null, cepRuim = false;
      const mostra = (foco) => {
        const e = Loja.ler(), t = Loja.totais(e);
        const desfaz = removido ? `<div class="desfazer" role="status"><span>Item removido: ${removido.nome}.</span><button class="btn btn--sec" type="button" id="desfazer">Desfazer</button></div>` : "";
        if (!t.n) {
          main.innerHTML = `${migalhas(["Carrinho"])}<h1 class="so-leitor">Carrinho</h1>${desfaz}${vazio("Seu carrinho está vazio", "Que tal começar pelos nossos stencils?", '<a class="btn btn--grande" href="lista.html">Ver produtos</a>', carrinhoVazio)}`;
        } else {
          main.innerHTML = `${migalhas(["Carrinho"])}<h1 class="titulo-tela">Seu carrinho</h1>${desfaz}
          <div class="duas">
            <ul class="itens">${t.itens.map((i) => `<li class="item">
              <a class="item-foto" href="produto.html?id=${i.id}" tabindex="-1" aria-hidden="true">${foto(i.foto)}</a>
              <div class="item-nome"><a href="produto.html?id=${i.id}">${i.nome}</a><p>${i.rotulo}: ${i.opcao}</p><p>${reais(i.preco)} cada</p></div>
              <div class="item-acoes"><div class="qtd" role="group" aria-label="Quantidade de ${i.nome}"><button type="button" data-k="${i.k}" data-v="-1" aria-label="Diminuir" ${i.q <= 1 ? "disabled" : ""}>−</button><output>${i.q}</output><button type="button" data-k="${i.k}" data-v="1" aria-label="Aumentar" ${i.q >= i.estoque ? "disabled" : ""}>+</button></div>
                <button class="link" type="button" data-tira="${i.k}" aria-label="Remover ${i.nome}">Remover</button>${i.q >= i.estoque ? '<p class="estoque">É tudo o que temos em estoque.</p>' : ""}</div>
              <p class="item-preco">${reais(i.preco * i.q)}</p></li>`).join("")}</ul>
            <aside class="resumo" aria-labelledby="res-t"><h2 id="res-t">Resumo</h2>
              ${barraFrete(t.falta)}
              <form id="form-cep" novalidate><label for="cep">CEP para calcular a entrega</label><div><input id="cep" inputmode="numeric" maxlength="9" placeholder="00000-000" autocomplete="postal-code" value="${esc(e.cep)}" aria-describedby="cep-erro" ${cepRuim ? 'aria-invalid="true"' : ""}><button class="btn btn--sec" type="submit">Calcular</button></div>
              <p class="campo-erro" id="cep-erro" role="status">${cepRuim ? `${ic("alerta")}<span>${ERRO_CEP}</span>` : ""}</p></form>
              ${t.opcoes ? escolhaFrete(t) : ""}
              ${linhasTotal(t.subtotal, t.frete, t.total)}
              <a class="btn btn--grande btn--cheio" href="compra.html">Continuar a compra</a>
              <a class="link" href="lista.html">Escolher mais produtos</a>
            </aside>
          </div>`;
          mascara($("#cep"), "cep");
          $("#form-cep").addEventListener("submit", (ev) => {
            ev.preventDefault(); const v = $("#cep").value; cepRuim = digitos(v).length !== 8;
            if (!cepRuim) Loja.muda((x) => { x.cep = mascaras.cep(digitos(v)); }); mostra("#cep");
          });
          ouveFrete(() => mostra("[name=servico]:checked"));
          $$("[data-v]").forEach((b) => b.addEventListener("click", () => {
            const [id, op] = b.dataset.k.split("|"); removido = null;
            Loja.muda((x) => { x.carrinho.find((c) => c.id === id && c.op === +op).q += +b.dataset.v; });
            mostra(`[data-k="${b.dataset.k}"][data-v="${b.dataset.v}"]:not(:disabled), [data-k="${b.dataset.k}"]:not(:disabled)`);
          }));
          $$("[data-tira]").forEach((b) => b.addEventListener("click", () => {
            const [id, op] = b.dataset.tira.split("|");
            Loja.muda((x) => { const n = x.carrinho.findIndex((c) => c.id === id && c.op === +op); removido = { ...x.carrinho[n], n, nome: produto(id).nome }; x.carrinho.splice(n, 1); });
            mostra("#desfazer");
          }));
        }
        $("#desfazer")?.addEventListener("click", () => { const { id, op, q, n } = removido; removido = null; Loja.muda((x) => x.carrinho.splice(n, 0, { id, op, q })); mostra(`[data-tira="${id}|${op}"]`); });
        if (foco) $(foco)?.focus();
      };
      mostra();
    },

    /* ---------- finalizar: dados, entrega e revisão ---------- */
    compra() {
      const CH = "ecraft-compra", passos = ["dados", "entrega", "revisao"], nomes = ["Seus dados", "Entrega", "Revisão"];
      let c = {}; try { c = JSON.parse(sessionStorage.getItem(CH) || "{}"); } catch { /* começa do zero */ }
      const guarda = (x) => { c = { ...c, ...x }; sessionStorage.setItem(CH, JSON.stringify(c)); };
      const grande = matchMedia("(min-width: 60rem)");
      const mostra = () => {
        const e = Loja.ler(), t = Loja.totais(e);
        if (!t.n) { titulo("Finalizar a compra"); main.innerHTML = `<h1 class="so-leitor">Finalizar a compra</h1>${vazio("Seu carrinho está vazio", "Escolha um produto para continuar.", '<a class="btn btn--grande" href="lista.html">Ver produtos</a>', carrinhoVazio)}`; return; }
        let n = Math.max(0, passos.indexOf(location.hash.slice(1)));
        if (n > 0 && !c.cpf) n = 0; if (n > 1 && !(c.rua && t.frete)) n = 1;
        titulo(`${nomes[n]}, passo ${n + 1} de 3`);
        main.innerHTML = `<div class="compra-topo"><a class="link" href="${n ? "#" + passos[n - 1] : "carrinho.html"}">‹ ${n ? "Voltar para " + nomes[n - 1].toLowerCase() : "Voltar ao carrinho"}</a>
          <ol class="etapas" aria-label="Passos da compra">${nomes.map((x, i) => `<li class="${i < n ? "feita" : i === n ? "atual" : ""}" ${i === n ? 'aria-current="step"' : ""}><b>${i < n ? "✓" : i + 1}</b><span>${x}</span></li>`).join("")}</ol></div>
          <div class="${n === 2 ? "uma" : "duas duas--compra"}"><section class="cartao-form" id="passo"></section>
          ${n === 2 ? "" : `<details class="resumo" id="resumo" ${grande.matches ? "open" : ""}><summary><span>Resumo do pedido<small></small></span><b>${reais(t.total)}</b></summary>${listaItens(t.itens)}${linhasTotal(t.subtotal, t.frete, t.total)}<a class="link" href="carrinho.html">Mudar os produtos</a></details>`}</div>`;
        [passoDados, passoEntrega, passoRevisao][n]($("#passo"), e, t);
        vaiParaTopo();
      };
      const cab = (n, t, p) => `<p class="passo-n">Passo ${n} de 3</p><h1>${t}</h1><p class="passo-p">${p}</p>`;

      const passoDados = (el, e) => {
        el.innerHTML = `${cab(1, "Seus dados", e.conta ? "Confira se está tudo certo." : "Você não precisa criar conta para comprar.")}
          ${demo("Preencha com uma pessoa inventada, para não digitar dados de verdade.", '<button class="btn btn--sec" type="button" id="exemplo">Preencher com exemplo</button>')}
          <form novalidate class="form">
            ${campo("nome", "Nome completo", { auto: "name", valor: c.nome || e.conta?.nome })}
            ${campo("email", "E-mail", { tipo: "email", auto: "email", valor: c.email || e.conta?.email, dica: "Vamos mandar as novidades do pedido para ele." })}
            ${campo("tel", "Celular com DDD", { tipo: "tel", auto: "tel-national", valor: c.tel, max: 15, cls: "meio" })}
            ${campo("cpf", "CPF", { modo: "numeric", valor: c.cpf, max: 14, cls: "meio" })}
            <p class="campo-dica">Pedimos o CPF porque a transportadora precisa dele para entregar.</p>
            <button class="btn btn--grande btn--cheio" type="submit">Continuar para a entrega</button></form>`;
        const f = $("form", el); mascara(f.tel, "tel"); mascara(f.cpf, "cpf");
        $("#exemplo").addEventListener("click", () => { Object.assign(f.nome, { value: "Maria Aparecida Exemplo" }); f.email.value = "maria@exemplo.com"; f.tel.value = "(11) 90000-0000"; f.cpf.value = "123.456.789-09"; ["nome", "email", "tel", "cpf"].forEach((x) => erro(x, "")); });
        f.addEventListener("submit", (ev) => {
          ev.preventDefault();
          if (!confere(f, { nome: (v) => (v.split(/\s+/).length > 1 ? "" : "Escreva seu nome e sobrenome."), email: (v) => (emailVale(v) ? "" : "Confira o e-mail. Exemplo: nome@email.com"), tel: (v) => (digitos(v).length >= 10 ? "" : "Escreva o celular com o DDD."), cpf: (v) => (cpfVale(v) ? "" : "Confira o CPF: algum número parece errado.") })) return;
          guarda({ nome: f.nome.value.trim(), email: f.email.value.trim(), tel: f.tel.value, cpf: f.cpf.value });
          location.hash = "entrega";
        });
      };

      const passoEntrega = (el, e, t) => {
        el.innerHTML = `${cab(2, "Onde vamos entregar?", "Digite o CEP e a gente completa a rua para você.")}
          <form novalidate class="form">
            ${campo("cep", "CEP", { modo: "numeric", auto: "postal-code", valor: e.cep, max: 9, cls: "meio" })}<p class="campo-dica cep-situacao" id="cep-sit" role="status"></p>
            ${campo("rua", "Rua", { auto: "address-line1", valor: c.rua })}
            ${campo("numero", "Número", { valor: c.numero, cls: "terco", max: 10 })}
            ${campo("compl", "Complemento", { valor: c.compl, opcional: true, cls: "resto" })}
            ${campo("bairro", "Bairro", { valor: c.bairro })}
            ${campo("cidade", "Cidade", { auto: "address-level2", valor: c.cidade, cls: "resto" })}
            ${campo("uf", "Estado", { auto: "address-level1", valor: c.uf, max: 2, cls: "terco" })}
            <div id="fretes" class="cheio"></div>
            <button class="btn btn--grande btn--cheio" type="submit">Continuar para a revisão</button></form>`;
        const f = $("form", el), sit = $("#cep-sit");
        const pintaResumo = () => { const x = Loja.totais(); $("#resumo summary b").textContent = reais(x.total); $("#resumo .contas").outerHTML = linhasTotal(x.subtotal, x.frete, x.total).split("</dl>")[0] + "</dl>"; };
        const pintaFretes = () => { const x = Loja.totais(); $("#fretes").innerHTML = x.opcoes ? escolhaFrete(x) : ""; ouveFrete(pintaResumo); pintaResumo(); };
        let pedido = 0;
        const buscaCep = async () => {
          const d = digitos(f.cep.value); if (d.length !== 8) return;
          Loja.muda((x) => { x.cep = mascaras.cep(d); }); erro("cep", ""); pintaFretes();
          if (c.cepBuscado === d) return;
          const meu = ++pedido; sit.textContent = "Procurando o endereço…";
          try {
            const r = await fetch(`https://viacep.com.br/ws/${d}/json/`, { signal: AbortSignal.timeout(6000), referrerPolicy: "no-referrer" }).then((x) => x.json());
            if (meu !== pedido || !f.isConnected) return;
            if (r.erro) { sit.textContent = "Não achamos esse CEP. Confira os números ou escreva o endereço."; return; }
            f.rua.value = r.logradouro || ""; f.bairro.value = r.bairro || ""; f.cidade.value = r.localidade || ""; f.uf.value = r.uf || "";
            c.cepBuscado = d; ["rua", "bairro", "cidade", "uf"].forEach((x) => erro(x, ""));
            sit.textContent = r.logradouro ? "Achamos o endereço. Agora só falta o número." : "Achamos a cidade. Complete a rua e o bairro."; (r.logradouro ? f.numero : f.rua).focus();
          } catch { if (meu === pedido && f.isConnected) sit.textContent = "Não deu para buscar o endereço agora. Pode escrever nos campos abaixo."; }
        };
        mascara(f.cep, "cep"); f.cep.addEventListener("input", buscaCep); pintaFretes(); if (e.cep && !c.rua) buscaCep();
        f.addEventListener("submit", (ev) => {
          ev.preventDefault();
          if (!confere(f, { cep: (v) => (digitos(v).length === 8 ? "" : ERRO_CEP), rua: precisa("Escreva o nome da rua."), numero: precisa("Escreva o número. Se não tiver, escreva SN."), bairro: precisa("Escreva o bairro."), cidade: precisa("Escreva a cidade."), uf: (v) => (/^[a-z]{2}$/i.test(v) ? "" : "Use a sigla. Exemplo: SP") })) return;
          guarda({ rua: f.rua.value.trim(), numero: f.numero.value.trim(), compl: f.compl.value.trim(), bairro: f.bairro.value.trim(), cidade: f.cidade.value.trim(), uf: f.uf.value.trim().toUpperCase() });
          location.hash = "revisao";
        });
      };

      const passoRevisao = (el, e, t) => {
        el.innerHTML = `${cab(3, "Confira o seu pedido", "Está tudo certo? O próximo passo é o pagamento.")}
          <div class="bloco"><h2>Seus dados</h2><a class="link" href="#dados">Alterar<span class="so-leitor"> seus dados</span></a><p>${esc(c.nome)}<br>${esc(c.email)}<br>${esc(c.tel)}</p></div>
          <div class="bloco"><h2>Entrega</h2><a class="link" href="#entrega">Alterar<span class="so-leitor"> a entrega</span></a><p>${enderecoHtml({ ...c, cep: e.cep })}</p><p><strong>${t.frete.nome}: ${valorFrete(t.frete)}</strong><br>Chega em ${t.frete.prazo} depois do pagamento.</p></div>
          <div class="bloco"><h2>Produtos</h2><a class="link" href="carrinho.html">Alterar<span class="so-leitor"> os produtos</span></a>${listaItens(t.itens)}</div>
          <div class="bloco bloco--total">${linhasTotal(t.subtotal, t.frete, t.total)}</div>
          <p class="nota">${ic("escudo")}<span>Você vai para a página segura do <strong>Mercado Pago</strong> para pagar com Pix, cartão, boleto ou saldo. Depois, volta para a eCraft.</span></p>
          <button class="btn btn--grande btn--cheio" type="button" id="pagar">Ir para o pagamento</button>`;
        $("#pagar").addEventListener("click", () => {
          let n;
          Loja.muda((x) => {
            x.pedidos = x.pedidos.filter((p) => p.forma); // descarta tentativa que não chegou a pagar
            n = 1001 + x.pedidos.length;
            x.pedidos.push({ n, data: Date.now(), itens: t.itens, subtotal: t.subtotal, frete: t.frete, total: t.total, nome: c.nome, email: c.email, entrega: { rua: c.rua, numero: c.numero, compl: c.compl, bairro: c.bairro, cidade: c.cidade, uf: c.uf, cep: e.cep }, sit: 0, forma: "", recusado: false });
          });
          location.href = `pagamento.html?n=${n}`;
        });
      };
      grande.addEventListener("change", () => { const r = $("#resumo"); if (r) r.open = grande.matches; });
      addEventListener("hashchange", mostra); mostra();
    },

    /* ---------- lugar do Mercado Pago ---------- */
    pagamento() {
      titulo("Pagamento");
      const p = pedidoDaUrl(); if (!p) return;
      if (p.sit > 0) { location.replace(`pedido.html?n=${p.n}`); return; }
      const formas = [["Pix", "O pagamento cai na hora."], ["Cartão de crédito", p.total >= REGRAS.parcelaMin ? `Em até ${REGRAS.parcelas}x de ${reais(p.total / REGRAS.parcelas)} sem juros.` : "À vista."], ["Boleto", "Leva até 2 dias úteis para confirmar."], ["Saldo do Mercado Pago", "Usa o dinheiro que está na sua conta."]];
      main.innerHTML = `<div class="pag"><aside class="demo"><p><strong>Só na demonstração.</strong> Na loja de verdade, aqui abre a página do Mercado Pago. Nada é cobrado e nenhum dado de cartão é pedido.</p></aside>
        <section class="cartao-form"><h1>Como você quer pagar?</h1><p class="pag-total">Total: <strong>${reais(p.total)}</strong></p>
        <form><fieldset class="escolhas"><legend class="so-leitor">Forma de pagamento</legend>${formas.map(([n, d], i) => `<label class="escolha"><input type="radio" name="forma" value="${n}" ${i ? "" : "checked"}><span><strong>${n}</strong><span>${d}</span></span></label>`).join("")}</fieldset>
        <button class="btn btn--grande btn--cheio" type="submit">Pagar ${reais(p.total)}</button></form>
        <button class="link" type="button" id="recusa">Demonstrar um pagamento recusado</button></section></div>`;
      const fim = (recusado) => {
        const forma = $("[name=forma]:checked").value;
        Loja.muda((e) => { const x = e.pedidos.find((y) => y.n === p.n); Object.assign(x, { forma, recusado, pagoEm: Date.now(), sit: recusado || forma === "Pix" || forma === "Boleto" ? 0 : 1 }); e.carrinho = []; });
        sessionStorage.removeItem("ecraft-compra");
        location.replace(`pedido.html?n=${p.n}`);
      };
      $("form").addEventListener("submit", (ev) => { ev.preventDefault(); fim(false); });
      $("#recusa").addEventListener("click", () => fim(true));
    },

    /* ---------- resultado e acompanhamento ---------- */
    pedido() {
      const mostra = () => {
        const p = pedidoDaUrl(); if (!p) return;
        titulo(`Pedido ${p.n}`);
        const nome = esc(p.nome.split(" ")[0]), hora = new Date((p.pagoEm || p.data) + REGRAS.pixMin * 6e4).toLocaleTimeString("pt-BR", { hour: "2-digit", minute: "2-digit" }), dia = new Date((p.pagoEm || p.data) + REGRAS.boletoDias * 864e5).toLocaleDateString("pt-BR");
        const falta = !p.forma || p.recusado;
        const [cls, h, txt] = falta ? ["erro", p.recusado ? "O pagamento não foi aprovado" : "Falta pagar o pedido", p.recusado ? "Isso pode acontecer por limite ou por segurança do banco. Nada foi cobrado e seus produtos continuam guardados." : "Seus produtos estão guardados. É só escolher como pagar."]
          : [["espera", p.forma === "Pix" ? "Falta só pagar o Pix" : "Falta só pagar o boleto", p.forma === "Pix" ? `Pague até as <strong>${hora}</strong> para garantir seus produtos. São ${REGRAS.pixMin} minutos.` : `Pague até <strong>${dia}</strong> para garantir seus produtos.`],
            ["ok", `Pagamento confirmado. Obrigada, ${nome}!`, "Já recebemos o seu pedido e vamos começar a separar."],
            ["ok", "Estamos separando o seu pedido", `Vamos postar em até ${REGRAS.postagem} dias úteis.`],
            ["ok", "Seu pedido está a caminho", `${p.frete.nome}. Código de rastreio: <strong>EXEMPLO${p.n}BR</strong>`],
            ["ok", "Seu pedido foi entregue", `Esperamos que você goste, ${nome}. Se algo não estiver certo, fale com a gente em até 7 dias.`]][p.sit];
        const codigo = !falta && !p.sit ? `<div class="codigo">${p.forma === "Pix" ? '<div class="qr" role="img" aria-label="Lugar do QR code do Pix"><svg aria-hidden="true"><use href="#flor"/></svg><span>QR code<br>de exemplo</span></div>' : ""}<ol>${(p.forma === "Pix" ? ["Abra o aplicativo do seu banco.", "Escolha pagar com Pix e aponte para o código.", "Confira o valor e confirme."] : ["Abra o boleto que mandamos por e-mail.", "Pague no aplicativo do banco ou na lotérica.", "Avisamos você quando o pagamento cair."]).map((x) => `<li>${x}</li>`).join("")}</ol></div>` : "";
        const proximo = ["Confirmar o pagamento", "Começar a separar", "Marcar como enviado", "Marcar como entregue"][p.sit];
        main.innerHTML = `${migalhas(["Minha conta", "conta.html"], [`Pedido ${p.n}`])}
          <section class="situacao situacao--${cls}"><p class="situacao-n">Pedido ${p.n} · ${new Date(p.data).toLocaleDateString("pt-BR")}</p><h1>${h}</h1><p>${txt}</p>${codigo}${falta ? `<div class="atalhos"><a class="btn btn--grande" href="pagamento.html?n=${p.n}">${p.recusado ? "Tentar de novo" : "Pagar agora"}</a><a class="btn btn--grande btn--sec" href="ajuda.html#contato">Falar com a gente</a></div>` : ""}</section>
          ${!falta && proximo ? demo("Veja o que a cliente vê quando a loja atualiza o pedido.", `<button class="btn btn--sec" type="button" id="avanca">${proximo}</button>`) : ""}
          <div class="duas"><div>
            <section class="cartao-form"><h2>Acompanhe o pedido</h2><ol class="linha-tempo">${SITUACOES.map((s, i) => { const feita = i < p.sit || p.sit === 4, atual = i === p.sit && !feita; const nomePasso = i ? s : "Pedido recebido"; return `<li class="${feita ? "feita" : atual ? "atual" : ""}" ${atual ? 'aria-current="step"' : ""}><b>${feita ? "✓" : i + 1}</b><span><strong>${nomePasso}</strong>${feita ? "Feito" : atual ? (i ? "É aqui que o seu pedido está" : "Esperando o pagamento") : ""}</span></li>`; }).join("")}</ol><p class="campo-dica">Mandamos um e-mail para ${esc(p.email)} a cada mudança.</p></section>
            ${Loja.ler().conta ? "" : `<section class="cartao-form convite"><h2>Quer guardar seus pedidos?</h2><p>Crie sua conta com o mesmo e-mail e encontre este pedido quando quiser. Não precisa de senha.</p><a class="btn btn--sec" href="conta.html">Criar minha conta</a></section>`}</div>
          <aside class="resumo"><h2>Resumo</h2>${listaItens(p.itens)}${linhasTotal(p.subtotal, p.frete, p.total)}${p.forma ? `<p class="resumo-linha"><strong>Pagamento</strong>${p.forma}</p>` : ""}<p class="resumo-linha"><strong>Entrega</strong>${enderecoHtml(p.entrega)}</p></aside></div>`;
        $("#avanca")?.addEventListener("click", () => { Loja.muda((e) => { e.pedidos.find((x) => x.n === p.n).sit++; }); mostra(); vaiParaTopo(); });
      };
      mostra();
    },

    /* ---------- entrar e minha conta ---------- */
    conta() {
      titulo("Minha conta");
      let volta = null; try { volta = JSON.parse(sessionStorage.getItem("ecraft-volta")); } catch { /* sem volta */ }
      const entra = (email, nome) => {
        Loja.muda((e) => { e.conta = { email, nome }; if (volta?.fav && !e.favs.includes(volta.fav)) e.favs.push(volta.fav); });
        sessionStorage.removeItem("ecraft-volta");
        if (volta?.url && new URL(volta.url).origin === location.origin) location.href = volta.url; else { volta = null; mostra(); vaiParaTopo(); }
      };
      const mostra = () => {
        const e = Loja.ler();
        if (!e.conta) {
          main.innerHTML = `<div class="entrar cartao-form"><h1>Entrar na sua conta</h1><p>${volta?.fav ? "Para guardar seus favoritos, entre na sua conta." : "Veja seus pedidos e favoritos."} Não precisa de senha: mandamos um link para o seu e-mail. Se for a primeira vez, a conta é criada na hora.</p>
            <form novalidate class="form">${campo("email", "Seu e-mail", { tipo: "email", auto: "email" })}<button class="btn btn--grande btn--cheio" type="submit">Receber o link por e-mail</button></form>
            <p class="ou"><span>ou</span></p><button class="btn btn--grande btn--sec btn--cheio" type="button" id="google"><img class="logo-google" src="assets/google.svg" alt="" width="24" height="24">Entrar com o Google</button></div>`;
          const f = $("form");
          f.addEventListener("submit", (ev) => {
            ev.preventDefault(); if (!confere(f, { email: (v) => (emailVale(v) ? "" : "Confira o e-mail. Exemplo: nome@email.com") })) return;
            const m = f.email.value.trim();
            main.innerHTML = `<div class="entrar cartao-form"><h1>Olhe o seu e-mail</h1><p>Mandamos um link para <strong>${esc(m)}</strong>. Toque nele para entrar. Se não achar, veja na pasta de spam.</p>${demo("Nenhum e-mail foi enviado de verdade.", '<button class="btn btn--sec" type="button" id="abre">Abrir o link do e-mail</button>')}<button class="link" type="button" id="outro">Usar outro e-mail</button></div>`;
            $("#abre").addEventListener("click", () => entra(m, e.pedidos.find((p) => p.email === m)?.nome || "")); $("#outro").addEventListener("click", mostra); vaiParaTopo();
          });
          $("#google").addEventListener("click", () => entra("maria@exemplo.com", "Maria Aparecida Exemplo"));
          return;
        }
        const ped = e.pedidos.filter((p) => p.forma && p.email.toLowerCase() === e.conta.email.toLowerCase()).reverse();
        main.innerHTML = `${migalhas(["Minha conta"])}<h1 class="titulo-tela">Olá${e.conta.nome ? ", " + esc(e.conta.nome.split(" ")[0]) : ""}!</h1>
          <div class="duas"><section><h2 class="sub">Seus pedidos</h2>${ped.length ? `<ul class="pedidos">${ped.map((p) => `<li><a href="pedido.html?n=${p.n}"><span class="mini-foto">${foto(p.itens[0].foto)}</span><span><strong>Pedido ${p.n}</strong>${new Date(p.data).toLocaleDateString("pt-BR")} · ${plural(p.itens.reduce((s, i) => s + i.q, 0), "produto", "produtos")} · ${reais(p.total)}<em class="${p.recusado ? "ruim" : ""}">${p.recusado ? "Pagamento não aprovado" : SITUACOES[p.sit]}</em></span><span class="ver">Ver pedido ${ic("seta")}</span></a></li>`).join("")}</ul>`
            : vazio("Nenhum pedido ainda", "Quando você comprar com este e-mail, o pedido aparece aqui.", '<a class="btn" href="lista.html">Ver produtos</a>')}</section>
          <aside class="resumo"><h2>Seus dados</h2><p class="resumo-linha">${e.conta.nome ? `<strong>Nome</strong>${esc(e.conta.nome)}` : ""}</p><p class="resumo-linha"><strong>E-mail</strong>${esc(e.conta.email)}</p><a class="btn btn--sec btn--cheio" href="lista.html?favoritos=1">${ic("coracao")} Ver favoritos (${e.favs.length})</a><button class="link" type="button" id="sair">Sair da conta</button></aside></div>`;
        $("#sair").addEventListener("click", () => { Loja.muda((x) => { x.conta = null; }); mostra(); vaiParaTopo(); });
      };
      mostra();
    },

    /* ---------- ajuda e políticas ---------- */
    ajuda() {
      titulo("Ajuda");
      const passos = (l) => `<ol class="passo-a-passo">${l.map(([a, b]) => `<li><strong>${a}</strong>${b}</li>`).join("")}</ol>`;
      const partes = [
        ["comprar", "Como comprar", passos([["Ache o produto", "Use a busca no alto da tela ou escolha um departamento."], ["Escolha a opção", "Toque no tamanho ou na cor e depois em “Adicionar ao carrinho”."], ["Confira o frete", "No carrinho, digite o CEP para ver o valor e o prazo."], ["Preencha seus dados", "São 3 passos curtos. Não precisa criar conta."], ["Pague", "Pix, cartão, boleto ou saldo, na página segura do Mercado Pago."]])],
        ["pix", "Como pagar com Pix", passos([["Escolha Pix", "na hora de pagar."], ["Abra o aplicativo do seu banco", "e toque em Pix."], ["Leia o código", "com a câmera, ou copie e cole o código."], ["Confira o valor e confirme", `Você tem ${REGRAS.pixMin} minutos. Depois disso o pedido é cancelado e nada é cobrado.`]])],
        ["acompanhar", "Como acompanhar meu pedido", "<p>Mandamos um e-mail a cada mudança, com o link do pedido. Você também pode entrar na sua conta com o mesmo e-mail da compra.</p><a class=\"btn btn--sec\" href=\"conta.html\">Ver meus pedidos</a>"],
        ["entregas", "Entregas e prazos", `<p>Postamos em até ${REGRAS.postagem} dias úteis depois do pagamento. O prazo que aparece na compra já conta esses dias.</p><p><strong>Frete grátis</strong> a partir de ${reais(REGRAS.freteGratis)}, para todo o Brasil, na entrega econômica.</p>`],
        ["trocas", "Trocas e devoluções", "<p>Você tem 7 dias, depois de receber, para desistir da compra e pedir o dinheiro de volta. É um direito seu, pelo Código de Defesa do Consumidor.</p><p>Fale com a gente e explicamos como mandar o produto de volta.</p>"],
        ["duvidas", "Dúvidas frequentes", [["Preciso criar conta?", "Não. A conta só serve para guardar favoritos e ver seus pedidos."], ["Pagar com Pix tem desconto?", "O preço é o mesmo em todas as formas de pagamento."], ["Posso parcelar?", `Sim, em até ${REGRAS.parcelas}x sem juros no cartão, em compras a partir de ${reais(REGRAS.parcelaMin)}.`], ["O stencil pode ser lavado?", "Pode. Lave logo depois de usar, antes de a tinta secar."], ["As letras estão pequenas. O que eu faço?", "Toque em “A+ Aumentar letra”, no alto da tela."]].map(([a, b]) => `<details class="duvida"><summary>${a}</summary><p>${b}</p></details>`).join("")],
        ["contato", "Falar com a gente", "<p><strong>WhatsApp:</strong> a definir<br><strong>E-mail:</strong> a definir<br><strong>Horário de atendimento:</strong> a definir</p>"],
        ["privacidade", "Privacidade", "<p>Texto a ser escrito com a família antes de a loja abrir.</p>"],
        ["termos", "Termos de uso", "<p>Texto a ser escrito com a família antes de a loja abrir.</p>"],
      ];
      main.innerHTML = `${migalhas(["Ajuda"])}<h1 class="titulo-tela">Como podemos ajudar?</h1><div class="ajuda-tela"><nav aria-label="Assuntos"><ul>${partes.map(([id, t]) => `<li><a href="#${id}">${t}</a></li>`).join("")}</ul></nav><div>${partes.map(([id, t, h]) => `<section id="${id}" class="cartao-form"><h2>${t}</h2>${h}</section>`).join("")}</div></div>`;
      if (location.hash) document.getElementById(location.hash.slice(1))?.scrollIntoView({ behavior: "instant" });
    },
  };

  /* ---------- pedaços usados em mais de uma tela ---------- */
  function escolhaFrete(t) {
    return `<fieldset class="escolhas"><legend>Escolha a entrega</legend>${t.opcoes.map((f) => `<label class="escolha"><input type="radio" name="servico" value="${f.id}" ${f.id === t.frete.id ? "checked" : ""}><span><strong>${f.nome}</strong><span>Chega em ${f.prazo}</span></span><b class="${f.valor ? "" : "gratis"}">${valorFrete(f)}</b></label>`).join("")}</fieldset>`;
  }
  function ouveFrete(depois) { $$("[name=servico]").forEach((r) => r.addEventListener("change", () => { Loja.muda((e) => { e.servico = r.value; }); depois(); })); }
  function enderecoHtml(x) { return `${esc(x.rua)}, ${esc(x.numero)}${x.compl ? ", " + esc(x.compl) : ""}<br>${esc(x.bairro)}, ${esc(x.cidade)} - ${esc(x.uf)}<br>CEP ${esc(x.cep)}`; }
  function pedidoDaUrl() {
    const p = Loja.ler().pedidos.find((x) => x.n === +param("n"));
    if (!p) main.innerHTML = `<h1 class="so-leitor">Pedido</h1>${vazio("Não achamos esse pedido", "Confira o link ou veja os pedidos na sua conta.", '<a class="btn btn--grande" href="conta.html">Ver meus pedidos</a>')}`;
    return p;
  }

  telas[document.body.dataset.tela]?.();
  pintaFavoritos();
});
