import subprocess
import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SKILL = ROOT / 'skills' / 'claude-connector-listing'
SCRIPT = SKILL / 'scripts' / 'check_listing.py'
TEMPLATE = SKILL / 'references' / 'connector-listing-template.md'
EXAMPLE = Path(__file__).resolve().parent / 'fixtures' / 'connector-listing-example.md'
sys.path.insert(0, str(SCRIPT.parent))
import check_listing  # noqa: E402


def errors(text):
    return [t for _, t in check_listing.check(text).errors]


def warnings(text):
    return [t for _, t in check_listing.check(text).warnings]


class CheckListing(unittest.TestCase):
    def setUp(self):
        self.example = EXAMPLE.read_text(encoding='utf-8')

    def changed(self, old, new):
        self.assertIn(old, self.example)
        return self.example.replace(old, new, 1)

    def test_template_unfilled_fails(self):
        run = subprocess.run([sys.executable, str(SCRIPT), str(TEMPLATE)], capture_output=True, text=True)
        self.assertEqual(run.returncode, 1)
        self.assertIn('Platzhalter nicht ausgefüllt', run.stdout)
        self.assertIn('Nicht bestätigt', run.stdout)

    def test_filled_example_passes(self):
        run = subprocess.run([sys.executable, str(SCRIPT), str(EXAMPLE)], capture_output=True, text=True)
        self.assertEqual(run.returncode, 0, run.stdout)
        self.assertEqual(warnings(self.example), [])

    def test_missing_file_and_usage(self):
        run = subprocess.run([sys.executable, str(SCRIPT), 'fehlt.md'], capture_output=True, text=True)
        self.assertEqual(run.returncode, 2)
        run = subprocess.run([sys.executable, str(SCRIPT)], capture_output=True, text=True)
        self.assertEqual(run.returncode, 2)

    def test_lengths(self):
        self.assertTrue(any('One-Liner hat 201' in e for e in errors(
            self.changed('**One-Liner:** Notizen durchsuchen und neue anlegen.', '**One-Liner:** ' + 'x' * 201))))
        self.assertTrue(any('Servername hat 101' in e for e in errors(
            self.changed('**Servername:** Notizbuch', '**Servername:** ' + 'n' * 101))))
        long_text = self.changed('Mit Notizbuch durchsucht Claude', 'y' * 2000 + ' Mit Notizbuch durchsucht Claude')
        self.assertTrue(any(e.startswith('Beschreibung hat') for e in errors(long_text)))
        name = 'a' * 65
        self.assertTrue(any('Werkzeugname' in e for e in errors(self.changed('| search_notes |', f'| {name} |'))))

    def test_categories(self):
        six = 'A, B, C, D, E, F'
        self.assertTrue(any('6 Kategorien' in e for e in errors(
            self.changed('**Kategorien:** Produktivität', '**Kategorien:** ' + six))))
        self.assertTrue(any('Feld leer: Kategorien' in e for e in errors(
            self.changed('**Kategorien:** Produktivität', '**Kategorien:**'))))

    def test_exactly_three_prompts(self):
        text = self.changed('| Zusammenfassen | Fasse meine Notizen zum Projekt Garten zusammen. |\n', '')
        self.assertTrue(any('2 Beispiel-Prompts' in e for e in errors(text)))
        text = self.changed('| Notizen finden |', '|  |')
        self.assertIn('Beispiel-Prompt ohne Namen', errors(text))

    def test_https_and_choices(self):
        self.assertTrue(any('Datenschutz muss mit https://' in e for e in errors(
            self.changed('https://example.com/privacy', 'http://example.com/privacy'))))
        self.assertTrue(any('Zugriff:' in e for e in errors(
            self.changed('**Zugriff:** liest und schreibt', '**Zugriff:** alles'))))
        self.assertTrue(any('Pflicht' in e for e in errors(
            self.changed('**Datenschutz:** https://example.com/privacy', '**Datenschutz:** entfällt'))))

    def test_autolinks_and_html(self):
        text = self.changed('**Dokumentation:** https://example.com/docs/claude',
                            '**Dokumentation:** <http://example.com/docs/claude>')
        self.assertTrue(any('Dokumentation muss mit https://' in e for e in errors(text)))
        text = self.changed('**Dokumentation:** https://example.com/docs/claude',
                            '**Dokumentation:** <https://example.com/docs/claude>')
        self.assertEqual(errors(text), [])
        text = self.changed('**Support-Kontakt:** support@example.com', '**Support-Kontakt:** <support@example.com>')
        self.assertEqual(errors(text), [])
        text = self.changed('Fasse meine Notizen zum', 'Fasse meine Notizen<br>zum')
        self.assertEqual(errors(text), [])
        text = self.changed('**Kategorien:** Produktivität', '**Kategorien:** Produktivität <!-- im Portal prüfen -->')
        self.assertEqual(errors(text), [])

    def test_umlauts_count_as_one_character(self):
        self.assertEqual(errors(self.changed('**Servername:** Notizbuch', '**Servername:** ' + 'ü' * 100)), [])

    def test_tool_hints(self):
        text = self.changed('| Notizen suchen | readOnlyHint |', '| Notizen suchen | readOnlyHint, destructiveHint |')
        self.assertTrue(any('genau readOnlyHint oder destructiveHint' in e for e in errors(text)))
        text = self.changed('| Notizen suchen |', '|  |')
        self.assertTrue(any('title fehlt' in e for e in errors(text)))

    def test_oauth_rules(self):
        self.assertTrue(any('PKCE' in e for e in errors(self.changed('**PKCE:** S256', '**PKCE:** plain'))))
        text = self.changed('**Auth-Typ:** oauth_dcr', '**Auth-Typ:** oauth_anthropic_creds')
        self.assertTrue(any('Client ID ist bei oauth_anthropic_creds Pflicht' in e for e in errors(text)))
        text = self.changed('**Verbindungsart:** eine URL', '**Verbindungsart:** mehrere URLs')
        self.assertTrue(any('Verified' in w for w in warnings(text)))

    def test_unchecked_box_and_open_points(self):
        text = self.changed('- [x] Keine Finanztransaktionen', '- [ ] Keine Finanztransaktionen')
        self.assertTrue(any('Keine Finanztransaktionen' in e for e in errors(text)))
        text = self.example + '\n- Icon-Größe im Portal ablesen\n'
        self.assertTrue(any('1 offene Punkte' in w for w in warnings(text)))

    def test_secret_warning(self):
        text = self.example + '\n**Client Secret:** abc123geheim\n'
        self.assertTrue(any('Geheimnis' in w for w in warnings(text)))
        text = self.example + '\nAuthorization: Bearer abcdefghijklmnopqrstuvwxyz0123\n'
        self.assertTrue(any('Token' in w for w in warnings(text)))
        self.assertEqual(warnings(self.example + '\n**Client Secret:** nur im Portal\n'), [])


if __name__ == '__main__':
    unittest.main()
