/** Ziel eines Klicks: Datei (relativ zum Repo, geprüft) und Zeile. */
export type Target = { path: string; line: number }

export type Row = {
  key: string
  text: string
  note?: string
  tone?: 'normal' | 'dim' | 'warning' | 'success'
  indent?: number
  target?: Target
}

export type Group = { key: string; title: string; rows: Row[] }

export type Kpi = { key: string; label: string; value: number }

/** Fertig aufbereitete Übersicht, wie Mod und VS-Code-Ansicht sie zeigen. */
export type View = {
  isPreview: boolean
  kpis: Kpi[]
  groups: Group[]
  /** Kurzfassung für die Statuszeile. */
  status: string
}

/** Ein Feature mit seinem Fortschritt (Reiter „Arbeit“). */
export type Bar = {
  key: string
  text: string
  /** Abgedeckte Kriterien; null, wenn es keine Kriterien gibt oder der Fortschritt unbekannt ist. */
  covered: number | null
  total: number
  note: string
  target?: Target
}

/** Ein Eintrag der Liste „Zu erledigen“. */
export type Todo = {
  key: string
  kind: 'decision' | 'task' | 'proposal' | 'finding'
  text: string
  /** Art und Ort in Alltagssprache. */
  note: string
  target?: Target
  /** Kennung des ADRs, das „annehmen“ annimmt; nur bei vorgeschlagenen Entscheidungen. */
  accept?: string
}

/** Inhalt des Reiters „Arbeit“. */
export type Work = { bars: Bar[]; todo: Todo[] }

/** Was der Mod zuletzt gelesen hat: die fertige Ansicht oder der Grund, warum es keine gibt. */
export type Loaded = {
  view?: View
  work?: Work
  problem?: string
}

declare module 'claude-code' {
  interface PluginState {
    'project-overview': { loaded: Shaped<Loaded | null>; root: string; tab: number; notice: string }
  }
}
