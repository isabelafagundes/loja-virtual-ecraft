import type { Banner, Contato, Departamento, DetalheProduto, ResumoProduto, Vantagens } from '../../../domain/vitrine'

export const vantagens: Vantagens = { freteGratisMinimoCentavos: 10000, freteGratisNoBrasil: true, parcelamentoMinimoCentavos: 10000, parcelasMaximas: 3, formas: ['pix', 'cartao', 'boleto', 'saldo'] }

export const contato: Contato = { whatsapp: '', whatsappFormatado: '', email: '', horario: '', razaoSocial: '', cnpj: '', endereco: '' }

export const departamentos: Departamento[] = [
  { id: 'stencils', nome: 'Stencils', frase: 'Feitos por nós.', foto: 'depto-stencils.webp', subdepartamentos: [{ id: 'baby', nome: 'Baby' }, { id: 'centro', nome: 'Centro' }] },
  { id: 'canetas', nome: 'Canetas de tecido', frase: 'Para escrever no tecido.', foto: 'depto-canetas.webp', subdepartamentos: [] },
]

const aVista = (precoCentavos: number) => ({ precoCentavos, parcelamento: { vezes: 1, valorCentavos: precoCentavos } })
const semSelo = { saldao: false, novo: false, semEstoque: false }

export const produtos: ResumoProduto[] = [
  { endereco: 'flores-do-campo', titulo: 'Stencil Flores do Campo, 20 x 20 cm', foto: { arquivo: 'stencil-flores-campo.webp', descricao: 'Stencil de flores' }, ...aVista(2490), ...semSelo, novo: true },
  { endereco: 'cisnes', titulo: 'Stencil Cisnes, 20 x 20 cm', foto: { arquivo: 'stencil-cisnes.webp', descricao: 'Stencil de cisnes' }, ...aVista(1590), ...semSelo, saldao: true },
  { endereco: 'colecao', titulo: 'Coleção Stencils, 4 peças', foto: { arquivo: 'stencil-colecao.webp', descricao: 'Quatro stencils' }, precoCentavos: 12990, parcelamento: { vezes: 3, valorCentavos: 4330 }, ...semSelo },
  { endereco: 'caneta-rosa', titulo: 'Caneta para tecido, rosa', foto: { arquivo: 'produto-caneta-rosa.webp', descricao: 'Caneta rosa' }, ...aVista(1490), ...semSelo, semEstoque: true },
]

export const banners: Banner[] = [
  { etiqueta: 'Novidade', titulo: 'Stencils feitos por nós, para o', destaque: 'seu próximo projeto', texto: 'Feitos aqui.', textoBotao: 'Ver os stencils', destino: '/departamento/stencils', foto: { arquivo: 'banner-pano-de-copa.webp', descricao: 'Mulher pintando' }, focoX: 70 },
  { etiqueta: '', titulo: 'Para cada traço,', destaque: 'o pincel certo', texto: '', textoBotao: 'Ver os pincéis', destino: '/departamento/pinceis', foto: { arquivo: 'banner-jogo-americano.webp', descricao: 'Mulher com pincel' }, focoX: 76 },
]

export const detalhe: DetalheProduto = {
  endereco: 'flores-do-campo', codigo: 'ST-1', nome: 'Stencil Flores do Campo', titulo: 'Stencil Flores do Campo, 20 x 20 cm', marca: 'eCraft',
  descricao: 'Flores para o seu pano de copa.\n\nLava e usa de novo.', departamentos: ['stencils'], rotuloOpcao: 'Tamanho',
  opcoes: [
    { sku: 'ST-1-15', nome: '15 x 15 cm', ...aVista(1890), disponivel: 3, ultimas: true, principal: false },
    { sku: 'ST-1-20', nome: '20 x 20 cm', ...aVista(2490), disponivel: 12, ultimas: false, principal: true },
    { sku: 'ST-1-30', nome: '30 x 30 cm', ...aVista(3290), disponivel: 0, ultimas: false, principal: false },
  ],
  fotos: [{ arquivo: 'stencil-flores-campo.webp', descricao: 'Stencil de flores' }, { arquivo: 'stencil-cisnes.webp', descricao: 'Detalhe do corte' }],
  caracteristicas: [{ nome: 'Material', valor: 'Acetato' }], saldao: false, novo: true, diasParaPostar: 2, relacionados: produtos.slice(1, 3),
}
