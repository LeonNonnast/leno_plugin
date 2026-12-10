// VS-Code-Ansicht „Projektübersicht“ im Explorer. Laden und Aufbereiten stehen ohne VS-Code-API
// in load.ts und tree.ts; hier nur die Anbindung an den Editor. Die Ansicht liest keine
// Markdown-Dateien selbst.

import { execFile } from 'node:child_process'
import * as path from 'node:path'
import * as vscode from 'vscode'

import { classifyExec, isRelevant, load } from './load'
import type { Deps } from './load'
import { itemOf, messageOf, treeOf } from './tree'
import type { Node } from './tree'

const VIEW = 'leno.projectOverview'

const deps: Deps = {
  exec: (cmd, args, cwd, timeoutMs) =>
    new Promise(resolve => {
      execFile(cmd, args, { cwd, timeout: timeoutMs, maxBuffer: 8 * 1024 * 1024 }, (err, stdout) => resolve(classifyExec(err, String(stdout ?? ''))))
    }),
  readFile: async file => {
    try {
      return new TextDecoder().decode(await vscode.workspace.fs.readFile(vscode.Uri.file(file)))
    } catch {
      return undefined
    }
  },
}

class Provider implements vscode.TreeDataProvider<Node> {
  private nodes: Node[] = []
  private root?: string
  private generation = 0
  private readonly changed = new vscode.EventEmitter<void>()
  readonly onDidChangeTreeData = this.changed.event

  constructor(private readonly view: () => vscode.TreeView<Node> | undefined) {}

  /** Neu laden; ein älterer Lauf, der später fertig wird, überschreibt nichts. */
  async refresh(): Promise<void> {
    const mine = ++this.generation
    const folder = vscode.workspace.workspaceFolders?.[0]?.uri
    const got = folder?.scheme === 'file' ? await load(deps, folder.fsPath) : undefined
    if (mine !== this.generation) return
    this.root = got?.root
    this.nodes = got?.view ? treeOf(got.view) : []
    const view = this.view()
    if (view) view.message = got?.view ? messageOf(got.view) : got?.problem
    this.changed.fire()
  }

  isRelevant(uri: vscode.Uri): boolean {
    return !!this.root && isRelevant(path.relative(this.root, uri.fsPath))
  }

  getChildren(node?: Node): Node[] {
    return node ? node.children : this.nodes
  }

  getTreeItem(node: Node): vscode.TreeItem {
    const spec = itemOf(node, this.root)
    const state = { none: vscode.TreeItemCollapsibleState.None, collapsed: vscode.TreeItemCollapsibleState.Collapsed, expanded: vscode.TreeItemCollapsibleState.Expanded }[spec.collapsible]
    const item = new vscode.TreeItem(spec.label, state)
    item.id = node.id
    item.description = spec.description
    item.tooltip = spec.tooltip
    if (spec.icon) item.iconPath = new vscode.ThemeIcon(spec.icon)
    if (spec.open) {
      const at = new vscode.Range(spec.open.line, 0, spec.open.line, 0)
      item.command = { command: 'vscode.open', title: 'Datei öffnen', arguments: [vscode.Uri.file(spec.open.file), { selection: at }] }
    }
    return item
  }
}

export function activate(context: vscode.ExtensionContext): void {
  let view: vscode.TreeView<Node> | undefined
  const provider = new Provider(() => view)
  view = vscode.window.createTreeView(VIEW, { treeDataProvider: provider })

  let timer: ReturnType<typeof setTimeout> | undefined
  const later = () => {
    if (timer) clearTimeout(timer)
    timer = setTimeout(() => void provider.refresh(), 500)
  }
  const onFile = (uri: vscode.Uri) => {
    if (provider.isRelevant(uri)) later()
  }
  // Nur Konzepte, Dokumente unter docs/ und die Vorschau; isRelevant schließt node_modules und .git aus.
  const watcher = vscode.workspace.createFileSystemWatcher('{**/CONCEPT.md,**/docs/**/*.md,smr/contract/objects.preview.json}')
  watcher.onDidChange(onFile)
  watcher.onDidCreate(onFile)
  watcher.onDidDelete(onFile)

  context.subscriptions.push(
    view,
    watcher,
    vscode.commands.registerCommand('leno.projectOverview.refresh', () => provider.refresh()),
    vscode.workspace.onDidChangeWorkspaceFolders(later),
    { dispose: () => timer && clearTimeout(timer) },
  )
  void provider.refresh()
}

export function deactivate(): void {}
