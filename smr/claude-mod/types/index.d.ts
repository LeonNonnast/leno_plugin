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

/** Was der Mod zuletzt gelesen hat: die fertige Ansicht oder der Grund, warum es keine gibt. */
export type Loaded = {
  view?: View
  problem?: string
}

declare module 'claude-code' {
  interface PluginState {
    'project-overview': { loaded: Shaped<Loaded | null>; root: string; tab: number }
  }
}
