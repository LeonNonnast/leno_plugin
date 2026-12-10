// Reiter „Architektur“: Platzhalter, der Inhalt folgt mit I-0007.

import { placeholder } from './tab'
import type { Tab } from './tab'

export const architecture: Tab = {
  key: 'architecture',
  label: 'Architektur',
  render: c => placeholder(c, 'Die Architektur in zwei Ebenen', 'I-0007'),
}
