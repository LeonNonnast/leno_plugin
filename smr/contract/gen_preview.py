"""Erzeugt die Vorschau smr/contract/objects.preview.json aus den Dateien dieses Repos.

ÜBERGANG: Nur ein Entwicklerwerkzeug, bis `leno objects --json` die Objekte liefert
(docs/intents/I-0004-object-model.md). Danach wird es gelöscht, nicht ausgebaut.
Intents liest leno_common.parse_intent (einzige Quelle für Frontmatter und Intent-Schema).

Aufruf aus der Repo-Wurzel:
    python3 smr/contract/gen_preview.py            # Vorschau neu schreiben
    python3 smr/contract/gen_preview.py --check    # nur prüfen, Exit 1 bei Abweichung
Nur Python-Standardbibliothek, ab 3.9.
"""
import importlib.util
import json
import re
import sys
from pathlib import Path

sys.dont_write_bytecode = True

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
OUT = HERE / 'objects.preview.json'
COMMON = ROOT / 'leno-guide' / 'skills' / 'leno-guide' / 'scripts' / 'leno_common.py'
SCHEMA = ['Vision', 'Mission', 'Problem', 'Ziel', 'Lösungsansatz', 'Nutzen und Mehrwert', 'Strategie']
SKIP = {'.git', 'node_modules', 'dist', 'out'}
OPEN = ('planned', 'in_progress', 'review')


def load_common():
    spec = importlib.util.spec_from_file_location('leno_common', COMMON)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


def rel(p):
    return p.relative_to(ROOT).as_posix()


def sections(lines):
    return [{'name': line[3:].strip(), 'line': i} for i, line in enumerate(lines, 1) if line.startswith('## ')]


def body_of(lines, name):
    on, buf = False, []
    for line in lines:
        if line.startswith('## '):
            if on:
                break
            on = line[3:].strip() == name
            continue
        if on and line.strip():
            buf.append(line.strip())
    return ' '.join(buf)


def first_sentence(text):
    text = re.sub(r'\*\*|`', '', text)
    m = re.match(r'(.+?[.!?])(\s|$)', text)
    return (m.group(1) if m else text)[:200]


def task_lines(lines):
    """Zeile jeder Task-ID im Frontmatter (parse_intent liefert keine Zeilen)."""
    out = {}
    for i, line in enumerate(lines[1:], 2):
        if line.strip() == '---':
            break
        m = re.match(r'^\s*-\s+id:\s*(T\d+)\b', line)
        if m:
            out.setdefault(m.group(1), i)
    return out


def concepts(findings):
    objs = []
    for p in sorted(ROOT.rglob('CONCEPT.md')):
        if SKIP & set(p.relative_to(ROOT).parts):
            continue
        lines = p.read_text(encoding='utf-8').splitlines()
        title = re.sub(r'\s*–\s*Konzept$', '', lines[0].lstrip('# ').strip()) if lines else ''
        if title in ('', 'Konzept'):
            title = 'Gesamtvorhaben'
        secs = sections(lines)
        names = {s['name'] for s in secs}
        for need in SCHEMA:
            if need not in names:
                findings.append({'path': rel(p), 'line': None, 'kind': 'hint', 'message': f'Abschnitt „{need}“ fehlt'})
        objs.append({'type': 'concept', 'id': rel(p), 'title': title, 'path': rel(p), 'line': 1,
                     'summary': first_sentence(body_of(lines, 'Ziel')), 'sections': secs})
    return objs


def intents(common, findings):
    objs = []
    for p in sorted(ROOT.glob('docs/intents/I-*.md')):
        text = p.read_text(encoding='utf-8')
        data, errors = common.parse_intent(text, rel(p))
        for e in errors:
            findings.append({'path': rel(p), 'line': None, 'kind': 'error', 'message': e})
        if not data:
            continue
        at = task_lines(text.splitlines())
        slug = data.get('feature')
        m = re.search(r'\]\(([^)]*features/[^)]+\.md)\)', text)
        if isinstance(slug, str) and slug and (ROOT / 'docs/features' / f'{slug}.md').is_file():
            feature = f'docs/features/{slug}.md'
        else:
            feature = rel((p.parent / m.group(1)).resolve()) if m else None
        objs.append({'type': 'intent', 'id': str(data.get('id', '')), 'title': str(data.get('title', '')),
                     'path': rel(p), 'line': 1, 'status': data.get('status'),
                     'tasks': [{'id': t['id'], 'title': t['title'], 'status': t['status'], 'line': at.get(t['id'], 1)}
                               for t in data['tasks']],
                     'feature': feature})
    return objs


def features(found_intents):
    objs = []
    for p in sorted(ROOT.glob('docs/features/*.md')):
        lines = p.read_text(encoding='utf-8').splitlines()
        title = lines[0].replace('# Feature:', '').strip('# ').strip()
        crit = []
        for i, line in enumerate(lines, 1):
            m = re.match(r'^- (?:\[.\] )?(AC-\d+)(?: \(([^)]*)\))?:\s*(.*)$', line)
            if m:
                crit.append({'id': m.group(1), 'line': i, 'text': first_sentence(m.group(3)), 'isProposal': bool(m.group(2))})
        open_ids = [i['id'] for i in found_intents if i['feature'] == rel(p) and i['status'] in OPEN]
        objs.append({'type': 'feature', 'id': rel(p), 'title': title, 'path': rel(p), 'line': 1,
                     'summary': first_sentence(body_of(lines, 'Verhalten und Nutzen')), 'criteria': crit,
                     'progress': {'covered': 0, 'total': len(crit), 'isKnown': False}, 'intents': open_ids})
    return objs


def adrs():
    objs = []
    for p in sorted(ROOT.glob('docs/adr/ADR-*.md')):
        lines = p.read_text(encoding='utf-8').splitlines()
        m = re.match(r'#\s*(ADR-\d+)\s*–\s*(.*)', lines[0] if lines else '')
        if not m:
            continue
        status = next((s.group(1) for s in (re.match(r'Entscheidungsstatus:\s*(\w+)', x) for x in lines) if s), None)
        objs.append({'type': 'adr', 'id': m.group(1), 'title': m.group(2).strip(), 'path': rel(p), 'line': 1, 'status': status})
    return objs


def build():
    common = load_common()
    findings = []
    found_intents = intents(common, findings)
    objects = concepts(findings) + features(found_intents) + adrs() + found_intents
    order = {'concept': 0, 'feature': 1, 'adr': 2, 'intent': 3}
    objects.sort(key=lambda o: (order[o['type']], o['path']))
    counts = {t: sum(1 for o in objects if o['type'] == t) for t in order}
    counts['findings'] = len(findings)
    data = {
        'format': 'leno-objects/0',
        'isPreview': True,
        'note': 'Vorschau: mit smr/contract/gen_preview.py aus den Dateien dieses Repos erzeugt, bis leno die Objekte liefert (I-0004).',
        'counts': counts,
        'objects': objects,
        'findings': findings,
    }
    return json.dumps(data, ensure_ascii=False, indent=2) + '\n'


def main(argv):
    text = build()
    if '--check' in argv:
        if not OUT.exists() or OUT.read_text(encoding='utf-8') != text:
            print('Vorschau veraltet: python3 smr/contract/gen_preview.py ausführen.', file=sys.stderr)
            return 1
        return 0
    OUT.write_text(text, encoding='utf-8')
    return 0


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
