// Reiter „Dateien“: Platzhalter, der Inhalt folgt mit I-0008.

import { placeholder } from './tab'
import type { Tab } from './tab'

export const files: Tab = {
  key: 'files',
  label: 'Dateien',
  render: c => placeholder(c, 'Die geänderten Dateien', 'I-0008'),
}
