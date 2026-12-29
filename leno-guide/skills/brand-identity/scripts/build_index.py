#!/usr/bin/env python3
"""Erzeugt den Methoden-Index (references/index.md) aus den Kapiteldateien.

Aufruf: build_index.py          schreibt den erzeugten Teil neu
        build_index.py --check  Exit 1, wenn der Index nicht zu den Kapiteln passt
"""
import re
import sys
from pathlib import Path

REFS = Path(__file__).resolve().parents[1] / 'references'
MARKER = '<!-- Ab hier erzeugt: python3 scripts/build_index.py -->\n'
CHAPTERS = ('strategy', 'naming-and-voice', 'visual-direction', 'symbol', 'wordmark', 'typography', 'color',
            'motion', 'layout', 'imagery', 'product-application', 'sound', 'guidelines-and-rollout', 'testing')
FIELDS = ('Wozu', 'Wann', 'Wie', 'Ergebnis', 'Quelle')


def methods(chapter, refs=REFS):
    """Liefert (Titel des Kapitels, [(ID, Name, {Feld: Text})])."""
    text = (refs / f'{chapter}.md').read_text(encoding='utf-8')
    found = []
    for block in re.split(r'(?m)^### ', text)[1:]:
        head, _, body = block.partition('\n')
        ident, _, name = head.partition(' ')
        found.append((ident, name.strip(), dict(re.findall(r'(?m)^- \*\*(\w+):\*\* (.+)$', body))))
    return re.search(r'(?m)^# (.+)$', text).group(1), found


def anchor(ident, name):
    """Anker, den GitHub aus der Überschrift „### ID Name“ bildet."""
    return re.sub(r'[^\w\- ]', '', f'{ident} {name}'.lower()).replace(' ', '-')


def cell(text):
    return text.replace('|', '\\|')


def generated(refs=REFS):
    parts = []
    for chapter in CHAPTERS:
        title, found = methods(chapter, refs)
        parts.append(f'\n## {title}\n\n| ID | Methode | Wann | Ergebnis |\n| --- | --- | --- | --- |\n')
        for ident, name, fields in found:
            row = ' | '.join(cell(text) for text in (name, fields['Wann'], fields['Ergebnis']))
            parts.append(f'| [{ident}]({chapter}.md#{anchor(ident, name)}) | {row} |\n')
    return ''.join(parts)


def main(argv):
    path = REFS / 'index.md'
    text = path.read_text(encoding='utf-8')
    if MARKER not in text:
        print('Marke für den erzeugten Teil fehlt in index.md', file=sys.stderr)
        return 1
    wanted = text.split(MARKER, 1)[0] + MARKER + generated()
    if '--check' in argv:
        if text != wanted:
            print('index.md ist veraltet: build_index.py ausführen', file=sys.stderr)
            return 1
        return 0
    path.write_text(wanted, encoding='utf-8')
    return 0


if __name__ == '__main__':
    sys.exit(main(sys.argv[1:]))
