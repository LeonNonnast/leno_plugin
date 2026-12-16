#!/usr/bin/env python3
"""Prüft ein ausgefülltes Einreichungsdokument für das Claude-Verzeichnis.

Aufruf: python3 check_listing.py <pfad/zu/connector-listing.md>

Grundlage ist die Vorlage references/connector-listing-template.md des Skills
claude-connector-listing: Felder als `**Feld:** Wert`, Hinweise als Zeilen mit `>`
oder HTML-Kommentare,
Werkzeuge und Beispiel-Prompts als Tabellen, Bestätigungen als Häkchen.

Exit-Code 0: keine Fehler (Warnungen möglich); 1: Fehler; 2: Aufruf falsch oder Datei fehlt.
Nur Python-Standardbibliothek, ab Python 3.9.
"""
import re
import sys
from pathlib import Path

NA = 'entfällt'

# Feld -> darf `entfällt` sein
FIELDS = {
    'Status': False, 'Stand': False,
    'Server-URL': False, 'Verbindungsart': False,
    'Servername': False, 'One-Liner': False, 'Kategorien': False, 'URL-Slug': False,
    'Dokumentation': False, 'Datenschutz': False, 'Support-Kontakt': False, 'Icon': False,
    'Anwendungsfälle': False, 'Voraussetzungen': False, 'Zugriff': False,
    'Firma': False, 'Website': False, 'Hauptkontakt': False,
    'Auth-Typ': False, 'Anmeldung': False, 'Client ID': True, 'Redirect-URI': True, 'Scopes': True,
    'PKCE': True, 'Protected-Resource-Metadaten': True, 'Authorization-Server': True,
    'Datenherkunft': False, 'Gesundheitsdaten': False, 'Gesponserte Inhalte': False,
    'Allowed Link URIs': True, 'Screenshots': True, 'Testzugang': True,
}
CHOICES = {
    'Status': ('Draft', 'In review', 'Changes requested', 'Not approved', 'Approved', 'Published'),
    'Verbindungsart': ('eine URL', 'mehrere URLs', 'URL-Muster'),
    'Auth-Typ': ('oauth_dcr', 'oauth_cimd', 'oauth_anthropic_creds', 'custom_connection', 'static_headers', 'none'),
    'Anmeldung': ('immer', 'wenn der Server fragt'),
    'Zugriff': ('liest', 'schreibt', 'liest und schreibt'),
    'Datenherkunft': ('eigene API', 'Partner mit Erlaubnis', 'Dritte'),
    'Gesundheitsdaten': ('ja', 'nein'),
    'Gesponserte Inhalte': ('ja', 'nein'),
}
MAX_LEN = {'Servername': 100, 'One-Liner': 200}
MAX_DESCRIPTION = 2000
MAX_TOOL_NAME = 64
PROMPTS = 3
HTTPS_FIELDS = ('Server-URL', 'Dokumentation', 'Datenschutz', 'Website', 'Redirect-URI',
                'Protected-Resource-Metadaten', 'Authorization-Server')
CALLBACK = 'https://claude.ai/api/mcp/auth_callback'

FIELD_RE = re.compile(r'^\*\*([^*]+?):\*\*\s*(.*)$')
HEADING_RE = re.compile(r'^(#{1,6})\s+(.*?)\s*$')
CHECK_RE = re.compile(r'^\s*[-*]\s+\[([ xX])\]\s+(.*)$')
ITEM_RE = re.compile(r'^\s*(?:[-*]|\d+\.)\s+\S')
PLACEHOLDER_RE = re.compile(r'<([^<>\n]+)>')
EMAIL_RE = re.compile(r'^[^@\s<>]+@[^@\s<>]+\.[^@\s<>]+$')
SLUG_RE = re.compile(r'^[a-z0-9]+(?:-[a-z0-9]+)*$')
DATE_RE = re.compile(r'^\d{4}-\d{2}-\d{2}$')
SECRET_KEY_RE = re.compile(
    r'(?i)\b(client[ _-]?secret|secret|password|passwort|kennwort|api[ _-]?key|access[ _-]?token|refresh[ _-]?token)'
    r'\**\s*[:=]\s*\**\s*(\S.*)$')
SECRET_VALUE_RES = (
    re.compile(r'\bBearer\s+[A-Za-z0-9._~+/=-]{20,}'),
    re.compile(r'\beyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}'),
    re.compile(r'\b(?:sk|pk|rk|ghp|gho|xoxb|xoxp)[-_][A-Za-z0-9_-]{16,}'),
)


HTML_TAG_RE = re.compile(r'/?(?:br|b|i|em|strong|code|sub|sup)\s*/?', re.I)
AUTOLINK_RE = re.compile(r'^<([^<>\s]+)>$')


def is_placeholder(inner):
    # <Text mit Leerzeichen> ist immer Platzhalter; <a@b.de> und <https://…> sind Autolinks,
    # <br> und ähnliche einfache HTML-Tags in Tabellenzellen sind Formatierung.
    if HTML_TAG_RE.fullmatch(inner):
        return False
    return ' ' in inner or ('@' not in inner and '://' not in inner)


def clean(value):
    value = value.strip().strip('`').strip()
    autolink = AUTOLINK_RE.match(value)
    if autolink and not is_placeholder(autolink.group(1)):
        value = autolink.group(1)  # <https://…> wie https://… prüfen
    return value


class Doc:
    def __init__(self, text):
        self.lines = []  # (zeilennummer, text, abschnitt) ohne Hinweise und Code
        self.fields = {}
        self.field_lines = {}
        self.sections = {}
        in_code = False
        section = ''
        # HTML-Kommentare zählen nicht; Zeilenumbrüche bleiben für die Zeilennummern erhalten.
        text = re.sub(r'<!--.*?-->', lambda m: '\n' * m.group(0).count('\n'), text, flags=re.S)
        for number, line in enumerate(text.splitlines(), 1):
            if line.lstrip().startswith('```'):
                in_code = not in_code
                continue
            if in_code or line.lstrip().startswith('>'):
                continue
            heading = HEADING_RE.match(line)
            if heading:
                section = heading.group(2)
                self.sections.setdefault(section, [])
            else:
                self.sections.setdefault(section, []).append((number, line))
            self.lines.append((number, line, section))
            field = FIELD_RE.match(line)
            if field and field.group(1).strip() not in self.fields:
                self.fields[field.group(1).strip()] = clean(field.group(2))
                self.field_lines[field.group(1).strip()] = number

    def section(self, word):
        for name, lines in self.sections.items():
            if word.lower() in name.lower():
                return lines
        return None

    def table(self, word):
        lines = self.section(word)
        if lines is None:
            return None
        rows = []
        for number, line in lines:
            if not line.strip().startswith('|'):
                continue
            cells = [c.strip().replace('\\|', '|') for c in re.split(r'(?<!\\)\|', line.strip().strip('|'))]
            if all(re.fullmatch(r':?-{3,}:?', c) for c in cells if c):
                continue
            rows.append((number, cells))
        return rows[1:]  # ohne Kopfzeile


class Report:
    def __init__(self):
        self.errors = []
        self.warnings = []

    def error(self, line, text):
        self.errors.append((line, text))

    def warn(self, line, text):
        self.warnings.append((line, text))


def check(text):
    doc = Doc(text)
    report = Report()
    f = doc.fields

    def line_of(name):
        return doc.field_lines.get(name, 0)

    def filled(name):
        value = f.get(name, '')
        return value and value != NA and not any(is_placeholder(i) for i in PLACEHOLDER_RE.findall(value))

    # Platzhalter überall außerhalb von Hinweisen und Code
    for number, line, _ in doc.lines:
        for inner in PLACEHOLDER_RE.findall(line):
            if is_placeholder(inner):
                report.error(number, f'Platzhalter nicht ausgefüllt: <{inner}>')

    # Pflichtfelder
    for name, na_ok in FIELDS.items():
        if name not in f:
            report.error(0, f'Feld fehlt: **{name}:**')
        elif not f[name]:
            report.error(line_of(name), f'Feld leer: {name}')
        elif f[name] == NA and not na_ok:
            report.error(line_of(name), f'{name} ist Pflicht, „{NA}“ geht hier nicht')

    # Auswahlwerte
    for name, allowed in CHOICES.items():
        if filled(name) and f[name] not in allowed:
            report.error(line_of(name), f'{name}: „{f[name]}“ ist keiner der Werte {", ".join(allowed)}')

    # Längen
    for name, limit in MAX_LEN.items():
        if filled(name) and len(f[name]) > limit:
            report.error(line_of(name), f'{name} hat {len(f[name])} Zeichen, erlaubt sind {limit}')
    description = doc.section('Beschreibung')
    if description is None:
        report.error(0, 'Abschnitt „### Beschreibung“ fehlt')
    else:
        body = '\n'.join(line for _, line in description).strip()
        if not body:
            report.error(0, 'Beschreibung ist leer')
        elif len(body) > MAX_DESCRIPTION:
            report.error(description[0][0], f'Beschreibung hat {len(body)} Zeichen, erlaubt sind {MAX_DESCRIPTION}')

    # Kategorien
    if filled('Kategorien'):
        categories = [c.strip() for c in f['Kategorien'].split(',')]
        if any(not c for c in categories):
            report.error(line_of('Kategorien'), 'Kategorien: leerer Eintrag zwischen den Kommas')
        categories = [c for c in categories if c]
        if not 1 <= len(categories) <= 5:
            report.error(line_of('Kategorien'), f'{len(categories)} Kategorien, erlaubt sind 1 bis 5')
        if len({c.lower() for c in categories}) != len(categories):
            report.error(line_of('Kategorien'), 'Kategorien: doppelter Eintrag')

    # Slug, Datum
    if filled('URL-Slug') and not SLUG_RE.match(f['URL-Slug']):
        report.error(line_of('URL-Slug'), 'URL-Slug: nur Kleinbuchstaben, Ziffern und einzelne Bindestriche')
    if filled('Stand') and not DATE_RE.match(f['Stand']):
        report.error(line_of('Stand'), 'Stand: Datum als JJJJ-MM-TT')

    # Links
    for name in HTTPS_FIELDS:
        if filled(name) and not f[name].startswith('https://'):
            report.error(line_of(name), f'{name} muss mit https:// beginnen')
    if filled('Support-Kontakt'):
        value = f['Support-Kontakt']
        if not (EMAIL_RE.match(value) or value.startswith('https://')):
            report.error(line_of('Support-Kontakt'), 'Support-Kontakt: E-Mail-Adresse oder https-URL')
    if filled('Hauptkontakt') and '@' not in f['Hauptkontakt']:
        report.warn(line_of('Hauptkontakt'), 'Hauptkontakt ohne E-Mail-Adresse')

    # Name
    if filled('Servername') and re.search(r'(?i)claude|anthropic', f['Servername']):
        report.warn(line_of('Servername'), 'Servername enthält „Claude“ oder „Anthropic“')

    # Verbindung und Authentifizierung
    auth = f.get('Auth-Typ', '')
    connection = f.get('Verbindungsart', '')
    if connection in ('mehrere URLs', 'URL-Muster'):
        report.warn(line_of('Verbindungsart'), f'{connection}: nur mit „Verified“ veröffentlichbar')
    if auth == 'oauth_anthropic_creds' and connection == 'URL-Muster':
        report.error(line_of('Auth-Typ'), 'oauth_anthropic_creds geht nicht mit URL-Muster')
    if auth == 'custom_connection' and connection == 'mehrere URLs':
        report.error(line_of('Auth-Typ'), 'custom_connection geht nicht mit mehreren URLs')
    if auth.startswith('oauth_'):
        if f.get('PKCE') != 'S256':
            report.error(line_of('PKCE'), 'Bei OAuth ist PKCE mit S256 Pflicht')
        for name in ('Redirect-URI', 'Protected-Resource-Metadaten', 'Authorization-Server'):
            if f.get(name) == NA:
                report.error(line_of(name), f'{name} ist bei OAuth Pflicht')
    if auth == 'oauth_anthropic_creds':
        if f.get('Client ID') == NA:
            report.error(line_of('Client ID'), 'Client ID ist bei oauth_anthropic_creds Pflicht')
        if filled('Redirect-URI') and f['Redirect-URI'] != CALLBACK:
            report.error(line_of('Redirect-URI'), f'Redirect-URI muss {CALLBACK} sein')
    if auth == 'none' and f.get('Anmeldung') == 'immer':
        report.warn(line_of('Anmeldung'), 'Auth-Typ none, aber Anmeldung „immer“')

    # Werkzeuge
    tools = doc.table('Werkzeuge')
    if tools is None:
        report.error(0, 'Abschnitt „Werkzeuge“ fehlt')
    elif not tools:
        report.error(0, 'Werkzeug-Tabelle ist leer')
    else:
        for number, cells in tools:
            cells = (cells + ['', '', '', ''])[:4]
            name, title, kind, summary = (clean(c) for c in cells)
            if not name:
                report.error(number, 'Werkzeug ohne Namen')
            elif len(name) > MAX_TOOL_NAME:
                report.error(number, f'Werkzeugname {name} hat {len(name)} Zeichen, erlaubt sind {MAX_TOOL_NAME}')
            if not title:
                report.error(number, f'Werkzeug {name}: title fehlt')
            hints = ('readOnlyHint' in kind) + ('destructiveHint' in kind)
            if hints != 1:
                report.error(number, f'Werkzeug {name}: Art muss genau readOnlyHint oder destructiveHint sein')
            if not summary:
                report.error(number, f'Werkzeug {name}: Beschreibung fehlt')

    # Beispiel-Prompts
    prompts = doc.table('Beispiel-Prompts')
    if prompts is None:
        report.error(0, 'Abschnitt „Beispiel-Prompts“ fehlt')
    else:
        if len(prompts) != PROMPTS:
            report.error(prompts[0][0] if prompts else 0,
                         f'{len(prompts)} Beispiel-Prompts, erwartet sind genau {PROMPTS}')
        for number, cells in prompts:
            cells = (cells + ['', ''])[:2]
            if not clean(cells[0]):
                report.error(number, 'Beispiel-Prompt ohne Namen')
            if not clean(cells[1]):
                report.error(number, 'Beispiel-Prompt ohne Text')

    # Häkchen
    for number, line, section in doc.lines:
        box = CHECK_RE.match(line)
        if box and box.group(1) == ' ':
            report.error(number, f'Nicht bestätigt ({section}): {box.group(2).strip()}')

    # Offene Punkte
    open_points = doc.section('Offene Punkte') or []
    count = sum(1 for _, line in open_points if ITEM_RE.match(line) and not CHECK_RE.match(line))
    if count:
        report.warn(open_points[0][0], f'{count} offene Punkte im Dokument')

    # Geheimnisse
    for number, line in enumerate(text.splitlines(), 1):
        match = SECRET_KEY_RE.search(line)
        if match:
            value = clean(match.group(2).strip('*'))
            harmless = (not value or value.startswith('<') or value.lower().startswith((NA, 'nur im portal', 'keine', 'kein'))
                        or value in ('-', '–'))
            if not harmless:
                report.warn(number, f'Sieht nach einem Geheimnis aus ({match.group(1)}) – gehört nicht ins Dokument')
                continue
        if any(r.search(line) for r in SECRET_VALUE_RES):
            report.warn(number, 'Sieht nach einem Token oder Schlüssel aus – gehört nicht ins Dokument')

    return report


def main(argv):
    if len(argv) != 2:
        print('Aufruf: python3 check_listing.py <pfad/zu/connector-listing.md>', file=sys.stderr)
        return 2
    path = Path(argv[1])
    if not path.is_file():
        print(f'Datei nicht gefunden: {path}', file=sys.stderr)
        return 2
    report = check(path.read_text(encoding='utf-8'))
    for kind, entries in (('FEHLER', report.errors), ('WARNUNG', report.warnings)):
        for line, text in sorted(entries, key=lambda e: e[0]):
            where = f'{path}:{line}' if line else str(path)
            print(f'{kind} {where}: {text}')
    if report.errors:
        print(f'{len(report.errors)} Fehler, {len(report.warnings)} Warnungen – noch nicht bereit zum Einreichen.')
        return 1
    print(f'Keine Fehler, {len(report.warnings)} Warnungen – bereit für das Portal.')
    return 0


if __name__ == '__main__':
    sys.exit(main(sys.argv))
