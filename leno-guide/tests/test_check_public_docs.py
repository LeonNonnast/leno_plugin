import shutil
import subprocess
import sys
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SKILL = ROOT / 'skills' / 'mcp-public-docs'
SCRIPT = SKILL / 'scripts' / 'check_public_docs.py'
TEMPLATES = SKILL / 'references' / 'templates'
EXAMPLE = Path(__file__).resolve().parent / 'fixtures' / 'public-docs'
sys.path.insert(0, str(SCRIPT.parent))
import check_public_docs  # noqa: E402


def run(*args):
    return subprocess.run([sys.executable, str(SCRIPT), *map(str, args)], capture_output=True, text=True,
                          env={'PYTHONDONTWRITEBYTECODE': '1'})


class CheckPublicDocs(unittest.TestCase):
    def setUp(self):
        self.tmp = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, self.tmp)
        self.folder = self.tmp / 'public'
        shutil.copytree(EXAMPLE, self.folder)

    def edit(self, name, old, new):
        path = self.folder / name
        text = path.read_text(encoding='utf-8')
        self.assertIn(old, text)
        path.write_text(text.replace(old, new, 1), encoding='utf-8')

    def errors(self, platform='all'):
        platforms = check_public_docs.PLATFORMS if platform == 'all' else (platform,)
        paths = {page: self.folder / name for page, (name, _) in check_public_docs.PAGES.items()}
        return [text for _, _, text in check_public_docs.check(paths, platforms).errors]

    def test_templates_unfilled_fail(self):
        result = run(TEMPLATES)
        self.assertEqual(result.returncode, 1)
        self.assertIn('Platzhalter nicht ausgefüllt: <Service name>', result.stdout)
        self.assertNotIn('Pflichtabschnitt fehlt', result.stdout)

    def test_templates_have_every_section(self):
        # Vorlagen und Skript kennen dieselben Abschnitte.
        for page, (name, titles) in check_public_docs.PAGES.items():
            text = (TEMPLATES / name).read_text(encoding='utf-8')
            for title in titles:
                with self.subTest(page=page, title=title):
                    self.assertIn(f'\n## {title}\n', text)
        for platform, pages in check_public_docs.REQUIRED.items():
            for page, titles in pages.items():
                for title in titles:
                    with self.subTest(platform=platform, title=title):
                        self.assertIn(title, check_public_docs.PAGES[page][1])

    def test_filled_example_passes_without_warnings(self):
        result = run(EXAMPLE, '--platform', 'all')
        self.assertEqual(result.returncode, 0, result.stdout)
        self.assertIn('Keine Fehler, 0 Warnungen', result.stdout)

    def test_missing_pages_per_platform(self):
        (self.folder / 'terms-of-use.md').unlink()
        (self.folder / 'docs-page.md').unlink()
        self.assertEqual(self.errors('claude'), ['Doku-Seite fehlt, verlangt von: claude'])
        self.assertEqual(self.errors('chatgpt'), ['Nutzungsbedingungen fehlt, verlangt von: chatgpt'])
        self.assertEqual(self.errors('alexa'), ['Nutzungsbedingungen fehlt, verlangt von: alexa'])
        (self.folder / 'support-page.md').unlink()
        self.assertIn('Support-Seite fehlt, verlangt von: chatgpt', self.errors('chatgpt'))
        self.assertNotIn('Support-Seite fehlt, verlangt von: alexa', ' '.join(self.errors('alexa')))

    def test_required_section_per_platform(self):
        self.edit('privacy-policy.md', '## Your choices and rights', '## Options')
        self.assertIn('Pflichtabschnitt fehlt: „## Your choices and rights“', self.errors('chatgpt'))
        self.assertEqual(self.errors('claude'), [])
        self.assertEqual(self.errors('alexa'), [])

    def test_alexa_needs_data_section_in_terms(self):
        self.edit('terms-of-use.md', '## Data retention, deletion and use', '## Your data')
        self.assertIn('Pflichtabschnitt fehlt: „## Data retention, deletion and use“', self.errors('alexa'))
        self.assertEqual(self.errors('chatgpt'), [])

    def test_empty_section_and_comment_only(self):
        path = self.folder / 'privacy-policy.md'
        text = path.read_text(encoding='utf-8')
        head, rest = text.split('## Retention and deletion\n', 1)
        rest = rest.split('## Your choices and rights', 1)[1]
        path.write_text(head + '## Retention and deletion\n\n<!-- noch offen -->\n\n## Your choices and rights' + rest,
                        encoding='utf-8')
        self.assertIn('Pflichtabschnitt leer: „## Retention and deletion“', self.errors('alexa'))

    def test_placeholder_found_but_links_and_tags_allowed(self):
        self.edit('support-page.md', 'two business days', '<Response time>')
        self.edit('docs-page.md', '## Support\n', '## Support\n\nSee <https://tidynotes.invalid/support> or '
                  'write to <support@tidynotes.invalid>.<br>\n')
        errors = self.errors()
        self.assertEqual(errors, ['Platzhalter nicht ausgefüllt: <Response time>'])

    def test_heading_variants_bom_and_umlauts(self):
        self.edit('privacy-policy.md', '## Your choices and rights', '## **Your Choices and Rights:** ##')
        self.edit('privacy-policy.md', '## Contact\n', '## Contact\n\nFragen? Schreiben Sie uns – Größe, Grüße.\n')
        path = self.folder / 'privacy-policy.md'
        path.write_text('﻿' + path.read_text(encoding='utf-8'), encoding='utf-8')
        self.assertEqual(self.errors(), [])

    def test_code_blocks(self):
        # Überschriften und Zeilen mit # in Codeblöcken zählen nicht; Platzhalter dort nur als Warnung.
        self.edit('docs-page.md', '## Usage\n', '## Benutzung\n')
        self.edit('docs-page.md', '## Setup\n', '## Setup\n\n```bash\n# Server prüfen\n## Usage\n'
                  'curl -H "Authorization: Bearer <token>" https://tidynotes.invalid/mcp\n```\n')
        self.assertIn('Pflichtabschnitt fehlt: „## Usage“', self.errors('claude'))
        self.edit('docs-page.md', '## Benutzung\n', '## Usage\n')
        self.assertEqual(self.errors(), [])
        paths = {page: self.folder / name for page, (name, _) in check_public_docs.PAGES.items()}
        warnings = [text for _, _, text in check_public_docs.check(paths, check_public_docs.PLATFORMS).warnings]
        self.assertIn('Platzhalter im Codeblock: <token> – prüfen, ob Beispiel', warnings)
        # Kleingeschriebene Wörter außerhalb von Code sind Platzhalter, keine HTML-Tags.
        self.edit('support-page.md', 'two business days', '<days>')
        self.assertEqual(self.errors(), ['Platzhalter nicht ausgefüllt: <days>'])

    def test_warnings_for_example_domain_and_date(self):
        self.edit('docs-page.md', 'Last updated: 2026-12-16', 'Last updated: soon')
        self.edit('support-page.md', 'support@tidynotes.invalid', 'support@example.com')
        paths = {page: self.folder / name for page, (name, _) in check_public_docs.PAGES.items()}
        warnings = [text for _, _, text in check_public_docs.check(paths, check_public_docs.PLATFORMS).warnings]
        self.assertIn('Datum fehlt: Zeile „Last updated: JJJJ-MM-TT“', warnings)
        self.assertIn('Beispiel-Domain example.* – echte URL eintragen', warnings)

    def test_custom_paths_and_bad_calls(self):
        renamed = self.tmp / 'privacy.md'
        (self.folder / 'privacy-policy.md').rename(renamed)
        self.assertEqual(run(self.folder, '--platform', 'alexa').returncode, 1)
        self.assertEqual(run(self.folder, '--platform', 'alexa', '--privacy', renamed).returncode, 0)
        self.assertEqual(run(self.tmp / 'missing').returncode, 2)
        self.assertEqual(run(self.folder, '--platform', 'gemini').returncode, 2)


if __name__ == '__main__':
    unittest.main()
