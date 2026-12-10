// Reihenfolge der Reiter; die Tasten 1 bis 7 wählen nach dieser Liste. Ein neuer Reiter ist eine Datei
// und eine Zeile hier.

import { architecture } from './architecture'
import { changelog } from './changelog'
import { files } from './files'
import { start } from './start'
import type { Tab } from './tab'
import { work } from './work'
import { workflows } from './workflows'
import { worktrees } from './worktrees'

export const TABS: readonly Tab[] = [start, architecture, work, changelog, files, worktrees, workflows]

/** Reiter nach ← oder →, ringsum. */
export function stepTab(at: number, key: 'left' | 'right'): number {
  const n = TABS.length
  return (((at + (key === 'left' ? -1 : 1)) % n) + n) % n
}
