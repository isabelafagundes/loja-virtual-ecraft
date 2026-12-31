import type { DonoDaFoto, Importacao } from '../../../domain/importacao'
import type { Administrador, DadosDoProduto, DepartamentoDoPainel, EstoqueDoPainel, InicioDoPainel, LinhaDoEstoque, PainelService, ProdutoDoPainel, ProdutoNaLista, Situacao } from '../../../domain/painel'
import type { Foto } from '../../../domain/vitrine'
import { chamarApi } from './http-client'
import { prepararFoto } from './preparar-foto'

export class PainelApiService implements PainelService {
  obterInicio(): Promise<InicioDoPainel> { return chamarApi('GET', '/painel/inicio') }

  obterAdministradores(): Promise<Administrador[]> { return chamarApi('GET', '/painel/administradores') }

  cadastrarAdministrador(email: string, nome: string): Promise<void> { return chamarApi('POST', '/painel/administradores', { email, nome }) }

  removerAdministrador(email: string): Promise<void> { return chamarApi('DELETE', `/painel/administradores/${encodeURIComponent(email)}`) }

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
}
