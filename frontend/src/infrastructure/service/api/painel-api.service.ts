import type { BannerDoPainel, DadosDasRegras, DadosDeContato, DadosDoBanner, Regras, Servicos, TermoBuscado, Textos, Vitrines } from '../../../domain/conteudo-do-painel'
import type { DonoDaFoto, Importacao } from '../../../domain/importacao'
import type { Administrador, DadosDoProduto, DepartamentoDoPainel, EstoqueDoPainel, InicioDoPainel, LinhaDoEstoque, MensagemRecebida, PainelService, ProdutoDoPainel, ProdutoNaLista, Situacao } from '../../../domain/painel'
import type { NovoReembolso, PaginaDePedidos, PedidoDoPainel } from '../../../domain/pedido-do-painel'
import type { Foto } from '../../../domain/vitrine'
import { chamarApi } from './http-client'
import { prepararFoto } from './preparar-foto'

export class PainelApiService implements PainelService {
  obterInicio(): Promise<InicioDoPainel> { return chamarApi('GET', '/painel/inicio') }

  obterAdministradores(): Promise<Administrador[]> { return chamarApi('GET', '/painel/administradores') }

  cadastrarAdministrador(email: string, nome: string): Promise<void> { return chamarApi('POST', '/painel/administradores', { email, nome }) }

  removerAdministrador(email: string): Promise<void> { return chamarApi('DELETE', `/painel/administradores/${encodeURIComponent(email)}`) }

  obterPedidos(texto: string, situacao: string, antes: number): Promise<PaginaDePedidos> {
    return chamarApi('GET', `/painel/pedidos?${new URLSearchParams({ q: texto, situacao, antes: String(antes) }).toString()}`)
  }

  obterPedido(numero: string): Promise<PedidoDoPainel> { return chamarApi('GET', `/painel/pedidos/${encodeURIComponent(numero)}`) }

  separarPedido(numero: number): Promise<PedidoDoPainel> { return chamarApi('POST', `/painel/pedidos/${numero}/separar`) }

  gerarEtiqueta(numero: number): Promise<PedidoDoPainel> { return chamarApi('POST', `/painel/pedidos/${numero}/etiqueta`) }

  enviarPedido(numero: number, rastreio: string): Promise<PedidoDoPainel> { return chamarApi('POST', `/painel/pedidos/${numero}/enviar`, { rastreio }) }

  corrigirRastreio(numero: number, rastreio: string): Promise<PedidoDoPainel> { return chamarApi('PUT', `/painel/pedidos/${numero}/rastreio`, { rastreio }) }

  entregarPedido(numero: number): Promise<PedidoDoPainel> { return chamarApi('POST', `/painel/pedidos/${numero}/entregar`) }

  anotarNota(numero: number, nota: string): Promise<PedidoDoPainel> { return chamarApi('PUT', `/painel/pedidos/${numero}/nota`, { nota }) }

  enviarNota(numero: number, pdf: File): Promise<PedidoDoPainel> { return chamarApi('PUT', `/painel/pedidos/${numero}/nota/arquivo`, pdf) }

  reembolsar(numero: number, reembolso: NovoReembolso): Promise<PedidoDoPainel> { return chamarApi('POST', `/painel/pedidos/${numero}/reembolsos`, reembolso) }

  obterProdutos(texto: string, situacao: string): Promise<ProdutoNaLista[]> {
    return chamarApi('GET', `/painel/produtos?${new URLSearchParams({ q: texto, situacao }).toString()}`)
  }

  obterProduto(id: string): Promise<ProdutoDoPainel> { return chamarApi('GET', `/painel/produtos/${encodeURIComponent(id)}`) }

  copiarProduto(id: string): Promise<ProdutoDoPainel> { return chamarApi('GET', `/painel/produtos/${encodeURIComponent(id)}/copia`) }

  salvarProduto(produto: DadosDoProduto, quantidades: Record<string, number>): Promise<ProdutoDoPainel> {
    return produto.id
      ? chamarApi('PUT', `/painel/produtos/${encodeURIComponent(produto.id)}`, { produto, quantidades })
      : chamarApi('POST', '/painel/produtos', { produto, quantidades })
  }

  mudarSituacao(id: string, versao: number, situacao: Situacao): Promise<ProdutoDoPainel> {
    return chamarApi('PUT', `/painel/produtos/${encodeURIComponent(id)}/situacao`, { versao, situacao })
  }

  async enviarFoto(arquivo: File): Promise<Foto> { return chamarApi('POST', '/painel/fotos', await prepararFoto(arquivo)) }

  acharDonosDasFotos(nomes: string[]): Promise<DonoDaFoto[]> { return chamarApi('POST', '/painel/fotos/donos', { nomes }) }

  juntarFotos(id: string, arquivos: string[]): Promise<ProdutoDoPainel> { return chamarApi('POST', `/painel/produtos/${encodeURIComponent(id)}/fotos`, { arquivos }) }

  preverImportacao(planilha: File, criarDepartamentos: boolean): Promise<Importacao> {
    return chamarApi('POST', `/painel/importacao/previa?departamentos=${criarDepartamentos ? 'criar' : ''}`, planilha)
  }

  importar(planilha: File, criarDepartamentos: boolean, assinatura: string): Promise<Importacao> {
    return chamarApi('POST', `/painel/importacao?departamentos=${criarDepartamentos ? 'criar' : ''}&assinatura=${assinatura}`, planilha)
  }

  obterEstoque(texto: string, soBaixo: boolean): Promise<LinhaDoEstoque[]> {
    return chamarApi('GET', `/painel/estoque?${new URLSearchParams({ q: texto, baixo: soBaixo ? '1' : '' }).toString()}`)
  }

  obterEstoqueDoSku(sku: string): Promise<EstoqueDoPainel> { return chamarApi('GET', `/painel/estoque/${encodeURIComponent(sku)}`) }

  ajustarEstoque(sku: string, saldoVisto: number, saldo: number, motivo: string): Promise<EstoqueDoPainel> {
    return chamarApi('PUT', `/painel/estoque/${encodeURIComponent(sku)}`, { saldoVisto, saldo, motivo })
  }

  obterDepartamentos(): Promise<DepartamentoDoPainel[]> { return chamarApi('GET', '/painel/departamentos') }

  salvarDepartamento(departamento: DepartamentoDoPainel): Promise<void> {
    return departamento.id
      ? chamarApi('PUT', `/painel/departamentos/${encodeURIComponent(departamento.id)}`, departamento)
      : chamarApi('POST', '/painel/departamentos', departamento)
  }

  excluirDepartamento(id: string): Promise<void> { return chamarApi('DELETE', `/painel/departamentos/${encodeURIComponent(id)}`) }

  obterMensagens(): Promise<MensagemRecebida[]> { return chamarApi('GET', '/painel/mensagens') }

  marcarMensagem(id: number, respondida: boolean): Promise<void> { return chamarApi('PUT', `/painel/mensagens/${id}`, { respondida }) }

  excluirMensagem(id: number): Promise<void> { return chamarApi('DELETE', `/painel/mensagens/${id}`) }

  obterBanners(): Promise<BannerDoPainel[]> { return chamarApi('GET', '/painel/banners') }

  salvarBanner(banner: DadosDoBanner): Promise<void> {
    return banner.id ? chamarApi('PUT', `/painel/banners/${encodeURIComponent(banner.id)}`, banner) : chamarApi('POST', '/painel/banners', banner)
  }

  excluirBanner(id: string): Promise<void> { return chamarApi('DELETE', `/painel/banners/${encodeURIComponent(id)}`) }

  ordenarBanners(ids: string[]): Promise<void> { return chamarApi('PUT', '/painel/ordem-dos-banners', { ids }) }

  obterVitrines(): Promise<Vitrines> { return chamarApi('GET', '/painel/vitrines') }

  salvarVitrines(novidades: string[], maisVendidos: string[], comoComprar: boolean): Promise<void> {
    return chamarApi('PUT', '/painel/vitrines', { novidades, maisVendidos, comoComprar })
  }

  obterRegras(): Promise<Regras> { return chamarApi('GET', '/painel/regras') }

  salvarRegras(regras: DadosDasRegras): Promise<void> { return chamarApi('PUT', '/painel/regras', regras) }

  obterContato(): Promise<DadosDeContato> { return chamarApi('GET', '/painel/contato') }

  salvarContato(contato: DadosDeContato): Promise<void> { return chamarApi('PUT', '/painel/contato', contato) }

  obterTextos(): Promise<Textos> { return chamarApi('GET', '/painel/textos') }

  salvarTexto(id: string, corpo: string): Promise<void> { return chamarApi('PUT', `/painel/textos/${encodeURIComponent(id)}`, { corpo }) }

  obterTermos(): Promise<TermoBuscado[]> { return chamarApi('GET', '/painel/termos') }

  ocultarTermo(texto: string, oculto: boolean): Promise<void> { return chamarApi('PUT', '/painel/termos', { texto, oculto }) }

  conferirServicos(): Promise<Servicos> { return chamarApi('GET', '/painel/servicos') }
}
