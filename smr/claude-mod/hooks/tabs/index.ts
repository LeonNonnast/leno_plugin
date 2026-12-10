// Reihenfolge der Reiter; die Tasten 1 bis 8 wählen nach dieser Liste. Ein neuer Reiter ist eine Datei
// und eine Zeile hier.

import { architecture } from './architecture'
import { changelog } from './changelog'
import { files } from './files'
import { inbox } from './inbox'
import { start } from './start'
import type { Tab } from './tab'
import { work } from './work'
import { workflows } from './workflows'
import { worktrees } from './worktrees'

export const TABS: readonly Tab[] = [start, architecture, work, changelog, files, worktrees, workflows, inbox]

/** Index des Reiters mit diesem Schlüssel; -1, wenn es ihn nicht gibt. */
export const tabIndex = (key: string): number => TABS.findIndex(t => t.key === key)

/** Reiter nach ← oder →, ringsum. */
export function stepTab(at: number, key: 'left' | 'right'): number {
  const n = TABS.length
  return (((at + (key === 'left' ? -1 : 1)) % n) + n) % n
}
