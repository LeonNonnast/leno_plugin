"""Gemeinsame Bausteine der Leno-Werkzeuge (nur Standardbibliothek, Python >= 3.9).

Einzige Quelle für YAML-Teilmenge (parse_yaml, frontmatter), Standardwerte
(DEFAULTS), Intent-Typen und -Status, parse_intent und die gemeinsame VERSION.
Genutzt von leno-guide/scripts/create.py und leno-setup/scripts/leno_check.py.
`leno_check.py install` kopiert diese Datei zusammen mit leno_check.py nach
.leno/ im Zielprojekt; VERSION gilt für beide Dateien.
"""
import re

VERSION = '0.3.0'

TYPES = ('feature', 'bugfix', 'refactoring', 'docs', 'patch')
STATUSES = ('planned', 'in_progress', 'review', 'done', 'cancelled')
TASK_STATUSES = ('open', 'in_progress', 'done', 'cancelled')
DUTY_KINDS = ('adr', 'trd', 'docs', 'file', 'test', 'changelog', 'concept')
DEFAULTS = {
    'mode': 'strict',
    'base_branch': 'main',
    'intents_dir': 'docs/intents',
    'features_dir': 'docs/features',
    'adr_dir': 'docs/adr',
    'trd_dir': 'docs/trd',
    'concept': 'CONCEPT.md',
    'changelog': 'CHANGELOG.md',
    'exempt_branches': [],
    'test_patterns': ['tests/**', 'test/**', '**/*_test.*', '**/*.test.*', '**/*.spec.*', '**/test_*.py'],
    'docs_patterns': ['docs/**', '**/*.md'],
    'dependency_patterns': ['**/package.json', '**/package-lock.json', '**/pnpm-lock.yaml', '**/yarn.lock',
                            '**/requirements*.txt', '**/pyproject.toml', '**/poetry.lock', '**/uv.lock',
                            '**/go.mod', '**/go.sum', '**/Cargo.toml', '**/Cargo.lock', '**/*.csproj',
                            '**/Directory.Packages.props', '**/packages.lock.json'],
}


KEY_RE = re.compile(r'^([A-Za-z0-9_.\-]+):(?:\s+(.*))?$')


def _strip_comment(s):
    out, quote = [], None
    for i, ch in enumerate(s):
        if quote:
            if ch == quote:
                quote = None
        elif ch in '"\'':
            quote = ch
        elif ch == '#' and (i == 0 or s[i - 1] in ' \t'):
            break
        out.append(ch)
    return ''.join(out).rstrip()


def _split_flow(s):
    parts, cur, quote = [], [], None
    for ch in s:
        if quote:
            if ch == quote:
                quote = None
        elif ch in '"\'':
            quote = ch
        elif ch == ',':
            parts.append(''.join(cur))
            cur = []
            continue
        cur.append(ch)
    parts.append(''.join(cur))
    return [p for p in parts if p.strip()]


def _scalar(s):
    s = s.strip()
    if s.startswith('[') and s.endswith(']'):
        return [_scalar(x) for x in _split_flow(s[1:-1])]
    if len(s) >= 2 and s[0] == s[-1] and s[0] in '"\'':
        return s[1:-1]
    if s in ('', '~', 'null'):
        return None
    return s


def parse_yaml(text):
    lines = []
    for raw in text.removeprefix('\ufeff').splitlines():
        if not raw.strip() or raw.lstrip().startswith('#'):
            continue
        if '\t' in raw[:len(raw) - len(raw.lstrip())]:
            raise ValueError('Tabulator in der Einrückung; bitte Leerzeichen verwenden.')
        s = _strip_comment(raw)
        if s.strip():
            lines.append((len(s) - len(s.lstrip()), s.strip()))
    if not lines:
        return {}
    obj, i = _block(lines, 0, lines[0][0])
    if i != len(lines):
        raise ValueError(f'Unerwartete Einrückung bei „{lines[i][1]}“.')
    return obj


def _is_item(text):
    return text == '-' or text.startswith('- ')


def _block(lines, i, ind):
    return _list(lines, i, ind) if _is_item(lines[i][1]) else _map(lines, i, ind)


def _map(lines, i, ind):
    d = {}
    while i < len(lines) and lines[i][0] == ind and not _is_item(lines[i][1]):
        m = KEY_RE.match(lines[i][1])
        if not m:
            raise ValueError(f'Zeile nicht lesbar: „{lines[i][1]}“.')
        key, rest = m.group(1), m.group(2)
        i += 1
        if rest:
            d[key] = _scalar(rest)
        elif i < len(lines) and (lines[i][0] > ind or (lines[i][0] == ind and _is_item(lines[i][1]))):
            d[key], i = _block(lines, i, lines[i][0])
        else:
            d[key] = None
    return d, i


def _list(lines, i, ind):
    out = []
    while i < len(lines) and lines[i][0] == ind and _is_item(lines[i][1]):
        item = lines[i][1][1:].strip()
        i += 1
        if item and item[0] not in '"\'[' and KEY_RE.match(item):
            sub_ind = lines[i][0] if i < len(lines) and lines[i][0] > ind else ind + 2
            sub = [(sub_ind, item)]
            while i < len(lines) and lines[i][0] > ind:
                sub.append(lines[i])
                i += 1
            val, j = _map(sub, 0, sub_ind)
            if j != len(sub):
                raise ValueError(f'Unerwartete Einrückung bei „{sub[j][1]}“.')
            out.append(val)
        elif not item and i < len(lines) and lines[i][0] > ind:
            val, i = _block(lines, i, lines[i][0])
            out.append(val)
        else:
            out.append(_scalar(item))
    return out, i


def frontmatter(text):
    text = text.removeprefix('\ufeff')  # BOM am Dateianfang ignorieren
    m = re.match(r'^---[ \t]*\n(.*?)\n---[ \t]*(?:\n|$)', text, re.S)
    if not m:
        raise ValueError('Kein YAML-Frontmatter zwischen zwei „---“-Zeilen gefunden.')
    data = parse_yaml(m.group(1))
    if not isinstance(data, dict):
        raise ValueError('Frontmatter muss aus Schlüssel/Wert-Paaren bestehen.')
    return data


def parse_intent(text, path):
    """Liest eine Intent-Datei. Gibt (daten, fehlerliste) zurück."""
    errors = []
    try:
        fm = frontmatter(text)
    except ValueError as e:
        return None, [str(e)]
    if fm.get('type') not in TYPES:
        errors.append(f"type „{fm.get('type')}“ ungültig; erlaubt: {', '.join(TYPES)}.")
    if fm.get('status') not in STATUSES:
        errors.append(f"status „{fm.get('status')}“ ungültig; erlaubt: {', '.join(STATUSES)}.")
    tasks = fm.get('tasks') or []
    if not isinstance(tasks, list):
        errors.append('tasks muss eine Liste sein.')
        tasks = []
    norm, seen = [], set()
    for t in tasks:
        if not isinstance(t, dict) or not re.fullmatch(r'T\d+', str(t.get('id', ''))):
            errors.append(f'Task ohne gültige id (T1, T2 …): {t}.')
            continue
        if t['id'] in seen:
            errors.append(f"Task-ID {t['id']} ist doppelt vergeben.")
        seen.add(t['id'])
        if t.get('status') not in TASK_STATUSES:
            errors.append(f"Task {t['id']}: status „{t.get('status')}“ ungültig; erlaubt: {', '.join(TASK_STATUSES)}.")
        duties = t.get('duties') or []
        if not isinstance(duties, list):
            duties = [duties]
        for d in duties:
            if str(d).split(':', 1)[0] not in DUTY_KINDS:
                errors.append(f"Task {t['id']}: Pflicht „{d}“ unbekannt; erlaubt: {', '.join(DUTY_KINDS)}.")
        norm.append({'id': t['id'], 'title': t.get('title') or '', 'status': t.get('status'),
                     'duties': [str(d) for d in duties]})
    fm['tasks'] = norm
    return fm, errors
