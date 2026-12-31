import { Falha } from '../../../domain/falha'
import type { DonoDaFoto, Importacao, LinhaDaPrevia } from '../../../domain/importacao'
import type { Administrador, DadosDoProduto, DepartamentoDoPainel, EstoqueDoPainel, InicioDoPainel, LinhaDoEstoque, Movimentacao, PainelService, ProdutoDoPainel, ProdutoNaLista, Situacao } from '../../../domain/painel'
import type { Foto } from '../../../domain/vitrine'
import { departamentos, produtos } from './catalogo'

const naoAchou = () => Promise.reject(new Falha('PRODUTO_NAO_ENCONTRADO', 'Não achamos esse produto.'))

/** O painel na memória. As regras de verdade estão no Go. */
export class PainelMockService implements PainelService {
  administradores: Administrador[] = [{ email: 'ana@exemplo.com', nome: 'Ana Exemplo', criadoEm: '2026-12-27T12:00:00Z' }]
  estoque: LinhaDoEstoque[] = produtos.slice(0, 3).map(({ titulo, foto }, posicao) => (
    { sku: `SKU-${posicao + 1}`, nome: titulo, opcao: '', foto, saldo: posicao * 4 + 1, reservado: 0, disponivel: posicao * 4 + 1, baixo: posicao < 2 }
  ))

  obterInicio(): Promise<InicioDoPainel> {
    const itens = [{ sku: 'SKU-1', nome: 'Stencil Cisnes', opcao: '20 x 20 cm', quantidade: 2 }]
    return Promise.resolve({
      paraSeparar: [{ numero: 1001, criadoEm: '2026-12-27T12:00:00Z', nome: 'Maria Exemplo', entrega: 'Entrega econômica', totalCentavos: 4670, itens }],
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
}
