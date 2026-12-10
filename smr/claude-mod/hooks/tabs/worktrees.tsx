// Reiter „Worktrees“: Platzhalter, der Inhalt folgt mit I-0009.

import { placeholder } from './tab'
import type { Tab } from './tab'

export const worktrees: Tab = {
  key: 'worktrees',
  label: 'Worktrees',
  render: c => placeholder(c, 'Der Blick auf die Worktrees', 'I-0009'),
}
