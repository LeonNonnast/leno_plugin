// Bündelt die Ansicht samt gemeinsamem Modell (../claude-mod/hooks/model.ts) zu dist/extension.js.
//   node build.mjs          # Extension bauen
//   node build.mjs --test   # zusätzlich die Tests nach out/test bauen
import { readdirSync } from 'node:fs'
import * as esbuild from 'esbuild'

const common = { bundle: true, platform: 'node', format: 'cjs', target: 'node20', logLevel: 'warning', tsconfig: 'tsconfig.json' }

await esbuild.build({ ...common, entryPoints: ['src/extension.ts'], external: ['vscode'], outfile: 'dist/extension.js' })
if (process.argv.includes('--test')) {
  const tests = readdirSync('test').filter(f => f.endsWith('.test.ts')).map(f => `test/${f}`)
  await esbuild.build({ ...common, entryPoints: tests, outdir: 'out/test' })
}
