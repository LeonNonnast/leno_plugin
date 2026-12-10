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

/** Kennzahl; `labelOne` ist die Einzahl für den Wert 1 (fehlt sie, gilt `label`). */
export type Kpi = { key: string; label: string; labelOne?: string; value: number }

/** Fertig aufbereitete Übersicht, wie Mod und VS-Code-Ansicht sie zeigen. */
export type View = {
  isPreview: boolean
  kpis: Kpi[]
  groups: Group[]
  /** Kurzfassung für die Statuszeile. */
  status: string
}

/** Ein Teil eines Konzepts auf der Startseite (Idee, Vision, Mission, Strategie). */
export type ConceptPart = {
  key: string
  label: string
  /** Text des Teils, je Zeile; leer, wenn er fehlt. */
  lines: string[]
  /** Kurzer Hinweis, wenn etwas fehlt (statt leerer Fläche). */
  hint?: string
  target?: Target
  /** Weitere Klickziele, z. B. der volle Text von „Problem“, wenn die Idee ihn kürzt. */
  links?: { key: string; label: string; target: Target }[]
}

/** Ein Konzept als aufklappbare Karte der Startseite. */
export type ConceptCard = {
  key: string
  title: string
  /** Ort im Repo (Pfad der Datei). */
  place: string
  parts: ConceptPart[]
  target?: Target
}

/** Startseite aus `leno overview --json`: Kennzahlen und Konzepte in Anzeigereihenfolge. */
export type StartPage = {
  kpis: Kpi[]
  concepts: ConceptCard[]
}

/** Was der Mod zuletzt gelesen hat: die fertige Ansicht oder der Grund, warum es keine gibt. */
export type Loaded = {
  view?: View
  start?: StartPage
  problem?: string
}

declare module 'claude-code' {
  interface PluginState {
    'project-overview': { loaded: Shaped<Loaded | null>; root: string; tab: number; expanded: Record<string, boolean> }
  }
}
