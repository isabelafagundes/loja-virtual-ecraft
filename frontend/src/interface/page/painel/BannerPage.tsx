import { useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router'
import { type BannerDoPainel, bannerVazio, type DadosDoBanner, deCampoDeData, paraCampoDeData } from '../../../domain/conteudo-do-painel'
import type { DepartamentoDoPainel } from '../../../domain/painel'
import { enderecoDaFoto } from '../../../domain/vitrine'
import { useModulo } from '../../configuration/module/app.module'
import { rota } from '../../configuration/routes/rota'
import { useFormularioDoPainel } from '../../util/use-formulario-do-painel'
import { usePainel } from '../../util/use-painel'
import { Vazio } from '../../widget/estado/Vazio'
import { Campo } from '../../widget/formulario/Campo'
import { ErroDoGrupo } from '../../widget/formulario/ErroDoGrupo'
import { Carregado } from '../../widget/painel/Carregado'
import { EnviarFotos } from '../../widget/painel/EnviarFotos'
import { Salvar } from '../../widget/painel/Salvar'

export function BannerPage() {
  const { id = 'novo' } = useParams()
  const { painel, painelService } = useModulo()
  const banners = usePainel(painel.banners, 'banners', () => painelService.obterBanners())
  const departamentos = usePainel(painel.departamentos, 'departamentos', () => painelService.obterDepartamentos())
  return (
    <>
      <Link className="link" to={rota.painel.paginaInicial}>Voltar para a página inicial da loja</Link>
      <Carregado recurso={departamentos}>{(deptos) => (
        <Carregado recurso={banners}>{(todos) => {
          const atual = id === 'novo' ? bannerVazio : todos.find((banner) => banner.id === id)
          if (!atual) return <Vazio principal titulo="Não achamos este banner" texto="Ele pode ter sido excluído."><title>Banner — Painel eCraft</title></Vazio>
          return <Editar key={JSON.stringify(atual)} atual={atual} departamentos={deptos} />
        }}</Carregado>
      )}</Carregado>
    </>
  )
}

function Editar({ atual, departamentos }: { atual: DadosDoBanner | BannerDoPainel; departamentos: DepartamentoDoPainel[] }) {
  const { painelService } = useModulo()
  const navegar = useNavigate()
  const paginas = [
    ...departamentos.map(({ id, nome }) => ({ nome, destino: rota.departamento(id) })),
    { nome: 'Novidades', destino: rota.novidades }, { nome: 'Saldão', destino: rota.saldao }, { nome: 'Todos os produtos', destino: rota.produtos },
  ]
  const [outra, setOutra] = useState(atual.destino !== '' && !paginas.some(({ destino }) => destino === atual.destino))
  const [excluindo, setExcluindo] = useState(false)
  const { dados, trocar, gravar, formulario, erros, conferir, ...envio } = useFormularioDoPainel(atual)
  const { etiqueta, titulo, destaque, texto, textoBotao, destino, foto, descricaoFoto, focoX, ativo, inicio, fim } = dados
  const nome = atual.titulo || 'Novo banner'
  const voltar = () => navegar(rota.painel.paginaInicial)
  return (
    <>
      <title>{`${nome} — Painel eCraft`}</title>
      <h1 className="titulo-tela">{nome}</h1>
      <form ref={formulario} className="cadastro estreito" noValidate onSubmit={(evento) => {
        evento.preventDefault()
        const achados: Record<string, string> = {}
        if (!foto) achados.foto = 'Escolha uma foto para o banner.'
        else if (!descricaoFoto.trim()) achados.descricaoFoto = 'Conte o que aparece na foto.'
        if (!titulo.trim()) achados.titulo = 'Escreva o título.'
        if (!textoBotao.trim()) achados.textoBotao = 'Escreva o texto do botão. Exemplo: Ver os stencils'
        if (!destino.trim()) achados.destino = 'Escolha para onde o botão leva.'
        if (conferir(achados)) gravar(() => painelService.salvarBanner(dados), voltar)
      }}>
        <fieldset className="cartao-form">
          <legend>Foto</legend>
          {foto && <img className="previa-banner" src={enderecoDaFoto(foto)} alt="Como a foto aparece no celular" width="300" height="300" style={{ objectPosition: `${focoX}% 40%` }} />}
          <EnviarFotos rotulo={foto ? 'Trocar a foto' : 'Escolher a foto'} receber={({ arquivo }) => { trocar({ foto: arquivo }, 'foto') }} />
          <ErroDoGrupo id="foto-erro" texto={erros.foto} />
          <p className="campo-dica">Prefira uma foto larga, com 1200 pontos ou mais.</p>
          {foto && (
            <div className="form">
              <div className="campo">
                <label htmlFor="focoX">Parte da foto que aparece no celular</label>
                <p className="campo-dica" id="focoX-dica">No celular, os lados são cortados. Arraste até mostrar o mais importante.</p>
                <input id="focoX" type="range" min="0" max="100" step="5" value={focoX} aria-describedby="focoX-dica" aria-valuetext={`${focoX}% da esquerda para a direita`} onChange={({ target }) => { trocar({ focoX: Number(target.value) }, 'focoX') }} />
              </div>
              <Campo nome="descricaoFoto" rotulo="O que aparece na foto" dica="É lido para quem não enxerga. Exemplo: Mulher pintando um pano de copa" maximo={200} valor={descricaoFoto} erro={erros.descricaoFoto} mudar={(nova) => { trocar({ descricaoFoto: nova }, 'descricaoFoto') }} />
            </div>
          )}
        </fieldset>
        <fieldset className="cartao-form">
          <legend>O que está escrito</legend>
          <div className="form">
            <Campo nome="etiqueta" rotulo="Etiqueta pequena" opcional dica="Exemplo: Novidade" maximo={40} valor={etiqueta} erro={erros.etiqueta} mudar={(nova) => { trocar({ etiqueta: nova }, 'etiqueta') }} />
            <Campo nome="titulo" rotulo="Título" maximo={80} valor={titulo} erro={erros.titulo} mudar={(novo) => { trocar({ titulo: novo }, 'titulo') }} />
            <Campo nome="destaque" rotulo="Fim do título, em outra cor" opcional maximo={80} valor={destaque} erro={erros.destaque} mudar={(novo) => { trocar({ destaque: novo }, 'destaque') }} />
            <Campo nome="texto" rotulo="Frase" opcional maximo={200} valor={texto} erro={erros.texto} mudar={(novo) => { trocar({ texto: novo }, 'texto') }} />
            <Campo nome="textoBotao" rotulo="Texto do botão" maximo={40} valor={textoBotao} erro={erros.textoBotao} mudar={(novo) => { trocar({ textoBotao: novo }, 'textoBotao') }} />
            <div className="campo">
              <label htmlFor="pagina">Para onde o botão leva</label>
              <select id="pagina" value={outra ? 'outra' : destino} aria-invalid={!outra && erros.destino ? true : undefined} aria-describedby="pagina-erro" onChange={({ target }) => {
                setOutra(target.value === 'outra')
                trocar({ destino: target.value === 'outra' ? '' : target.value }, 'destino')
              }}>
                <option value="">Escolha a página</option>
                {paginas.map((pagina) => <option key={pagina.destino} value={pagina.destino}>{pagina.nome}</option>)}
                <option value="outra">Outra página da loja</option>
              </select>
              <ErroDoGrupo id="pagina-erro" texto={outra ? undefined : erros.destino} />
            </div>
            {outra && <Campo nome="destino" rotulo="Endereço da página" dica="Abra a página na loja e copie o endereço." maximo={255} valor={destino} erro={erros.destino} mudar={(novo) => {
              // Colar o endereço inteiro também serve.
              trocar({ destino: novo.startsWith(`${location.origin}/`) ? novo.slice(location.origin.length) : novo }, 'destino')
            }} />}
          </div>
        </fieldset>
        <fieldset className="cartao-form">
          <legend>Quando aparece</legend>
          <label className="marcar"><input type="checkbox" checked={ativo} onChange={({ target }) => { trocar({ ativo: target.checked }) }} />Mostrar na loja</label>
          <p className="campo-dica">As datas são opcionais, no horário de Brasília.</p>
          <div className="form">
            <div className="campo meio"><label htmlFor="inicio">Começa em</label><input id="inicio" type="datetime-local" value={paraCampoDeData(inicio)} onChange={({ target }) => { trocar({ inicio: deCampoDeData(target.value) }, 'fim') }} /></div>
            <div className="campo meio"><label htmlFor="fim">Termina em</label><input id="fim" type="datetime-local" value={paraCampoDeData(fim)} aria-invalid={erros.fim ? true : undefined} aria-describedby="fim-erro" onChange={({ target }) => { trocar({ fim: deCampoDeData(target.value) }, 'fim') }} /><ErroDoGrupo id="fim-erro" texto={erros.fim} /></div>
          </div>
        </fieldset>
        <Salvar {...envio}>
          {atual.id && !excluindo && <button className="link" type="button" onClick={() => { setExcluindo(true) }}>Excluir o banner</button>}
          {excluindo && (
            <div className="acoes-painel" role="group" aria-label="Excluir este banner?">
              <button className="btn" type="button" autoFocus disabled={envio.enviando} onClick={() => { gravar(() => painelService.excluirBanner(atual.id), voltar) }}>Sim, excluir o banner</button>
              <button className="btn btn--sec" type="button" onClick={() => { setExcluindo(false) }}>Cancelar</button>
            </div>
          )}
        </Salvar>
      </form>
    </>
  )
}
