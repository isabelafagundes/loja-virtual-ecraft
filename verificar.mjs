// Diz se o projeto está saudável. Uso: node verificar.mjs
import { spawn } from 'node:child_process'
import { fileURLToPath } from 'node:url'
import { conexoes, iniciar } from './banco.mjs'

const raiz = fileURLToPath(new URL('.', import.meta.url))
const binario = process.platform === 'win32' ? 'bin/loja.exe' : 'bin/loja'

/** falhaSeEscrever: o gofmt não falha, só lista os arquivos fora do formato. */
const passo = (nome, pasta, comando, falhaSeEscrever = false) => new Promise((resolver) => {
  const inicio = Date.now()
  let saida = ''
  const processo = spawn(comando, { cwd: raiz + pasta, shell: true })
  processo.stdout.on('data', (parte) => { saida += parte })
  processo.stderr.on('data', (parte) => { saida += parte })
  processo.on('close', (codigo) => {
    const passou = codigo === 0 && !(falhaSeEscrever && saida.trim())
    console.log(`${passou ? 'ok   ' : 'FALHA'} ${nome} (${((Date.now() - inicio) / 1000).toFixed(1)}s)`)
    if (!passou) console.log(saida)
    resolver(passou)
  })
})

await iniciar()
process.env.ECRAFT_BANCO_TESTE = conexoes().teste

const etapas = [
  // Não dependem um do outro, então rodam juntos.
  () => [
    passo('Go: formatação', 'backend', 'gofmt -l .', true),
    passo('Go: análise e testes', 'backend', 'go vet ./... && go test -shuffle=on ./...'),
    passo('Go: compilação', 'backend', `go build -o ${binario} ./cmd/loja`),
    passo('React: análise', 'frontend', 'npm run -s analise'),
    passo('React: unidade e integração', 'frontend', 'npm run -s teste'),
    passo('React: tipos e compilação', 'frontend', 'npm run -s build'),
    passo('E2E: tipos', 'e2e', 'npm run -s tipos'),
  ],
  () => [passo('E2E: celular e computador', 'e2e', 'npm run -s teste')],
]

for (const etapa of etapas) {
  if ((await Promise.all(etapa())).includes(false)) {
    console.log('\nHá falhas. A tarefa ainda não está pronta.')
    process.exit(1)
  }
}
console.log('\nTudo certo.')
