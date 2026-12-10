// Reiter „Arbeit“: Platzhalter, der Inhalt folgt mit I-0006.

import { placeholder } from './tab'
import type { Tab } from './tab'

export const work: Tab = {
  key: 'work',
  label: 'Arbeit',
  render: c => placeholder(c, 'Arbeit und Fortschritt', 'I-0006'),
}
