#!/usr/bin/env python3
"""Prüft die öffentlichen Seiten eines MCP-Servers gegen die Anforderungen je Plattform.

Aufruf:
  python3 check_public_docs.py <ordner> [--platform claude|chatgpt|alexa|all]
                               [--docs DATEI] [--privacy DATEI] [--terms DATEI] [--support DATEI]

Im Ordner erwartet das Skript die Dateinamen der Vorlagen des Skills mcp-public-docs
(docs-page.md, privacy-policy.md, terms-of-use.md, support-page.md); abweichende Pfade
per Option. Geprüft wird nach references/requirements.md:
- Fehler: Seite fehlt, obwohl eine gewählte Plattform sie verlangt; Pflichtabschnitt
  (`## Überschrift`) fehlt oder ist leer; Platzhalter `<…>` nicht ausgefüllt.
- Warnung: übriger Abschnitt der Vorlage fehlt; `Last updated:` fehlt; example.com;
  `TODO`. Vorhandene, aber nicht verlangte Seiten werden ebenso geprüft.
HTML-Kommentare (`<!-- … -->`) zählen nicht als Inhalt. In Codeblöcken (``` oder ~~~)
gelten Zeilen nicht als Überschrift, Platzhalter dort nur als Warnung (etwa `<token>` in
einem Beispiel). Überschriften werden ohne Groß/Klein, Hervorhebung (`**…**`) und
abschließenden Doppelpunkt verglichen.

Exit-Code 0: keine Fehler (Warnungen möglich); 1: Fehler; 2: Aufruf falsch oder Ordner fehlt.
Nur Python-Standardbibliothek, ab Python 3.9.
"""
import argparse
import re
import sys
from pathlib import Path

PLATFORMS = ('claude', 'chatgpt', 'alexa')

# Seite -> (Dateiname der Vorlage, alle Abschnitte der Vorlage)
PAGES = {
    'docs': ('docs-page.md', (
        'What it does', 'Setup', 'Usage', 'Tools', 'Data collected', 'Limitations', 'Support',
        'Privacy and terms')),
    'privacy': ('privacy-policy.md', (
        'Who we are', 'Data we collect', 'How we use data', 'Sharing and recipients',
        'Retention and deletion', 'Your choices and rights', 'Children', 'Changes to this policy', 'Contact')),
    'terms': ('terms-of-use.md', (
        'The service', 'Eligibility and accounts', 'Acceptable use', 'Data retention, deletion and use',
        'Third-party platforms', 'Fees', 'Disclaimers', 'Limitation of liability', 'Termination',
        'Changes to these terms', 'Governing law', 'Contact')),
    'support': ('support-page.md', (
        'Contact support', 'Response times', 'Connect and disconnect', 'Delete your data', 'Troubleshooting')),
}
NAMES = {'docs': 'Doku-Seite', 'privacy': 'Datenschutzerklärung', 'terms': 'Nutzungsbedingungen',
         'support': 'Support-Seite'}

# Plattform -> Seite -> Pflichtabschnitte. Fehlt eine Seite hier, verlangt die Plattform sie nicht.
REQUIRED = {
    'claude': {
        'docs': ('Setup', 'Usage', 'Support'),
        'privacy': ('Data we collect', 'How we use data', 'Sharing and recipients', 'Retention and deletion',
                    'Contact'),
    },
    'chatgpt': {
        'privacy': ('Data we collect', 'How we use data', 'Sharing and recipients', 'Retention and deletion',
                    'Your choices and rights'),
        'terms': (),
        'support': ('Contact support',),
    },
    'alexa': {
        'privacy': ('Data we collect', 'How we use data', 'Retention and deletion'),
        'terms': ('Data retention, deletion and use',),
    },
}

COMMENT_RE = re.compile(r'<!--.*?-->', re.S)
HEADING_RE = re.compile(r'^ {0,3}##\s+(.+?)(?:\s+#+)?\s*$')
H1_RE = re.compile(r'^ {0,3}#(\s|$)')
FENCE_RE = re.compile(r'^ {0,3}(`{3,}|~{3,})')
PLACEHOLDER_RE = re.compile(r'<([^<>\n]+)>')
TAG_RE = re.compile(r'^/?([a-zA-Z][a-zA-Z0-9]*)(\s[^<>]*)?/?$')
# HTML-Elemente, die in Markdown-Seiten vorkommen; andere Wörter in <…> gelten als Platzhalter (etwa <token>).
HTML_TAGS = {
    'a', 'abbr', 'b', 'blockquote', 'br', 'code', 'dd', 'del', 'details', 'div', 'dl', 'dt', 'em', 'h1', 'h2',
    'h3', 'h4', 'h5', 'h6', 'hr', 'i', 'img', 'ins', 'kbd', 'li', 'mark', 'ol', 'p', 'picture', 'pre', 'q', 's',
    'small', 'source', 'span', 'strong', 'sub', 'summary', 'sup', 'table', 'tbody', 'td', 'th', 'thead', 'tr',
    'u', 'ul', 'video',
}
URL_RE = re.compile(r'^[a-zA-Z][a-zA-Z0-9+.-]*:')
EMAIL_RE = re.compile(r'^[^@\s]+@[^@\s]+\.[^@\s]+$')
UPDATED_RE = re.compile(r'(?im)^\s*last updated:\s*\d{4}-\d{2}-\d{2}\b')


class Report:
    def __init__(self):
        self.errors = []    # (datei, zeile, text)
        self.warnings = []

    def error(self, path, line, text):
        self.errors.append((str(path), line, text))

    def warn(self, path, line, text):
        self.warnings.append((str(path), line, text))


def strip_comments(text):
    """Kommentare entfernen, Zeilenumbrüche behalten, damit Zeilennummern stimmen."""
    return COMMENT_RE.sub(lambda m: '\n' * m.group(0).count('\n'), text)


def is_placeholder(inner):
    inner = inner.strip()
    if not inner:
        return False
    if URL_RE.match(inner) or EMAIL_RE.match(inner):
        return False  # Autolink wie <https://…> oder <name@example.org>
    tag = TAG_RE.match(inner)
    if tag and tag.group(1).lower() in HTML_TAGS:
        return False  # HTML-Tag wie <br> oder </details>
    return True


def normalize(title):
    """Überschrift zum Vergleich: ohne Hervorhebung, Doppelpunkt am Ende, Groß/Klein, doppelte Leerzeichen."""
    title = re.sub(r'[*_`]', '', title)
    title = title.strip().rstrip(':').strip()
    return ' '.join(title.split()).lower()


def code_lines(lines):
    """Zeilennummern (ab 1), die in einem Codeblock liegen, Zaunzeilen eingeschlossen."""
    inside = set()
    fence = None
    for number, line in enumerate(lines, 1):
        match = FENCE_RE.match(line)
        if fence is None:
            if match:
                fence = match.group(1)
                inside.add(number)
            continue
        inside.add(number)
        if match and match.group(1)[0] == fence[0] and len(match.group(1)) >= len(fence) \
                and not line.strip()[len(match.group(1)):].strip():
            fence = None
    return inside


def sections(lines, code=frozenset()):
    """Überschrift (normalisiert) -> (Zeile, Originaltext, hat Inhalt)."""
    found = {}
    current = None
    for number, line in enumerate(lines, 1):
        if number not in code:
            match = HEADING_RE.match(line)
            if match:
                title = match.group(1)
                current = normalize(title)
                found.setdefault(current, [number, title, False])
                continue
            if H1_RE.match(line):
                current = None
                continue
        if current is not None and line.strip():
            found[current][2] = True
    return found


def check_page(path, page, required, report):
    raw = path.read_text(encoding='utf-8-sig')
    text = strip_comments(raw)
    lines = text.splitlines()
    code = code_lines(lines)
    found = sections(lines, code)
    for title in required:
        entry = found.get(normalize(title))
        if entry is None:
            report.error(path, 0, f'Pflichtabschnitt fehlt: „## {title}“')
        elif not entry[2]:
            report.error(path, entry[0], f'Pflichtabschnitt leer: „## {title}“')
    for title in PAGES[page][1]:
        if title in required:
            continue
        entry = found.get(normalize(title))
        if entry is None:
            report.warn(path, 0, f'Abschnitt der Vorlage fehlt: „## {title}“')
        elif not entry[2]:
            report.warn(path, entry[0], f'Abschnitt leer: „## {title}“')
    for number, line in enumerate(lines, 1):
        for match in PLACEHOLDER_RE.finditer(line):
            if not is_placeholder(match.group(1)):
                continue
            if number in code:
                report.warn(path, number, f'Platzhalter im Codeblock: <{match.group(1)}> – prüfen, ob Beispiel')
            else:
                report.error(path, number, f'Platzhalter nicht ausgefüllt: <{match.group(1)}>')
        if re.search(r'(?i)\bexample\.(com|org|net)\b', line):
            report.warn(path, number, 'Beispiel-Domain example.* – echte URL eintragen')
        if re.search(r'\bTODO\b', line):
            report.warn(path, number, 'TODO offen')
    if not text.strip():
        report.error(path, 0, 'Seite ist leer')
    elif not UPDATED_RE.search(text):
        report.warn(path, 0, 'Datum fehlt: Zeile „Last updated: JJJJ-MM-TT“')


def check(paths, platforms):
    """paths: Seite -> Path (darf fehlen); platforms: Auswahl aus PLATFORMS."""
    report = Report()
    for page in PAGES:
        required = []
        wanted_by = []
        for platform in platforms:
            if page in REQUIRED[platform]:
                wanted_by.append(platform)
                required.extend(t for t in REQUIRED[platform][page] if t not in required)
        path = paths.get(page)
        if path is None or not path.is_file():
            shown = path if path is not None else PAGES[page][0]
            if wanted_by:
                report.error(shown, 0, f'{NAMES[page]} fehlt, verlangt von: {", ".join(wanted_by)}')
            continue
        check_page(path, page, tuple(required), report)
    return report


def parse(argv):
    parser = argparse.ArgumentParser(description='Öffentliche Seiten eines MCP-Servers prüfen (Skill mcp-public-docs).')
    parser.add_argument('folder', help='Ordner mit den Seiten (Dateinamen wie die Vorlagen)')
    parser.add_argument('--platform', choices=PLATFORMS + ('all',), default='all')
    for page in PAGES:
        parser.add_argument(f'--{page}', metavar='DATEI', help=f'Pfad der {NAMES[page]} (statt {PAGES[page][0]})')
    return parser.parse_args(argv)


def main(argv):
    try:
        args = parse(argv[1:])
    except SystemExit as exc:
        return 0 if exc.code == 0 else 2
    folder = Path(args.folder)
    if not folder.is_dir():
        print(f'Ordner nicht gefunden: {folder}', file=sys.stderr)
        return 2
    platforms = PLATFORMS if args.platform == 'all' else (args.platform,)
    paths = {}
    for page in PAGES:
        given = getattr(args, page)
        paths[page] = Path(given) if given else folder / PAGES[page][0]
    report = check(paths, platforms)
    for kind, entries in (('FEHLER', report.errors), ('WARNUNG', report.warnings)):
        for path, line, text in sorted(entries, key=lambda e: (e[0], e[1])):
            where = f'{path}:{line}' if line else path
            print(f'{kind} {where}: {text}')
    label = ', '.join(platforms)
    if report.errors:
        print(f'{len(report.errors)} Fehler, {len(report.warnings)} Warnungen – noch nicht bereit ({label}).')
        return 1
    print(f'Keine Fehler, {len(report.warnings)} Warnungen – Seiten erfüllen die Pflichtangaben ({label}).')
    return 0


if __name__ == '__main__':
    sys.exit(main(sys.argv))
