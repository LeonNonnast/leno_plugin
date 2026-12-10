// Laden der Übersicht ohne VS-Code-API, damit es ohne Editor testbar ist.
// Dieselbe Reihenfolge wie im Mod: leno, sonst Vorschau; unbrauchbare Antwort von leno als Hinweis.

import * as path from 'node:path'

import { LENO_TIMEOUT_MS, NO_DATA, PREVIEW_PATH, judgeLeno, previewOf, viewOf } from '../../claude-mod/hooks/model'
import type { LenoRun, View } from '../../claude-mod/hooks/model'

/** Was execFile meldet, auf die Fälle reduziert, die judgeLeno kennt. */
export interface ExecError { code?: string | number | null; killed?: boolean; signal?: string | null }

export function classifyExec(err: ExecError | null, stdout: string): LenoRun {
  if (!err) return { kind: 'done', exitCode: 0, stdout, isTruncated: false }
  if (err.code === 'ENOENT') return { kind: 'absent' }
  if (err.code === 'ERR_CHILD_PROCESS_STDIO_MAXBUFFER') return { kind: 'done', exitCode: 0, stdout, isTruncated: true }
  if (err.killed || err.signal) return { kind: 'timeout' }
  if (typeof err.code === 'number') return { kind: 'done', exitCode: err.code, stdout, isTruncated: false }
  return { kind: 'done', exitCode: 1, stdout, isTruncated: false }
}

export interface Deps {
  exec(cmd: string, args: string[], cwd: string, timeoutMs: number): Promise<LenoRun>
  readFile(file: string): Promise<string | undefined>
}

export interface Loaded { root: string; view?: View; problem?: string }

export async function load(deps: Deps, folder: string): Promise<Loaded> {
  const git = await deps.exec('git', ['rev-parse', '--show-toplevel'], folder, 5000)
  const top = git.kind === 'done' && git.exitCode === 0 ? git.stdout.trim() : ''
  const root = top || folder
  const verdict = judgeLeno(await deps.exec('leno', ['objects', '--json'], root, LENO_TIMEOUT_MS))
  if ('objects' in verdict) return { root, view: viewOf(verdict.objects) }
  if ('problem' in verdict) return { root, problem: verdict.problem }
  const text = await deps.readFile(path.join(root, PREVIEW_PATH))
  if (text === undefined) return { root, problem: NO_DATA }
  const r = previewOf(text)
  return r.objects ? { root, view: viewOf(r.objects) } : { root, problem: r.problem ?? NO_DATA }
}

/** Nur diese Dateien ändern die Übersicht; node_modules und .git nie. */
export function isRelevant(rel: string): boolean {
  const p = rel.split(path.sep).join('/')
  if (/(^|\/)(node_modules|\.git)(\/|$)/.test(p)) return false
  return /(^|\/)CONCEPT\.md$/.test(p) || /(^|\/)docs\/.+\.md$/.test(p) || p === PREVIEW_PATH
}
