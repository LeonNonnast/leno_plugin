#!/usr/bin/env python3
"""Leno-Prüfung: Intent → Task → Commit.

Prüft deterministisch, dass jede Änderung einem Intent und einem Task
zugeordnet ist und dass abgeschlossene Tasks ihre Pflichten erfüllen.
Nur Standardbibliothek. Befehle:

  commit-msg <datei>              Git-Hook: prüft den entstehenden Commit
  range <basis> <kopf> [--branch] CI: prüft alle Commits eines PRs
  install                         richtet leno.yaml, .leno/ und den Hook ein
  status [--json]                 Übersicht der Intents
  next-id                         nächste freie Intent-ID über alle Branches
  version
"""
import fnmatch
import importlib.util
import json
import os
import re
import shutil
import subprocess
import sys
from pathlib import Path

# Gemeinsame Bausteine (YAML-Teilmenge, Standardwerte, Intent-Schema, VERSION) liegen
# genau einmal in leno_common.py. Im Zielprojekt kopiert `install` beide Dateien nach
# .leno/; im Plugin liegt leno_common.py unter skills/leno-guide/scripts/. Geladen wird
# genau diese Datei (kein Suchpfad), ohne Bytecode-Cache im Zielprojekt.
REQUIRES_COMMON = '0.3.0'
sys.dont_write_bytecode = True


def _common_path():
    here = Path(__file__).resolve().parent
    local = here / 'leno_common.py'
    if local.is_file():
        return local
    plugin = here.parents[1] / 'leno-guide' / 'scripts' / 'leno_common.py'
    if here.name == 'scripts' and here.parent.name == 'leno-setup' and plugin.is_file():
        return plugin
    return None


def _load_common():
    path = _common_path()
    if path is None:
        sys.exit(f'LENO: leno_common.py fehlt neben {Path(__file__).name} – Skill leno-setup erneut ausführen (install).')
    spec = importlib.util.spec_from_file_location('leno_common', path)
    module = importlib.util.module_from_spec(spec)
    sys.modules['leno_common'] = module
    spec.loader.exec_module(module)
    if getattr(module, 'VERSION', None) != REQUIRES_COMMON:
        sys.exit(f"LENO: leno_common.py hat Version {getattr(module, 'VERSION', '?')}, erwartet {REQUIRES_COMMON} – "
                 'Skill leno-setup erneut ausführen (install).')
    return module


leno_common = _load_common()
from leno_common import (DEFAULTS, DUTY_KINDS, STATUSES, TASK_STATUSES, TYPES, VERSION,  # noqa: E402,F401
                         frontmatter, parse_intent, parse_yaml)

MARKER = 'leno_check.py commit-msg'
SKIP_PREFIXES = ('fixup!', 'squash!', 'amend!')

DEFAULT_CONFIG_TEXT = '''# Leno – Intent → Task → Commit (Skill leno-intent).
# Pfade an bestehende Konventionen anpassen; bestehende Ablagen gehen vor.
mode: strict            # strict = Commit blockieren | warn = nur melden
base_branch: main
intents_dir: docs/intents
features_dir: docs/features
adr_dir: docs/adr
trd_dir: docs/trd
concept: CONCEPT.md
changelog: CHANGELOG.md
exempt_branches: []     # z. B. [release/*]
test_patterns: [tests/**, test/**, "**/*_test.*", "**/*.test.*", "**/*.spec.*", "**/test_*.py"]
docs_patterns: [docs/**, "**/*.md"]
dependency_patterns: ["**/package.json", "**/package-lock.json", "**/pnpm-lock.yaml", "**/yarn.lock", "**/requirements*.txt", "**/pyproject.toml", "**/poetry.lock", "**/uv.lock", "**/go.mod", "**/go.sum", "**/Cargo.toml", "**/Cargo.lock", "**/*.csproj", "**/Directory.Packages.props", "**/packages.lock.json"]
'''


# --------------------------------------------------------------------------
# Git

class GitError(Exception):
    pass


def git(*args, cwd=None, check=True):
    r = subprocess.run(['git', *args], cwd=cwd, capture_output=True, text=True)
    if check and r.returncode:
        raise GitError(r.stderr.strip() or f'git {" ".join(args)} fehlgeschlagen')
    return r.stdout if r.returncode == 0 else None


def repo_root():
    out = git('rev-parse', '--show-toplevel', check=False)
    return Path(out.strip()) if out else None


def git_dir(root):
    p = Path(git('rev-parse', '--git-dir', cwd=root).strip())
    return p if p.is_absolute() else root / p


def load_config(root):
    path = root / 'leno.yaml'
    if not path.exists():
        return None
    cfg = dict(DEFAULTS)
    data = parse_yaml(path.read_text(encoding='utf-8')) or {}
    if not isinstance(data, dict):
        raise ValueError('leno.yaml muss aus Schlüssel/Wert-Paaren bestehen.')
    cfg.update({k: v for k, v in data.items() if v is not None})
    for key in ('exempt_branches', 'test_patterns', 'docs_patterns', 'dependency_patterns'):
        if not isinstance(cfg[key], list):
            cfg[key] = [cfg[key]]
    for key in ('intents_dir', 'features_dir', 'adr_dir', 'trd_dir'):
        cfg[key] = str(cfg[key]).strip('/')
    return cfg


def changed_in(rev):
    out = git('diff-tree', '--no-commit-id', '--name-only', '-r', '--no-renames', '--root', rev)
    return set(filter(None, out.splitlines()))


def history(revs):
    return [(git('log', '-1', '--format=%B', r), changed_in(r)) for r in revs]


def resolve_base(cfg, head='HEAD'):
    for cand in (cfg['base_branch'], f"origin/{cfg['base_branch']}"):
        mb = git('merge-base', head, cand, check=False)
        if mb:
            return mb.strip()
    return None


class Snapshot:
    """Stand eines Commits: geänderte Dateien, Inhalte vorher/nachher, Nachricht, Vorgeschichte."""

    def __init__(self, changed, read, read_prev, files, message, hist):
        self.changed, self.read, self.read_prev = changed, read, read_prev
        self.files, self.message, self.history = files, message, hist


def index_snapshot(cfg, message):
    has_head = git('rev-parse', '--verify', '-q', 'HEAD', check=False) is not None
    changed = set(filter(None, git('diff', '--cached', '--name-only', '--no-renames').splitlines()))
    revs = []
    if has_head:
        base = resolve_base(cfg)
        spec = [f'{base}..HEAD'] if base else ['HEAD']
        revs = list(filter(None, git('rev-list', '--reverse', '--no-merges', *spec).splitlines()))
    return Snapshot(
        changed,
        lambda p: git('show', f':{p}', check=False),
        (lambda p: git('show', f'HEAD:{p}', check=False)) if has_head else (lambda p: None),
        set(filter(None, git('ls-files').splitlines())),
        message,
        history(revs),
    )


def commit_snapshot(rev, hist):
    parent = git('rev-parse', '--verify', '-q', f'{rev}^', check=False)
    return Snapshot(
        changed_in(rev),
        lambda p: git('show', f'{rev}:{p}', check=False),
        (lambda p: git('show', f'{rev}^:{p}', check=False)) if parent else (lambda p: None),
        set(filter(None, git('ls-tree', '-r', '--name-only', rev).splitlines())),
        git('log', '-1', '--format=%B', rev),
        hist,
    )


# --------------------------------------------------------------------------
# Nachricht und Trailer

TASK_RE = re.compile(r'^task:\s*(I-\d+)/(T\d+)\s*$', re.I)
EXEMPT_RE = re.compile(r'^leno-exempt:\s*(.*)$', re.I)
EXEMPT_FULL_RE = re.compile(r'^(\S+)\s+(?:–|—|-)\s+(\S.*)$')


def clean_message(text):
    lines = []
    for line in text.splitlines():
        if line.startswith('# ------------------------ >8'):
            break
        if not line.startswith('#'):
            lines.append(line.rstrip())
    return '\n'.join(lines).strip()


def tasks_in(msg):
    return {(m.group(1), m.group(2)) for m in map(TASK_RE.match, msg.splitlines()) if m}


def exempts_in(msg):
    found, bad = {}, []
    for line in msg.splitlines():
        m = EXEMPT_RE.match(line.strip())
        if not m:
            continue
        full = EXEMPT_FULL_RE.match(m.group(1).strip())
        if full:
            found[full.group(1)] = full.group(2)
        else:
            bad.append(line.strip())
    return found, bad


def is_exempt(key, exempts):
    return 'all' in exempts or key in exempts or key.split(':', 1)[0] in exempts


# --------------------------------------------------------------------------
# Regeln

class Finding:
    def __init__(self, rule, text, hint):
        self.rule, self.text, self.hint = rule, text, hint

    def __str__(self):
        return f'LENO {self.rule} · {self.text}\n  → Weiter: {self.hint}'


def matches(path, patterns):
    for p in patterns:
        p = str(p)
        if fnmatch.fnmatch(path, p) or (p.startswith('**/') and fnmatch.fnmatch(path, p[3:])):
            return True
        if p.endswith('/**') and path.startswith(p[:-3] + '/'):
            return True
    return False


def under(path, directory):
    return path.startswith(directory + '/')


def intent_files(files, cfg, iid):
    return sorted(f for f in files if under(f, cfg['intents_dir'])
                  and f.endswith('.md') and re.match(re.escape(iid) + r'(?:-|\.md$)', f.rsplit('/', 1)[-1]))


def duty_problem(duty, files, snap, cfg):
    """None, wenn die Pflicht durch die geänderten Dateien erfüllt ist, sonst eine Begründung."""
    kind, _, arg = duty.partition(':')
    if kind in ('adr', 'trd'):
        directory = cfg[f'{kind}_dir']
        if not arg:
            return f'ID fehlt (z. B. {kind}:{kind.upper()}-0001).'
        targets = [f for f in snap.files if under(f, directory) and f.rsplit('/', 1)[-1].startswith(arg)]
        if not targets:
            return f'{arg} liegt nicht in {directory}/.'
        return None if any(f in files for f in targets) else f'{arg} wurde in den Commits des Tasks nicht geändert.'
    if kind == 'test':
        return None if any(matches(f, cfg['test_patterns']) for f in files) else 'keine Testdatei geändert.'
    if kind in ('docs', 'file'):
        if not arg:
            return f'Pfad fehlt (z. B. {kind}:docs/manual/*.md).'
        return None if any(matches(f, [arg]) for f in files) else f'keine Datei zu „{arg}“ geändert.'
    if kind in ('changelog', 'concept'):
        return None if cfg[kind] in files else f'{cfg[kind]} wurde nicht geändert.'
    return 'unbekannte Pflicht.'


def check(snap, branch, cfg):
    """Prüft einen Commit-Stand. Gibt (befunde, hinweise) zurück."""
    out, notes = [], []
    msg = clean_message(snap.message)
    subject = msg.splitlines()[0] if msg else ''
    exempts, bad = exempts_in(msg)
    for line in bad:
        out.append(Finding('L0', f'Ausnahme ohne Begründung: „{line}“.',
                           "Form 'Leno-Exempt: <schlüssel> – <grund>', z. B. 'Leno-Exempt: test – nur Kommentar geändert'."))
    if 'all' in exempts:
        notes.append(f"Prüfung per Ausnahme übersprungen: {exempts['all']}")
        return out, notes
    if branch is None:
        notes.append('Kein Branch erkennbar (detached HEAD); Prüfung übersprungen, die CI prüft nach.')
        return out, notes
    if any(fnmatch.fnmatch(branch, str(p)) for p in cfg['exempt_branches']):
        return out, notes

    m = re.search(r'(?<![A-Za-z0-9])I-\d+(?![0-9])', branch)
    if not m:
        out.append(Finding('L1', f'Branch „{branch}“ enthält keine Intent-ID.',
                           "Auf einem Intent-Branch wie feature/I-0012-kurztitel arbeiten; freie ID: "
                           "'python3 .leno/leno_check.py next-id'. Begründete Ausnahme: 'Leno-Exempt: all – <grund>'."))
        return out, notes
    iid = m.group(0)
    paths = intent_files(snap.files, cfg, iid)
    if not paths:
        out.append(Finding('L1', f"Intent-Datei für {iid} fehlt in {cfg['intents_dir']}/.",
                           f"Datei {cfg['intents_dir']}/{iid}-kurztitel.md aus der Vorlage (Skill leno-intent) anlegen und mitcommitten."))
        return out, notes
    if len(paths) > 1:
        out.append(Finding('L1', f'Intent-ID {iid} ist mehrfach vergeben: {", ".join(paths)}.',
                           "Eine Datei umbenennen; freie ID: 'python3 .leno/leno_check.py next-id'."))
        return out, notes
    path = paths[0]
    intent, errors = parse_intent(snap.read(path) or '', path)
    for e in errors:
        out.append(Finding('L1', f'{path}: {e}', 'Intent-Datei nach der Vorlage korrigieren.'))
    if intent is None or errors:
        return out, notes
    if intent.get('id') != iid:
        out.append(Finding('L1', f"{path}: id „{intent.get('id')}“ passt nicht zum Branch ({iid}).",
                           'id im Frontmatter oder Branchnamen angleichen.'))
        return out, notes

    prev_text = snap.read_prev(path)
    prev = parse_intent(prev_text, path)[0] if prev_text else None
    prev_status = prev.get('status') if prev else None
    prev_tasks = {t['id']: t['status'] for t in prev['tasks']} if prev else {}
    tasks = {t['id']: t for t in intent['tasks']}
    status, itype = intent['status'], intent['type']

    others = sorted(f for f in snap.changed if f != path)
    work = [f for f in others if f != cfg['changelog']]
    planning = [f for f in others if not (under(f, cfg['intents_dir']) or under(f, cfg['adr_dir'])
                                         or under(f, cfg['trd_dir']) or under(f, cfg['features_dir']) or f == cfg['concept'])]

    # L1 – Lebenszyklus
    if status == 'planned' and planning:
        out.append(Finding('L1', f'Intent {iid} ist planned; erlaubt sind nur Planungsdateien (Intent, Feature, ADR, TRD, '
                                 f'{cfg["concept"]}). Betroffen: {", ".join(planning[:5])}.',
                           "Im selben Commit 'status: in_progress' setzen, sobald die Umsetzung beginnt."))
    if status in ('done', 'cancelled') and prev_status == status and others:
        out.append(Finding('L1', f'Intent {iid} ist bereits {status}.',
                           'Für neue Arbeit einen neuen Intent anlegen oder den Status bewusst zurücksetzen.'))

    # L2 – Task-Trailer
    commit_tasks = set()
    for i, t in sorted(tasks_in(msg)):
        if i != iid:
            out.append(Finding('L2', f'Trailer Task: {i}/{t} gehört nicht zum Intent dieses Branches ({iid}).',
                               f'Trailer auf {iid} ändern oder auf dem Branch des anderen Intents arbeiten.'))
        elif t not in tasks:
            out.append(Finding('L2', f'Task {iid}/{t} steht nicht in {path}.',
                               'Task in der Intent-Datei ergänzen (IDs nie wiederverwenden) oder Trailer korrigieren.'))
        elif tasks[t]['status'] == 'cancelled':
            out.append(Finding('L2', f'Task {iid}/{t} ist cancelled.', 'Task wieder öffnen oder einen neuen Task anlegen.'))
        else:
            commit_tasks.add(t)
    needs_trailer = (status != 'planned' and work and not subject.startswith(SKIP_PREFIXES)
                     and not all(under(f, cfg['intents_dir']) for f in work))
    if needs_trailer and not tasks_in(msg) and not is_exempt('trailer', exempts):
        example = next((t for t, v in tasks.items() if v['status'] in ('open', 'in_progress')), 'T1')
        out.append(Finding('L2', 'Commit ohne Task-Trailer.',
                           f"Zeile 'Task: {iid}/{example}' an das Ende der Nachricht setzen (mehrere erlaubt). "
                           "Begründete Ausnahme: 'Leno-Exempt: trailer – <grund>'."))

    # L4 – Umfang nach Typ
    if itype in ('docs', 'patch') and not is_exempt('scope', exempts):
        allowed = cfg['docs_patterns'] if itype == 'docs' else cfg['dependency_patterns'] + cfg['test_patterns']
        stray = [f for f in work if not under(f, cfg['intents_dir']) and not matches(f, allowed)]
        if stray:
            what = 'Dokumentation' if itype == 'docs' else 'Abhängigkeits- und Testdateien'
            out.append(Finding('L4', f'Intent-Typ {itype} umfasst nur {what}; geändert: {", ".join(stray[:5])}.',
                               "Typ im Intent anpassen (z. B. bugfix, feature) oder 'Leno-Exempt: scope – <grund>'."))

    # L5 entfällt: Der Bedarf für ein ADR ist eine inhaltliche Reviewfrage.

    # Vorgeschichte je Task sammeln
    files_by_task, ex_by_task, branch_ex = {}, {}, dict(exempts)
    for hmsg, hfiles in snap.history:
        hmsg = clean_message(hmsg)
        hex_, _ = exempts_in(hmsg)
        branch_ex.update(hex_)
        for i, t in tasks_in(hmsg):
            if i == iid:
                files_by_task.setdefault(t, set()).update(hfiles)
                ex_by_task.setdefault(t, {}).update(hex_)
    for t in commit_tasks:
        files_by_task.setdefault(t, set()).update(snap.changed)
        ex_by_task.setdefault(t, {}).update(exempts)

    # L3 – Task abgeschlossen → Pflichten erfüllt
    for t in intent['tasks']:
        if t['status'] != 'done' or prev_tasks.get(t['id']) == 'done':
            continue
        files, exs = files_by_task.get(t['id'], set()), ex_by_task.get(t['id'], {})
        if not files and t['duties']:
            notes.append(f"Task {iid}/{t['id']} wird ohne eigene Commits abgeschlossen.")
        for duty in t['duties']:
            if is_exempt(duty, exs):
                continue
            problem = duty_problem(duty, files, snap, cfg)
            if problem:
                out.append(Finding('L3', f"Task {iid}/{t['id']} abgeschlossen, Pflicht {duty}: {problem}",
                                   f"Pflicht im Rahmen des Tasks erfüllen (Commit mit 'Task: {iid}/{t['id']}'), "
                                   f"Pflicht im Intent korrigieren oder 'Leno-Exempt: {duty} – <grund>'."))

    # L6 – Intent abgeschlossen
    if status == 'done' and prev_status != 'done':
        unfinished = [t['id'] for t in intent['tasks'] if t['status'] not in ('done', 'cancelled')]
        if unfinished:
            out.append(Finding('L6', f'Intent {iid} auf done, offene Tasks: {", ".join(unfinished)}.',
                               'Tasks abschließen, auf cancelled setzen oder in einen Folge-Intent verschieben.'))
        if not any(t['status'] == 'done' for t in intent['tasks']):
            out.append(Finding('L6', f'Intent {iid} hat keinen erledigten Task.',
                               "Ohne erledigte Arbeit 'status: cancelled' verwenden."))
        done_duties = [d for t in intent['tasks'] if t['status'] == 'done' for d in t['duties']]
        if itype == 'bugfix' and 'test' not in done_duties and not is_exempt('test', branch_ex):
            out.append(Finding('L4', f'Bugfix {iid} ohne Test-Pflicht in einem erledigten Task.',
                               "Regressionstest ergänzen und 'test' als Pflicht eintragen, oder 'Leno-Exempt: test – <grund>'."))
    return out, notes


# --------------------------------------------------------------------------
# Befehle

def report(findings, notes, cfg):
    for n in notes:
        print(f'LENO Hinweis · {n}', file=sys.stderr)
    for f in findings:
        print(str(f), file=sys.stderr)
    if findings and cfg['mode'] == 'warn':
        print('LENO · mode: warn – Commit wird trotzdem zugelassen.', file=sys.stderr)
        return 0
    return 1 if findings else 0


def current_branch(root):
    out = git('symbolic-ref', '--short', '-q', 'HEAD', check=False)
    if out:
        return out.strip()
    gdir = git_dir(root)
    for name in ('rebase-merge/head-name', 'rebase-apply/head-name'):
        p = gdir / name
        if p.exists():
            return p.read_text().strip().removeprefix('refs/heads/')
    return None


def cmd_commit_msg(args):
    root = repo_root()
    cfg = load_config(root) if root else None
    if not cfg:
        return 0
    os.chdir(root)
    if (git_dir(root) / 'MERGE_HEAD').exists():
        return 0
    message = Path(args[0]).read_text(encoding='utf-8')
    findings, notes = check(index_snapshot(cfg, message), current_branch(root), cfg)
    return report(findings, notes, cfg)


def ci_branch():
    for var in ('GITHUB_HEAD_REF', 'SYSTEM_PULLREQUEST_SOURCEBRANCH', 'GITHUB_REF_NAME', 'BUILD_SOURCEBRANCH'):
        if os.environ.get(var):
            return os.environ[var].removeprefix('refs/heads/')
    return None


def cmd_range(args):
    root = repo_root()
    cfg = load_config(root) if root else None
    if not cfg:
        print('LENO · keine leno.yaml – nichts zu prüfen.', file=sys.stderr)
        return 0
    os.chdir(root)
    branch = None
    if '--branch' in args:
        k = args.index('--branch')
        branch = args[k + 1]
        args = args[:k] + args[k + 2:]
    branch = branch or ci_branch()
    base, head = args[0], args[1] if len(args) > 1 else 'HEAD'
    mb = git('merge-base', base, head).strip()
    revs = list(filter(None, git('rev-list', '--reverse', '--no-merges', f'{mb}..{head}').splitlines()))
    hist, total = [], 0
    for rev in revs:
        findings, notes = check(commit_snapshot(rev, list(hist)), branch, cfg)
        subject = git('log', '-1', '--format=%h %s', rev).strip()
        if findings or notes:
            print(f'── {subject}', file=sys.stderr)
        total += report(findings, notes, cfg)
        hist.append((git('log', '-1', '--format=%B', rev), changed_in(rev)))
    print(f'LENO · {len(revs)} Commit(s) geprüft, {total} mit Befund.', file=sys.stderr)
    return 1 if total else 0


def cmd_install(_args):
    root = repo_root()
    if not root:
        print('Kein Git-Repository.', file=sys.stderr)
        return 1
    done = []
    (root / '.leno').mkdir(exist_ok=True)
    for src in (Path(__file__).resolve(), Path(leno_common.__file__).resolve()):
        target = root / '.leno' / src.name
        if src != target.resolve():
            shutil.copy2(src, target)
            done.append(f'.leno/{src.name} ({VERSION}) aktualisiert')
    cfg_path = root / 'leno.yaml'
    if not cfg_path.exists():
        cfg_path.write_text(DEFAULT_CONFIG_TEXT, encoding='utf-8')
        done.append('leno.yaml angelegt – Pfade prüfen')
    cfg = load_config(root)
    intents = root / cfg['intents_dir']
    if not intents.exists():
        intents.mkdir(parents=True)
        (intents / '.gitkeep').write_text('', encoding='utf-8')
        done.append(f"{cfg['intents_dir']}/ angelegt")
    hooks = Path(git('rev-parse', '--git-path', 'hooks', cwd=root).strip())
    hooks = hooks if hooks.is_absolute() else root / hooks
    hooks.mkdir(parents=True, exist_ok=True)
    hook = hooks / 'commit-msg'
    line = 'python3 .leno/leno_check.py commit-msg "$1" || exit 1'
    if hook.exists():
        text = hook.read_text(encoding='utf-8')
        if MARKER not in text:
            parts = text.split('\n', 1)
            text = (parts[0] + '\n' + line + '\n' + (parts[1] if len(parts) > 1 else '')) if parts[0].startswith('#!') \
                else '#!/bin/sh\n' + line + '\n' + text
            hook.write_text(text, encoding='utf-8')
            done.append(f'Leno-Aufruf in bestehenden Hook {hook} eingefügt')
    else:
        hook.write_text('#!/bin/sh\n' + line + '\n', encoding='utf-8')
        done.append(f'Hook {hook} angelegt')
    hook.chmod(0o755)
    print('\n'.join(f'✓ {d}' for d in done) or '✓ Bereits eingerichtet.')
    print('\nIns Repo gehören: leno.yaml, .leno/leno_check.py, .leno/leno_common.py und der Intent-Ordner. '
          'Der Hook gilt nur lokal; jede Person führt install einmal aus. Die CI prüft zusätzlich jeden PR.')
    return 0


def all_intents(root, cfg):
    rows = []
    for p in sorted((root / cfg['intents_dir']).glob('I-*.md')):
        data, errors = parse_intent(p.read_text(encoding='utf-8'), str(p))
        rows.append({'file': str(p.relative_to(root)), 'errors': errors, **(data or {})})
    return rows


def cmd_status(args):
    root = repo_root()
    cfg = load_config(root) if root else None
    if not cfg:
        print('Keine leno.yaml im Repository.', file=sys.stderr)
        return 1
    rows = all_intents(root, cfg)
    if '--json' in args:
        print(json.dumps(rows, ensure_ascii=False, indent=2))
        return 0
    if not rows:
        print('Keine Intents.')
    for r in rows:
        if r['errors']:
            print(f"{r['file']}: fehlerhaft – {'; '.join(r['errors'])}")
            continue
        done = sum(t['status'] == 'done' for t in r['tasks'])
        print(f"{r.get('id')}  {r.get('type'):<11} {r.get('status'):<11} {done}/{len(r['tasks'])} Tasks  {r.get('title') or ''}")
    return 0


def cmd_next_id(_args):
    root = repo_root()
    cfg = load_config(root) if root else None
    if not cfg:
        print('Keine leno.yaml im Repository.', file=sys.stderr)
        return 1
    os.chdir(root)
    names = {p.name for p in (root / cfg['intents_dir']).glob('I-*.md')}
    for ref in filter(None, git('for-each-ref', '--format=%(refname)', 'refs/heads', 'refs/remotes').splitlines()):
        out = git('ls-tree', '-r', '--name-only', ref, '--', cfg['intents_dir'], check=False) or ''
        names |= {n.rsplit('/', 1)[-1] for n in out.splitlines()}
        # Branch ohne committete Datei (z. B. leno intent new in einem anderen Worktree)
        if m := re.search(r'(?<![A-Za-z0-9])I-\d+', ref.split('/', 2)[-1]):
            names.add(m.group(0))
    nums = [int(m.group(1)) for n in names if (m := re.match(r'I-(\d+)', n))]
    print(f'I-{(max(nums) + 1 if nums else 1):04d}')
    return 0


COMMANDS = {'commit-msg': cmd_commit_msg, 'range': cmd_range, 'install': cmd_install,
            'status': cmd_status, 'next-id': cmd_next_id}


def main(argv):
    if len(argv) < 2 or argv[1] in ('-h', '--help'):
        print(__doc__)
        return 0
    if argv[1] == 'version':
        print(VERSION)
        return 0
    if argv[1] not in COMMANDS:
        print(f'Unbekannter Befehl „{argv[1]}“.\n{__doc__}', file=sys.stderr)
        return 2
    try:
        return COMMANDS[argv[1]](argv[2:])
    except (GitError, ValueError, OSError) as e:
        print(f'LENO · Prüfung abgebrochen: {e}\n  → Weiter: Meldung beheben; im Notfall einmalig '
              f"'git commit --no-verify' – die CI prüft nach.", file=sys.stderr)
        return 1


if __name__ == '__main__':
    sys.exit(main(sys.argv))
