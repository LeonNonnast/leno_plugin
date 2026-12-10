// Reihenfolge der Reiter; Taste 1 bis 6 wählt nach dieser Liste. Ein neuer Reiter ist eine Datei
// und eine Zeile hier.

import { architecture } from './architecture'
import { files } from './files'
import { start } from './start'
import type { Tab } from './tab'
import { work } from './work'
import { workflows } from './workflows'
import { worktrees } from './worktrees'

export const TABS: readonly Tab[] = [start, architecture, work, files, worktrees, workflows]

/** Reiter nach ← oder →, ringsum. */
export function stepTab(at: number, key: 'left' | 'right'): number {
  const n = TABS.length
  return (((at + (key === 'left' ? -1 : 1)) % n) + n) % n
}
