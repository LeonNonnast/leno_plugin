// Baum, Einträge und Klickziele der Explorer-Ansicht, ohne VS-Code-Laufzeit.
import assert from 'node:assert/strict'
import { readFileSync } from 'node:fs'
import { test } from 'node:test'

import { parseObjects, previewOf, viewOf } from '../../claude-mod/hooks/model'
import { itemOf, messageOf, resolveInside, treeOf } from '../src/tree'

const SAMPLE = {
  format: 'leno.objects/1',
  types: ['concept', 'feature', 'adr', 'intent'],
  objects: [
    { type: 'intent', id: 'I-0002', title: 'Übersicht', path: 'i.md', line: 1, status: 'in_progress', tasks: [{ id: 'T2', title: 'Mod', status: 'open', line: 12 }] },
    { type: 'adr', id: 'ADR-0001', title: 'Eine CLI', path: 'a.md', line: 1, status: 'vorgeschlagen' },
    { type: 'adr', id: 'ADR-0009', title: 'Böse', path: '../../etc/passwd', line: 1 },
  ],
  findings: [],
}
const view = () => viewOf(parseObjects(JSON.stringify(SAMPLE)).objects!)

test('Tasks hängen unter ihrem Intent, ein Klick führt zur Zeile der Task', () => {
  const tree = treeOf(view())
  const work = tree.find(n => n.id === 'group:work')!
  assert.equal(work.label, 'Offene Arbeit')
  assert.equal(work.description, '1')
  assert.equal(work.children[0]?.label, 'I-0002 Übersicht')
  assert.deepEqual(work.children[0]?.children[0]?.target, { path: 'i.md', line: 12 })
  assert.equal(tree.find(n => n.id === 'group:adrs')?.children[0]?.icon, 'question')
})

test('Kopfzeile: Vorschau nur, wenn isPreview gesetzt ist', () => {
  assert.doesNotMatch(messageOf(view()), /Vorschau/)
  const o = previewOf(JSON.stringify(SAMPLE)).objects!
  assert.match(messageOf(viewOf(o)), /^Vorschau \(vorab erzeugt\) · 0 Vorhaben · 0 Features · 2 Entscheidungen · 1 offene Arbeit/)
})

test('Pfade: nur unter der Wurzel, nie mit .. oder absolut', () => {
  assert.equal(resolveInside('/repo', 'cli/a.md'), '/repo/cli/a.md')
  for (const bad of ['../x.md', 'a/../../x.md', '/etc/passwd', 'C:/x', '', '.']) assert.equal(resolveInside('/repo', bad), undefined, bad)
})

test('Eintrag: Gruppe aufgeklappt, Intent zugeklappt, Klick öffnet Datei an der Zeile (0-basiert)', () => {
  const tree = treeOf(view())
  const work = tree.find(n => n.id === 'group:work')!
  assert.equal(itemOf(work, '/repo').collapsible, 'expanded')
  const intent = work.children[0]!
  assert.equal(itemOf(intent, '/repo').collapsible, 'collapsed')
  assert.deepEqual(itemOf(intent.children[0]!, '/repo').open, { file: '/repo/i.md', line: 11 })
  assert.equal(itemOf(intent, undefined).open, undefined)
})

test('Eintrag mit unzulässigem Pfad öffnet nichts', () => {
  const bad = treeOf(view()).find(n => n.id === 'group:adrs')!.children[1]!
  assert.equal(bad.label, 'ADR-0009 Böse')
  assert.equal(itemOf(bad, '/repo').open, undefined)
})

test('Die Ausgabe von leno für das Beispiel-Repo der CLI ergibt einen vollständigen Baum', () => {
  const text = readFileSync(new URL('../../../../cli/internal/objects/testdata/repo.golden.json', `file://${__filename}`), 'utf8')
  const tree = treeOf(viewOf(parseObjects(text).objects!))
  assert.deepEqual(tree.map(n => n.label), ['Vorhaben', 'Features', 'Entscheidungen', 'Offene Arbeit', 'Prüfmeldungen'])
  for (const group of tree) for (const n of group.children) assert.ok(itemOf(n, '/repo').open, `${n.label} ohne Ziel`)
})

test('model.ts bleibt frei von Engine- und Editor-Imports', () => {
  const src = readFileSync(new URL('../../../claude-mod/hooks/model.ts', `file://${__filename}`), 'utf8')
  const imports = [...src.matchAll(/^\s*(import|export)\s+(type\s+)?[^'"\n]*?from\s+['"]([^'"]+)['"]/gm)]
  assert.ok(imports.length > 0)
  for (const m of imports) {
    const isRelative = m[3]!.startsWith('./') || m[3]!.startsWith('../')
    assert.ok(isRelative, `Import aus „${m[3]}“ ist nicht erlaubt`)
  }
  assert.doesNotMatch(src, /\brequire\s*\(|\bimport\s*\(/)
  assert.doesNotMatch(src, /^\s*import\s+['"]/m)
})
