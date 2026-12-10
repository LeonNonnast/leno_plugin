// Laden mit vorgetäuschtem git, leno und Dateisystem.
import assert from 'node:assert/strict'
import { test } from 'node:test'

import type { LenoRun } from '../../claude-mod/hooks/model'
import { classifyExec, isRelevant, load } from '../src/load'
import type { Deps } from '../src/load'

const DATA = JSON.stringify({ format: 'leno.objects/1', types: ['adr'], objects: [{ type: 'adr', id: 'ADR-1', title: 'A', path: 'a.md', line: 1 }] })

function fake(leno: LenoRun, preview?: string): Deps & { calls: string[] } {
  const calls: string[] = []
  return {
    calls,
    exec: async (cmd, args, cwd) => {
      calls.push(`${cmd} ${args.join(' ')} @${cwd}`)
      return cmd === 'git' ? { kind: 'done', exitCode: 0, stdout: '/repo\n', isTruncated: false } : leno
    },
    readFile: async file => (file === '/repo/smr/contract/objects.preview.json' ? preview : undefined),
  }
}

test('execFile-Fehler werden richtig eingeordnet', () => {
  assert.deepEqual(classifyExec(null, 'x'), { kind: 'done', exitCode: 0, stdout: 'x', isTruncated: false })
  assert.deepEqual(classifyExec({ code: 'ENOENT' }, ''), { kind: 'absent' })
  assert.deepEqual(classifyExec({ killed: true, signal: 'SIGTERM' }, ''), { kind: 'timeout' })
  assert.deepEqual(classifyExec({ code: 2 }, ''), { kind: 'done', exitCode: 2, stdout: '', isTruncated: false })
  assert.deepEqual(classifyExec({ code: 'ERR_CHILD_PROCESS_STDIO_MAXBUFFER' }, ''), { kind: 'done', exitCode: 0, stdout: '', isTruncated: true })
})

test('leno liefert: Daten aus leno, leno läuft in der Repo-Wurzel', async () => {
  const d = fake({ kind: 'done', exitCode: 0, stdout: DATA, isTruncated: false })
  const r = await load(d, '/repo/cli')
  assert.equal(r.root, '/repo')
  assert.equal(r.view?.isPreview, false)
  assert.deepEqual(d.calls, ['git rev-parse --show-toplevel @/repo/cli', 'leno objects --json @/repo'])
})

test('leno fehlt oder kennt den Befehl nicht: Vorschau, als Vorschau gekennzeichnet', async () => {
  for (const leno of [{ kind: 'absent' }, { kind: 'done', exitCode: 2, stdout: '', isTruncated: false }] as LenoRun[]) {
    const r = await load(fake(leno, DATA), '/repo')
    assert.equal(r.view?.isPreview, true)
  }
})

test('leno antwortet unbrauchbar: Hinweis statt Vorschau', async () => {
  const cases: LenoRun[] = [
    { kind: 'timeout' },
    { kind: 'done', exitCode: 1, stdout: '', isTruncated: false },
    { kind: 'done', exitCode: 0, stdout: 'kaputt', isTruncated: false },
    { kind: 'done', exitCode: 0, stdout: DATA, isTruncated: true },
  ]
  for (const leno of cases) {
    const r = await load(fake(leno, DATA), '/repo')
    assert.equal(r.view, undefined)
    assert.match(r.problem ?? '', /^leno hat keine lesbare Übersicht geliefert/)
  }
})

test('weder leno noch Vorschau: verständlicher Hinweis', async () => {
  const r = await load(fake({ kind: 'absent' }), '/repo')
  assert.match(r.problem ?? '', /noch keine Übersicht/)
})

test('Beobachtet werden nur Konzepte, docs und die Vorschau', () => {
  for (const ok of ['CONCEPT.md', 'cli/CONCEPT.md', 'docs/features/a.md', 'cli/docs/intents/I-0002.md', 'smr/contract/objects.preview.json']) assert.ok(isRelevant(ok), ok)
  for (const no of ['node_modules/x/docs/a.md', '.git/docs/a.md', 'smr/vscode/package.json', 'README.md', 'smr/vscode/node_modules/CONCEPT.md']) assert.ok(!isRelevant(no), no)
})
