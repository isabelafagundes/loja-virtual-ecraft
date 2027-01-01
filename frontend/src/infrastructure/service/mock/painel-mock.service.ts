import type { BannerDoPainel, DadosDasRegras, DadosDeContato, DadosDoBanner, Regras, Servicos, TermoBuscado, Textos, Vitrines } from '../../../domain/conteudo-do-painel'
import { bannerVazio } from '../../../domain/conteudo-do-painel'
import { Falha } from '../../../domain/falha'
import type { DonoDaFoto, Importacao, LinhaDaPrevia } from '../../../domain/importacao'
import type { Administrador, DadosDoProduto, DepartamentoDoPainel, EstoqueDoPainel, InicioDoPainel, LinhaDoEstoque, MensagemRecebida, Movimentacao, PainelService, ProdutoDoPainel, ProdutoNaLista, Situacao } from '../../../domain/painel'
import type { SituacaoDoPedido } from '../../../domain/pedido'
import type { NovoReembolso, PaginaDePedidos, PedidoDoPainel, PedidoNaLista } from '../../../domain/pedido-do-painel'
import type { Foto } from '../../../domain/vitrine'
import { departamentos, produtos } from './catalogo'

const naoAchou = () => Promise.reject(new Falha('PRODUTO_NAO_ENCONTRADO', 'Não achamos esse produto.'))

/** O painel na memória. As regras de verdade estão no Go. */
export class PainelMockService implements PainelService {
  administradores: Administrador[] = [{ email: 'ana@exemplo.com', nome: 'Ana Exemplo', criadoEm: '2026-12-27T12:00:00Z' }]
  estoque: LinhaDoEstoque[] = produtos.slice(0, 3).map(({ titulo, foto }, posicao) => (
    { sku: `SKU-${posicao + 1}`, nome: titulo, opcao: '', foto, saldo: posicao * 4 + 1, reservado: 0, disponivel: posicao * 4 + 1, baixo: posicao < 2 }
  ))

  pedidos: PedidoDoPainel[] = [{
    numero: 1001, codigo: 'pedido-1001', situacao: 'pago', criadoEm: '2026-12-27T12:00:00Z', venceEm: '2026-12-27T12:30:00Z',
    comprador: { nome: 'Maria Exemplo', email: 'maria@exemplo.com', cpf: '12345678909', telefone: '11900000000' },
    destino: { cep: '01001000', rua: 'Praça da Sé', numero: '10', complemento: '', bairro: 'Sé', cidade: 'São Paulo', estado: 'SP' },
    entrega: { id: 'economica', nome: 'Entrega econômica', valorCentavos: 1490, diasMinimos: 5, diasMaximos: 7, rastreio: '' },
    itens: [{ sku: 'SKU-1', nome: 'Stencil Cisnes', rotuloOpcao: 'Tamanho', opcao: '20 x 20 cm', foto: { arquivo: '', descricao: '' }, quantidade: 2, totalCentavos: 3180 }],
    produtosCentavos: 3180, totalCentavos: 4670,
    pagamentos: [{ id: 'pag-1', forma: 'pix', situacao: 'aprovado', valorCentavos: 4670, devolvidoCentavos: 0, restanteCentavos: 4670, criadoEm: '2026-12-27T12:05:00Z' }],
    reembolsos: [], historico: [{ situacao: 'pago', em: '2026-12-27T12:05:00Z', responsavel: 'loja', observacao: '' }],
    aDevolverCentavos: 0, livreCentavos: 4670, proximo: 'separar', temEtiqueta: false, podeGerarEtiqueta: false, podeTerNota: true, notaNumero: '', notaTemArquivo: false,
  }]
  /** O que o provedor responde à próxima devolução. */
  resposta: 'feito' | 'andando' | 'recusado' = 'feito'
  reembolsosPedidos: NovoReembolso[] = []

  private emLinha({ numero, situacao, criadoEm, comprador, itens, totalCentavos, aDevolverCentavos, reembolsos }: PedidoDoPainel): PedidoNaLista {
    const pecas = itens.reduce((soma, { quantidade }) => soma + quantidade, 0)
    return { numero, situacao, criadoEm, nome: comprador.nome, pecas, totalCentavos, aDevolverCentavos, devolvendo: reembolsos.some((reembolso) => reembolso.situacao === 'andando') }
  }

  obterPedidos(texto: string, situacao: string, antes: number): Promise<PaginaDePedidos> {
    const achados = this.pedidos.filter((pedido) => (!situacao || pedido.situacao === situacao || (situacao === 'a-devolver' && pedido.aDevolverCentavos > 0))
      && (!antes || pedido.numero < antes) && `${pedido.numero} ${pedido.comprador.nome}`.toLowerCase().includes(texto.toLowerCase()))
    return Promise.resolve({ pedidos: achados.slice(0, 2).map((pedido) => this.emLinha(pedido)), temMais: achados.length > 2 })
  }

  obterPedido(numero: string): Promise<PedidoDoPainel> {
    const pedido = this.pedidos.find((outro) => String(outro.numero) === numero)
    return pedido ? Promise.resolve(pedido) : Promise.reject(new Falha('PEDIDO_NAO_ENCONTRADO', 'Não achamos esse pedido.'))
  }

  private async mudarPedido(numero: number, mudar: (pedido: PedidoDoPainel) => Partial<PedidoDoPainel>): Promise<PedidoDoPainel> {
    const atual = await this.obterPedido(String(numero))
    const novo = { ...atual, ...mudar(atual) }
    this.pedidos = this.pedidos.map((outro) => (outro.numero === numero ? novo : outro))
    return novo
  }

  private passar(pedido: PedidoDoPainel, situacao: SituacaoDoPedido, observacao = ''): Pick<PedidoDoPainel, 'situacao' | 'historico'> {
    return { situacao, historico: [...pedido.historico, { situacao, em: '2026-12-31T12:00:00Z', responsavel: 'Ana Exemplo', observacao }] }
  }

  separarPedido(numero: number): Promise<PedidoDoPainel> { return this.mudarPedido(numero, (pedido) => ({ ...this.passar(pedido, 'em-separacao'), proximo: 'enviar', podeGerarEtiqueta: true })) }

  gerarEtiqueta(numero: number): Promise<PedidoDoPainel> {
    return this.mudarPedido(numero, ({ entrega }) => ({ temEtiqueta: true, podeGerarEtiqueta: false, entrega: { ...entrega, rastreio: `EXEMPLO${numero}BR` } }))
  }

  enviarPedido(numero: number, rastreio: string): Promise<PedidoDoPainel> {
    return this.mudarPedido(numero, (pedido) => ({ ...this.passar(pedido, 'enviado'), proximo: 'entregar', podeGerarEtiqueta: false, entrega: { ...pedido.entrega, rastreio } }))
  }

  corrigirRastreio(numero: number, rastreio: string): Promise<PedidoDoPainel> { return this.mudarPedido(numero, ({ entrega }) => ({ entrega: { ...entrega, rastreio } })) }

  entregarPedido(numero: number): Promise<PedidoDoPainel> { return this.mudarPedido(numero, (pedido) => ({ ...this.passar(pedido, 'entregue'), proximo: '' })) }

  anotarNota(numero: number, nota: string): Promise<PedidoDoPainel> { return this.mudarPedido(numero, () => ({ notaNumero: nota })) }

  enviarNota(numero: number, pdf: File): Promise<PedidoDoPainel> {
    return pdf.type === 'application/pdf' ? this.mudarPedido(numero, () => ({ notaTemArquivo: true })) : Promise.reject(new Falha('NOTA_INVALIDA', 'Este arquivo não é um PDF.'))
  }

  reembolsar(numero: number, reembolso: NovoReembolso): Promise<PedidoDoPainel> {
    this.reembolsosPedidos.push(reembolso)
    const { chave, pagamento, valorCentavos, restanteVistoCentavos, motivo, voltamPecas } = reembolso
    return this.mudarPedido(numero, (pedido) => {
      const dono = pedido.pagamentos.find(({ id }) => id === pagamento)
      if (dono?.restanteCentavos !== restanteVistoCentavos) throw new Falha('REEMBOLSO_MUDOU', 'Este pedido mudou enquanto você olhava.')
      const situacao = this.resposta
      const sai = situacao === 'recusado' ? 0 : valorCentavos
      const livreCentavos = pedido.livreCentavos - sai
      return {
        livreCentavos, aDevolverCentavos: Math.max(0, pedido.aDevolverCentavos - sai),
        pagamentos: pedido.pagamentos.map((outro) => (outro === dono ? { ...outro, restanteCentavos: outro.restanteCentavos - sai, devolvidoCentavos: outro.devolvidoCentavos + (situacao === 'feito' ? sai : 0) } : outro)),
        reembolsos: [...pedido.reembolsos, { id: chave, pagamento, valorCentavos, motivo, voltamPecas, situacao, responsavel: 'Ana Exemplo', em: '2026-12-31T12:00:00Z', recusa: situacao === 'recusado' ? 'Sem saldo na conta.' : '' }],
        ...(livreCentavos === 0 && situacao === 'feito' && { ...this.passar(pedido, 'reembolsado', motivo), proximo: '' as const }),
      }
    })
  }

  obterInicio(): Promise<InicioDoPainel> {
    const itens = [{ sku: 'SKU-1', nome: 'Stencil Cisnes', opcao: '20 x 20 cm', quantidade: 2 }]
    return Promise.resolve({
      paraSeparar: [{ numero: 1001, criadoEm: '2026-12-27T12:00:00Z', nome: 'Maria Exemplo', entrega: 'Entrega econômica', totalCentavos: 4670, itens }],
      mensagens: this.mensagens.filter(({ respondidaEm }) => !respondidaEm).length, aDevolver: this.pedidos.filter(({ aDevolverCentavos }) => aDevolverCentavos > 0).map((pedido) => this.emLinha(pedido)),
      estoqueBaixo: this.estoque.filter(({ baixo }) => baixo),
    })
  }

  obterAdministradores(): Promise<Administrador[]> { return Promise.resolve(this.administradores) }

  cadastrarAdministrador(email: string, nome: string): Promise<void> {
    if (this.administradores.some((pessoa) => pessoa.email === email)) return Promise.reject(new Falha('ADMINISTRADOR_JA_CADASTRADO', 'Este e-mail já está na lista.'))
    this.administradores = [...this.administradores, { email, nome, criadoEm: '2026-12-27T12:00:00Z' }]
    return Promise.resolve()
  }

  removerAdministrador(email: string): Promise<void> {
    this.administradores = this.administradores.filter((pessoa) => pessoa.email !== email)
    return Promise.resolve()
  }

  departamentos: DepartamentoDoPainel[] = departamentos.map((item, ordem) => ({ ...item, ordem }))
  produtos: ProdutoDoPainel[] = [{
    produto: {
      id: 'p1', codigo: 'ST-1', endereco: 'cisnes', nome: 'Stencil Cisnes', descricao: 'Dois cisnes.', marca: 'eCraft', departamentos: ['stencils'], subdepartamentos: ['stencils/baby'],
      rotuloOpcao: '', fotos: [{ arquivo: 'stencil-cisnes.webp', descricao: 'Cisnes' }], caracteristicas: [], saldao: false, situacao: 'publicado', versao: 1,
      variacoes: [{ sku: 'ST-1-20', opcao: '20 x 20 cm', precoCentavos: 1590, pesoGramas: 50, larguraMm: 205, alturaMm: 5, comprimentoMm: 200, principal: true }],
    },
    pendencias: [], disponiveis: { 'ST-1-20': 4 },
  }]

  obterProdutos(texto: string, situacao: string): Promise<ProdutoNaLista[]> {
    return Promise.resolve(this.produtos.map(({ produto }) => produto)
      .filter((produto) => produto.nome.toLowerCase().includes(texto.toLowerCase()) && (!situacao || produto.situacao === situacao))
      .map(({ id, codigo, nome, fotos, variacoes, situacao: atual, saldao }) => (
        { id, codigo, nome, foto: fotos[0] ?? { arquivo: '', descricao: '' }, precoCentavos: variacoes[0]?.precoCentavos ?? 0, opcoes: variacoes.length, situacao: atual, saldao })))
  }

  obterProduto(id: string): Promise<ProdutoDoPainel> {
    const achado = this.produtos.find(({ produto }) => produto.id === id)
    return achado ? Promise.resolve(achado) : naoAchou()
  }

  async copiarProduto(id: string): Promise<ProdutoDoPainel> {
    const { produto } = await this.obterProduto(id)
    const variacoes = produto.variacoes.map((variacao) => ({ ...variacao, sku: `${variacao.sku}-2` }))
    return { produto: { ...produto, id: '', codigo: `${produto.codigo}-2`, nome: `${produto.nome} (cópia)`, situacao: 'rascunho', versao: 0, variacoes }, pendencias: [], disponiveis: {} }
  }

  async salvarProduto(produto: DadosDoProduto, quantidades: Record<string, number>): Promise<ProdutoDoPainel> {
    const atual = produto.id ? await this.obterProduto(produto.id) : undefined
    if (atual && atual.produto.versao !== produto.versao) throw new Falha('PRODUTO_MUDOU', 'Outra pessoa mudou este produto enquanto você editava.')
    return this.guardar({ ...produto, id: produto.id || `p${this.produtos.length + 1}`, versao: produto.versao + 1 }, { ...quantidades, ...atual?.disponiveis })
  }

  async mudarSituacao(id: string, _versao: number, situacao: Situacao): Promise<ProdutoDoPainel> {
    const { produto, pendencias, disponiveis } = await this.obterProduto(id)
    if (situacao === 'publicado' && pendencias.length) throw new Falha('PRODUTO_INCOMPLETO', `Para publicar, falta: ${pendencias.join('; ')}.`)
    return this.guardar({ ...produto, situacao, versao: produto.versao + 1 }, disponiveis)
  }

  private guardar(produto: DadosDoProduto, disponiveis: Record<string, number>): ProdutoDoPainel {
    const novo = { produto, pendencias: produto.fotos.length ? [] : ['pelo menos uma foto'], disponiveis }
    this.produtos = [...this.produtos.filter((outro) => outro.produto.id !== produto.id), novo]
    return novo
  }

  enviarFoto(arquivo: File): Promise<Foto> {
    return arquivo.type.startsWith('image/') ? Promise.resolve({ arquivo: arquivo.name, descricao: '' }) : Promise.reject(new Falha('FOTO_INVALIDA', 'Este arquivo não é uma foto que a loja consegue abrir.'))
  }

  acharDonosDasFotos(nomes: string[]): Promise<DonoDaFoto[]> {
    return Promise.resolve(nomes.map((nome) => {
      const [, codigo = '', numero = '1'] = /^(.+?)(?:_(\d+))?\.\w+$/.exec(nome) ?? []
      const dono = this.produtos.find(({ produto }) => produto.codigo === codigo)?.produto
      return { nome, produto: dono?.id ?? '', nomeDoProduto: dono?.nome ?? '', posicao: Number(numero) }
    }))
  }

  async juntarFotos(id: string, arquivos: string[]): Promise<ProdutoDoPainel> {
    const { produto, disponiveis } = await this.obterProduto(id)
    return this.guardar({ ...produto, fotos: [...produto.fotos, ...arquivos.map((arquivo) => ({ arquivo, descricao: produto.nome }))], versao: produto.versao + 1 }, disponiveis)
  }

  /** O que a próxima prévia responde. */
  linhas: LinhaDaPrevia[] = []
  departamentosNovos: string[] = []
  importacoes = 0

  preverImportacao(_planilha: File, criarDepartamentos: boolean): Promise<Importacao> {
    const linhas = this.linhas.map((linha) => (criarDepartamentos && linha.motivo.startsWith('O departamento') ? { ...linha, acao: 'criar' as const, motivo: '' } : linha))
    const recusadas = linhas.some(({ acao }) => acao === 'rejeitar') ? 'planilha' : ''
    return Promise.resolve({ linhas, departamentosNovos: this.departamentosNovos, ignoradas: [], assinatura: JSON.stringify(linhas), recusadas })
  }

  async importar(planilha: File, criarDepartamentos: boolean, assinatura: string): Promise<Importacao> {
    const importacao = await this.preverImportacao(planilha, criarDepartamentos)
    if (importacao.assinatura !== assinatura) throw new Falha('PREVIA_ANTIGA', 'A loja mudou depois da prévia. Confira a prévia nova antes de gravar.')
    this.importacoes++
    return importacao
  }

  historico: Movimentacao[] = [{ em: '2026-12-27T12:00:00Z', saldoAnterior: 0, saldoNovo: 1, motivo: 'Estoque inicial', responsavel: 'Ana Exemplo' }]

  obterEstoque(texto: string, soBaixo: boolean): Promise<LinhaDoEstoque[]> {
    return Promise.resolve(this.estoque.filter(({ nome, baixo }) => nome.toLowerCase().includes(texto.toLowerCase()) && (baixo || !soBaixo)))
  }

  obterEstoqueDoSku(sku: string): Promise<EstoqueDoPainel> {
    const linha = this.estoque.find((item) => item.sku === sku)
    return linha ? Promise.resolve({ linha, historico: this.historico }) : Promise.reject(new Falha('ESTOQUE_NAO_ENCONTRADO', 'Não achamos o estoque dessa opção.'))
  }

  async ajustarEstoque(sku: string, saldoVisto: number, saldo: number, motivo: string): Promise<EstoqueDoPainel> {
    const { linha } = await this.obterEstoqueDoSku(sku)
    if (linha.saldo !== saldoVisto) throw new Falha('ESTOQUE_MUDOU', `O estoque mudou enquanto você ajustava: agora são ${linha.saldo}.`)
    this.historico = [{ em: '2026-12-31T12:00:00Z', saldoAnterior: linha.saldo, saldoNovo: saldo, motivo, responsavel: 'Ana Exemplo' }, ...this.historico]
    this.estoque = this.estoque.map((item) => (item.sku === sku ? { ...item, saldo, disponivel: saldo - item.reservado, baixo: saldo - item.reservado <= 5 } : item))
    return this.obterEstoqueDoSku(sku)
  }

  obterDepartamentos(): Promise<DepartamentoDoPainel[]> { return Promise.resolve(this.departamentos) }

  salvarDepartamento(departamento: DepartamentoDoPainel): Promise<void> {
    this.departamentos = [...this.departamentos.filter(({ id }) => id !== departamento.id), { ...departamento, id: departamento.id || 'novo-departamento' }]
    return Promise.resolve()
  }

  excluirDepartamento(id: string): Promise<void> {
    if (this.produtos.some(({ produto }) => produto.departamentos.includes(id))) return Promise.reject(new Falha('DEPARTAMENTO_EM_USO', '1 produto está em Stencils. Mude o departamento dele antes.'))
    this.departamentos = this.departamentos.filter((item) => item.id !== id)
    return Promise.resolve()
  }

  banners: BannerDoPainel[] = [
    { ...bannerVazio, id: 'b1', titulo: 'Stencils feitos por nós', textoBotao: 'Ver os stencils', destino: '/departamento/stencils', foto: 'banner-pano-de-copa.webp', descricaoFoto: 'Mulher pintando', situacao: 'na-loja' },
    { ...bannerVazio, id: 'b2', titulo: 'Natal', textoBotao: 'Ver', destino: '/saldao', foto: 'banner-jogo-americano.webp', descricaoFoto: 'Mesa de Natal', inicio: '2027-12-01T03:00:00Z', situacao: 'programado' },
  ]
  vitrines: Vitrines = { novidades: [], maisVendidos: [], comoComprar: true }
  regras: Regras = {
    freteGratisMinimoCentavos: 10000, freteGratisEstados: [], freteGratisServico: '', parcelamentoMinimoCentavos: 10000, parcelasMaximas: 3, minutosDoPix: 30, diasDoBoleto: 3,
    diasParaPostar: 2, estoqueBaixo: 5, formas: ['pix', 'cartao', 'boleto', 'saldo'], entregas: [{ id: 'economica', nome: 'Entrega econômica' }, { id: 'rapida', nome: 'Entrega rápida (SEDEX)' }], estados: ['MG', 'RJ', 'SP'],
  }
  contato: DadosDeContato = { whatsapp: '', email: '', horario: '', razaoSocial: '', cnpj: '', endereco: '' }
  textos: Textos = {
    partes: [
      { id: 'trocas', titulo: 'Trocas e devoluções', corpo: 'Você tem 7 dias.\n\nEscreva para {email}.', provisorio: false, responsavel: '' },
      { id: 'privacidade', titulo: 'Privacidade', corpo: 'Rascunho.', provisorio: true, responsavel: '' },
    ],
    valores: [{ nome: 'email', texto: '(a definir)' }, { nome: 'frete-gratis', texto: 'R$ 100,00' }],
  }
  termos: TermoBuscado[] = [{ texto: 'cisnes', vezes: 3, oculto: false, ultimaEm: '2026-12-31T12:00:00Z' }]
  servicos: Servicos = {
    servicos: [
      { id: 'pagamento', nome: 'Pagamento (Mercado Pago)', simulado: true, funcionando: true, detalhe: '' },
      { id: 'cep', nome: 'Endereço pelo CEP (ViaCEP)', simulado: false, funcionando: false, detalhe: 'Não respondeu.' },
    ],
    notificacoes: [{ id: 'n1', pagamento: 'pag-1', pedido: 1001, resultado: 'tratado', detalhe: '', vezes: 2, primeiraEm: '2026-12-31T12:00:00Z', ultimaEm: '2026-12-31T12:01:00Z' }],
  }

  mensagens: MensagemRecebida[] = [
    { id: 1, nome: 'Maria Exemplo', email: 'maria@exemplo.com', telefone: '11900000000', assunto: 'troca', pedido: 1001, texto: 'Quero trocar.\n<b>Obrigada</b>', criadaEm: '2026-12-31T12:00:00Z', responsavel: '' },
  ]

  obterMensagens(): Promise<MensagemRecebida[]> { return Promise.resolve(this.mensagens) }

  marcarMensagem(id: number, respondida: boolean): Promise<void> {
    this.mensagens = this.mensagens.map((mensagem) => (mensagem.id !== id ? mensagem : { ...mensagem, responsavel: respondida ? 'Ana Exemplo' : '', respondidaEm: respondida ? '2026-12-31T13:00:00Z' : '' }))
    return Promise.resolve()
  }

  excluirMensagem(id: number): Promise<void> { this.mensagens = this.mensagens.filter((mensagem) => mensagem.id !== id); return Promise.resolve() }

  obterBanners(): Promise<BannerDoPainel[]> { return Promise.resolve(this.banners) }

  salvarBanner(banner: DadosDoBanner): Promise<void> {
    if (!banner.destino.startsWith('/')) return Promise.reject(new Falha('DADO_INVALIDO', 'O banner só pode levar a uma página da loja.', 'destino'))
    const novo: BannerDoPainel = { ...banner, id: banner.id || 'b-novo', situacao: banner.ativo ? 'na-loja' : 'desligado' }
    this.banners = banner.id ? this.banners.map((outro) => (outro.id === banner.id ? novo : outro)) : [...this.banners, novo]
    return Promise.resolve()
  }

  excluirBanner(id: string): Promise<void> { this.banners = this.banners.filter((banner) => banner.id !== id); return Promise.resolve() }

  ordenarBanners(ids: string[]): Promise<void> { this.banners = this.banners.toSorted((a, b) => ids.indexOf(a.id) - ids.indexOf(b.id)); return Promise.resolve() }

  obterVitrines(): Promise<Vitrines> { return Promise.resolve(this.vitrines) }

  salvarVitrines(novidades: string[], maisVendidos: string[], comoComprar: boolean): Promise<void> {
    const comNome = (ids: string[]) => ids.map((id) => ({ id, nome: this.produtos.find(({ produto }) => produto.id === id)?.produto.nome ?? id, naLoja: true }))
    this.vitrines = { novidades: comNome(novidades), maisVendidos: comNome(maisVendidos), comoComprar }
    return Promise.resolve()
  }

  obterRegras(): Promise<Regras> { return Promise.resolve(this.regras) }

  salvarRegras(regras: DadosDasRegras): Promise<void> {
    if (regras.parcelasMaximas > 12) return Promise.reject(new Falha('DADO_INVALIDO', 'O número de parcelas vai de 1 a 12.', 'parcelasMaximas'))
    this.regras = { ...this.regras, ...regras }
    return Promise.resolve()
  }

  obterContato(): Promise<DadosDeContato> { return Promise.resolve(this.contato) }

  salvarContato(contato: DadosDeContato): Promise<void> {
    if (contato.cnpj === '1') return Promise.reject(new Falha('DADO_INVALIDO', 'Confira o CNPJ: algum número não bate.', 'cnpj'))
    this.contato = contato
    return Promise.resolve()
  }

  obterTextos(): Promise<Textos> { return Promise.resolve(this.textos) }

  salvarTexto(id: string, corpo: string): Promise<void> {
    this.textos = { ...this.textos, partes: this.textos.partes.map((parte) => (parte.id === id ? { ...parte, corpo, provisorio: false, responsavel: 'Ana Exemplo', mudadoEm: '2026-12-31T12:00:00Z' } : parte)) }
    return Promise.resolve()
  }

  obterTermos(): Promise<TermoBuscado[]> { return Promise.resolve(this.termos) }

  ocultarTermo(texto: string, oculto: boolean): Promise<void> {
    this.termos = this.termos.map((termo) => (termo.texto === texto ? { ...termo, oculto } : termo))
    return Promise.resolve()
  }

  conferirServicos(): Promise<Servicos> { return Promise.resolve(this.servicos) }
}
