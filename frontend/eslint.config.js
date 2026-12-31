import js from '@eslint/js'
import hooks from 'eslint-plugin-react-hooks'
import ts from 'typescript-eslint'

const proibir = (...pastas) => ({
  'no-restricted-imports': ['error', { patterns: pastas.map((pasta) => ({ group: [`**/${pasta}/**`], message: 'Esta camada não pode depender dessa. Veja docs/arquitetura.md.' })) }],
})

export default ts.config(
  { ignores: ['dist'] },
  js.configs.recommended,
  ts.configs.strict,
  hooks.configs.flat['recommended-latest'],
  { files: ['src/domain/**'], rules: proibir('application', 'infrastructure', 'interface') },
  { files: ['src/application/**'], rules: proibir('infrastructure', 'interface') },
  { files: ['src/interface/page/**', 'src/interface/widget/**'], ignores: ['**/*.test.tsx'], rules: proibir('infrastructure') },
)
