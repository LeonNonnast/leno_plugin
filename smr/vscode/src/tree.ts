// Baumknoten der Explorer-Ansicht, ohne VS-Code-API, damit sie ohne Editor testbar sind.
// Kennzahlen, Gruppen und Texte kommen aus demselben Modell wie im Claude-Code-Mod.

import * as path from 'node:path'

import { safePath } from '../../claude-mod/hooks/model'
import type { Row, Target, View } from '../../claude-mod/hooks/model'

export interface Node {
  id: string
  label: string
  description?: string
  tooltip?: string
  icon?: string
  target?: Target
  children: Node[]
}

const GROUP_ICON: Record<string, string> = {
  concepts: 'compass',
  features: 'checklist',
  adrs: 'law',
  work: 'tools',
  hints: 'warning',
}

function rowIcon(r: Row): string {
  if (r.key.startsWith('task:')) return 'circle-outline'
  if (r.tone === 'warning') return 'question'
  if (r.tone === 'success') return 'pass'
  return 'file'
}

/** Die oberste Ebene: eine Gruppe je Objektart, Tasks unter ihrem Intent. */
export function treeOf(v: View): Node[] {
  return v.groups.map(g => {
    const children: Node[] = []
    for (const r of g.rows) {
      const node: Node = {
        id: r.key,
        label: r.text,
        ...(r.note ? { description: r.note, tooltip: `${r.text}\n${r.note}` } : {}),
        icon: rowIcon(r),
        ...(r.target ? { target: r.target } : {}),
        children: [],
      }
      const parent = children.at(-1)
      if ((r.indent ?? 0) > 0 && parent) parent.children.push(node)
      else children.push(node)
    }
    return { id: `group:${g.key}`, label: g.title, description: String(children.length), icon: GROUP_ICON[g.key] ?? 'folder', children }
  })
}

/** Kopfzeile über dem Baum: die Kennzahlen, bei Vorschau-Daten mit Hinweis. */
export function messageOf(v: View): string {
  const kpis = v.kpis.map(k => `${k.value} ${k.label}`).join(' · ')
  return v.isPreview ? `Vorschau (vorab erzeugt) · ${kpis}` : kpis
}

/** Absoluter Pfad eines Ziels, nur wenn er nach dem Auflösen unter der Wurzel liegt. */
export function resolveInside(root: string, rel: string): string | undefined {
  if (!safePath(rel)) return undefined
  const abs = path.resolve(root, rel)
  const back = path.relative(root, abs)
  if (!back || back.startsWith('..') || path.isAbsolute(back)) return undefined
  return abs
}

/** Was ein Baumeintrag in VS Code zeigt und tut, als reine Daten. */
export interface ItemSpec {
  label: string
  description?: string
  tooltip?: string
  icon?: string
  collapsible: 'none' | 'collapsed' | 'expanded'
  open?: { file: string; line: number }
}

export function itemOf(node: Node, root: string | undefined): ItemSpec {
  const isGroup = node.id.startsWith('group:')
  const collapsible = node.children.length ? (isGroup ? 'expanded' : 'collapsed') : 'none'
  const file = node.target && root ? resolveInside(root, node.target.path) : undefined
  return {
    label: node.label,
    ...(node.description ? { description: node.description } : {}),
    ...(node.tooltip ? { tooltip: node.tooltip } : {}),
    ...(node.icon ? { icon: node.icon } : {}),
    collapsible,
    ...(file && node.target ? { open: { file, line: Math.max(0, node.target.line - 1) } } : {}),
  }
}
