// MySQL só deste projeto: sem serviço do Windows e acessível apenas neste computador.
// Uso: node banco.mjs iniciar | parar
import { spawn, spawnSync } from 'node:child_process'
import { randomBytes } from 'node:crypto'
import { appendFileSync, existsSync, mkdirSync, openSync, readFileSync, rmSync, writeFileSync } from 'node:fs'
import { connect } from 'node:net'
import { join } from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'

const PORTA = 3307
const raiz = fileURLToPath(new URL('.', import.meta.url))
const pasta = join(raiz, '.banco')
const dados = join(pasta, 'dados')
const arquivoAcesso = join(pasta, 'acesso.json')
const registro = join(pasta, 'mysql.log')
const arquivoPid = join(pasta, 'mysql.pid')

const programa = (nome) => {
  const pastas = [process.env.MYSQL_BIN, 'C:/Program Files/MySQL/MySQL Server 8.4/bin']
  const achada = pastas.find((bin) => bin && existsSync(join(bin, `${nome}.exe`)))
  // Fora do Windows, conta com o MySQL no PATH.
  return achada ? join(achada, `${nome}.exe`) : nome
}

/** Endereços de conexão. O usuário de teste não enxerga o banco de desenvolvimento. */
export const conexoes = () => {
  if (!existsSync(arquivoAcesso)) throw new Error('O banco ainda não foi criado. Rode: node banco.mjs iniciar')
  const { ecraft, teste } = JSON.parse(readFileSync(arquivoAcesso, 'utf8'))
  const montar = (usuario, senha, banco) => `${usuario}:${senha}@tcp(127.0.0.1:${PORTA})/${banco}`
  return {
    desenvolvimento: montar('ecraft', ecraft, 'ecraft'),
    teste: montar('ecraft_teste', teste, 'ecraft_teste'),
    e2e: montar('ecraft_teste', teste, 'ecraft_teste_e2e'),
  }
}

const respondendo = () => new Promise((resolver) => {
  const conexao = connect(PORTA, '127.0.0.1')
  const fim = (resposta) => () => { conexao.destroy(); resolver(resposta) }
  conexao.once('connect', fim(true)).once('error', fim(false)).setTimeout(1000, fim(false))
})

const criar = () => {
  if (existsSync(dados)) throw new Error(`A pasta ${dados} existe sem o arquivo de acesso. Confira o que há nela antes de apagar.`)
  mkdirSync(pasta, { recursive: true })
  const senha = () => randomBytes(18).toString('hex')
  const acesso = { root: senha(), ecraft: senha(), teste: senha() }
  const roteiro = join(pasta, 'inicio.sql')
  // Cada comando em uma linha: é o que o --init-file entende.
  writeFileSync(roteiro, [
    `ALTER USER 'root'@'localhost' IDENTIFIED BY '${acesso.root}';`,
    'CREATE DATABASE ecraft;',
    'CREATE DATABASE ecraft_teste;',
    'CREATE DATABASE ecraft_teste_e2e;',
    `CREATE USER 'ecraft'@'localhost' IDENTIFIED BY '${acesso.ecraft}';`,
    `CREATE USER 'ecraft_teste'@'localhost' IDENTIFIED BY '${acesso.teste}';`,
    "GRANT ALL ON ecraft.* TO 'ecraft'@'localhost';",
    "GRANT ALL ON `ecraft\\_teste%`.* TO 'ecraft_teste'@'localhost';",
    '',
  ].join('\n'))
  try {
    const { status, stderr, error } = spawnSync(programa('mysqld'), ['--no-defaults', '--initialize-insecure', `--datadir=${dados}`, `--init-file=${roteiro}`], { encoding: 'utf8' })
    if (status !== 0) throw new Error(`Não consegui criar o banco: ${error?.message ?? stderr}`)
  } finally {
    rmSync(roteiro)
  }
  writeFileSync(arquivoAcesso, JSON.stringify(acesso, null, 2))
}

const preencherEnv = () => {
  const env = join(raiz, 'backend', '.env')
  if (existsSync(env) && /^\s*ECRAFT_BANCO=/m.test(readFileSync(env, 'utf8'))) return
  appendFileSync(env, `\nECRAFT_BANCO=${conexoes().desenvolvimento}\n`)
}

export const iniciar = async () => {
  if (!existsSync(arquivoAcesso)) criar()
  preencherEnv()
  if (await respondendo()) return
  const saida = openSync(registro, 'a')
  const processo = spawn(programa('mysqld'), [
    '--no-defaults', `--datadir=${dados}`, `--port=${PORTA}`, '--bind-address=127.0.0.1', `--pid-file=${arquivoPid}`, '--mysqlx=OFF', '--skip-log-bin',
  ], { detached: true, windowsHide: true, stdio: ['ignore', saida, saida] })
  let encerrou = false
  processo.once('error', () => { encerrou = true }).once('exit', () => { encerrou = true })
  processo.unref()
  for (let tentativa = 0; tentativa < 120 && !encerrou; tentativa++) {
    if (await respondendo()) return
    await pausar()
  }
  throw new Error(`O MySQL não iniciou. Veja ${registro}`)
}

const pausar = () => new Promise((resolver) => setTimeout(resolver, 250))

/** O MySQL para de atender antes de fechar os arquivos, e apaga o pid só no fim. */
const terminarDeFechar = async () => {
  for (let tentativa = 0; tentativa < 120 && existsSync(arquivoPid); tentativa++) await pausar()
  if (existsSync(arquivoPid)) throw new Error(`O MySQL não terminou de fechar. Veja ${registro}`)
}

const parar = async () => {
  if (!await respondendo()) return
  const { root } = JSON.parse(readFileSync(arquivoAcesso, 'utf8'))
  // A senha vai pelo ambiente, para não aparecer na lista de programas abertos.
  const { status, stderr } = spawnSync(programa('mysqladmin'), ['--no-defaults', '--protocol=tcp', '-h127.0.0.1', `-P${PORTA}`, '-uroot', 'shutdown'],
    { encoding: 'utf8', env: { ...process.env, MYSQL_PWD: root } })
  if (status !== 0) throw new Error(`Não consegui parar o MySQL: ${stderr}`)
  await terminarDeFechar()
}

if (process.argv[1] && import.meta.url === pathToFileURL(process.argv[1]).href) {
  const acao = { iniciar, parar }[process.argv[2]]
  if (!acao) {
    console.log('Uso: node banco.mjs iniciar | parar')
    process.exit(1)
  }
  try {
    await acao()
    console.log(process.argv[2] === 'iniciar' ? `MySQL no ar na porta ${PORTA}.` : 'MySQL parado.')
  } catch (erro) {
    console.error(erro.message)
    process.exit(1)
  }
}
