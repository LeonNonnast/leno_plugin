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

/** Ein Worktree aus `leno worktrees --json` (Vertrag leno.worktrees/1), geprüft. */
export type Worktree = {
  /** Absoluter Ordner; leer, wenn er als Klickziel unzulässig ist. */
  path: string
  /** leno hat einen Ordner geliefert, er taugt aber nicht als Klickziel (z. B. Leerzeichen). */
  isPathRejected: boolean
  name: string
  isMain: boolean
  isMissing: boolean
  branch: string | null
  ahead: number | null
  behind: number | null
  changedFiles: number | null
  lastCommit: { subject: string; time: string } | null
  state: 'active' | 'dormant' | 'done'
  reason: string
}

export type WorktreeList = {
  base: string
  baseFound: boolean
  worktrees: Worktree[]
  findings: string[]
}

/** Reiter „Worktrees“: die Liste oder der Grund, warum es keine gibt. */
export type Worktrees = {
  list?: WorktreeList
  problem?: string
}

/** Was der Mod zuletzt gelesen hat: die fertige Ansicht oder der Grund, warum es keine gibt. */
export type Loaded = {
  view?: View
  problem?: string
  worktrees?: Worktrees
}

declare module 'claude-code' {
  interface PluginState {
    'project-overview': { loaded: Shaped<Loaded | null>; root: string; tab: number }
  }
}
