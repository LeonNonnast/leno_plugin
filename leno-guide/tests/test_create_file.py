import contextlib
import io
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from unittest import mock

ROOT = Path(__file__).resolve().parents[1]
SCRIPT = ROOT / 'skills/leno-guide/scripts/create.py'
sys.path.insert(0, str(ROOT / 'skills/leno-guide/scripts'))
from leno_common import parse_intent
import create

# Typen, deren Skill und Vorlage noch nicht in diesem Plugin liegen.
WITHOUT_TEMPLATE = [
    ('trd', ['--id', 'TRD-0001']), ('adr', ['--id', 'ADR-0001']),
    ('readme', []), ('agents', []), ('changelog', []),
]
INTENT_TEMPLATE = ('---\nid: {{id}}\ntype: {{type}}\ntitle: {{title_yaml}}\nstatus: planned\n'
                   'tasks:\n  - id: T1\n    title: Ergebnis\n    duties: []\n    status: open\n---\n')


class CreateFiles(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory(prefix='leno project ')
        self.root = Path(self.tmp.name)

    def tearDown(self):
        self.tmp.cleanup()

    def run_tool(self, *args, script=SCRIPT, root=None, cwd=None):
        return subprocess.run([sys.executable, str(script), *args, '--root', str(root or self.root)],
                              cwd=cwd, text=True, capture_output=True)

    def write(self, path, text):
        path = self.root / path
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(text, encoding='utf-8')

    def created(self, *args, **kwargs):
        result = self.run_tool(*args, **kwargs)
        self.assertEqual(result.returncode, 0, result.stderr)
        return Path(json.loads(result.stdout)['path'])

    def test_concept_uses_plugin_template(self):
        path = self.created('concept', '--title', 'Export')
        self.assertEqual(path, self.root / 'CONCEPT.md')
        text = path.read_text()
        self.assertNotIn('{{', text)
        self.assertTrue(text.startswith('# Export – Konzept'))
        for heading in ['Vision', 'Mission', 'Problem', 'Ziel', 'Lösungsansatz', 'Nutzen und Mehrwert', 'Strategie']:
            self.assertIn(f'## {heading}', text)

    def test_feature_uses_plugin_template(self):
        path = self.created('feature', '--title', 'Objekte zeigen', '--slug', 'object-view')
        self.assertEqual(path, self.root / 'docs/features/object-view.md')
        text = path.read_text()
        self.assertNotIn('{{', text)
        self.assertTrue(text.startswith('# Feature: Objekte zeigen'))
        for heading in ['Verhalten und Nutzen', 'Umfang und Grenzen', 'Akzeptanzkriterien',
                        'Grenzfälle und Fehlerfälle', 'Verweise und offene Fachfragen']:
            self.assertIn(f'## {heading}', text)
        self.assertIn('- AC-01:', text)
        self.assertNotIn('[ ]', text)

    def test_types_without_template_abort_cleanly(self):
        for kind, args in WITHOUT_TEMPLATE:
            with self.subTest(kind=kind):
                result = self.run_tool(kind, *args, '--title', 'Export')
                self.assertEqual(result.returncode, 1)
                self.assertIn('noch keine Vorlage', result.stderr)
                self.assertNotIn('Traceback', result.stderr)
                self.assertEqual(list(self.root.iterdir()), [])

    def test_intent_is_valid_and_matches_arguments(self):
        # Standardvorlage aus dem Skill leno-intent.
        path = self.created('intent', '--id', 'I-0012', '--title', 'Fehler beheben', '--type', 'bugfix')
        self.assertEqual(path, self.root / 'docs' / 'intents' / 'I-0012-fehler-beheben.md')
        data, errors = parse_intent(path.read_text(), str(path))
        self.assertEqual(errors, [])
        self.assertEqual((data['id'], data['type'], data['status']), ('I-0012', 'bugfix', 'planned'))
        self.assertNotIn('{{', path.read_text())

    def test_intent_with_project_template(self):
        self.write('leno.yaml', 'files:\n  intent:\n    template: intent.md\n')
        self.write('intent.md', INTENT_TEMPLATE)
        path = self.created('intent', '--id', 'I-0013', '--title', 'Eigene Vorlage', '--type', 'docs')
        data, errors = parse_intent(path.read_text(), str(path))
        self.assertEqual(errors, [])
        self.assertEqual((data['id'], data['type']), ('I-0013', 'docs'))

    def test_project_paths_templates_and_value_precedence(self):
        self.write('leno.yaml', '''concept: planning/CONCEPT.md
files:
  values:
    project: Demo
    owner: Standard
  concept:
    template: templates/project.md
    values:
      owner: Projekt
''')
        self.write('templates/project.md', '# {{title}}\n{{project}} / {{owner}} / {{date}}\n')
        path = self.created('concept', '--set', 'owner=CLI')
        self.assertEqual(path, self.root / 'planning/CONCEPT.md')
        self.assertRegex(path.read_text(), r'# Demo\nDemo / CLI / \d{4}-\d{2}-\d{2}\n')
        path.unlink()
        self.assertIn(' / Projekt / ', self.created('concept').read_text())

    def test_overrides_only_paths_keep_default_template(self):
        self.write('leno.yaml', 'concept: planung/CONCEPT.md\n')
        path = self.created('concept', '--title', 'API')
        self.assertEqual(path, self.root / 'planung/CONCEPT.md')
        self.assertIn('## Lösungsansatz', path.read_text())

    def test_existing_file_is_not_overwritten(self):
        self.write('CONCEPT.md', 'Bestehender Inhalt')
        result = self.run_tool('concept')
        self.assertNotEqual(result.returncode, 0)
        self.assertEqual((self.root / 'CONCEPT.md').read_text(), 'Bestehender Inhalt')

    def test_duplicate_id_with_other_slug_is_rejected(self):
        self.write('leno.yaml', 'adr_dir: decisions\nfiles:\n  adr:\n    template: adr.md\n')
        self.write('adr.md', '# {{id}} {{title}}\n')
        path = self.created('adr', '--id', 'ADR-0001', '--title', 'Erste Wahl')
        self.assertEqual(path, self.root / 'decisions/ADR-0001-erste-wahl.md')
        result = self.run_tool('adr', '--id', 'ADR-0001', '--title', 'Andere Wahl')
        self.assertNotEqual(result.returncode, 0)
        self.assertFalse((self.root / 'decisions/ADR-0001-andere-wahl.md').exists())
        self.assertFalse((self.root / 'docs').exists())

    def test_encoding_error_leaves_no_file(self):
        # Ungültiges UTF-8 im Titel: Abbruch ohne leere Datei, damit ein zweiter Aufruf nicht blockiert ist.
        result = subprocess.run([sys.executable, str(SCRIPT), 'concept', '--title', b'A\xff',
                                 '--root', str(self.root)], capture_output=True)
        self.assertEqual(result.returncode, 1, result.stderr)
        self.assertFalse((self.root / 'CONCEPT.md').exists())
        self.created('concept', '--title', 'Export')

    @unittest.skipUnless(sys.platform.startswith('linux'), 'RLIMIT_FSIZE/SIGXFSZ nur unter Linux geprüft')
    def test_write_error_removes_new_file(self):
        import resource
        import signal

        def small_limit():
            signal.signal(signal.SIGXFSZ, signal.SIG_IGN)
            resource.setrlimit(resource.RLIMIT_FSIZE, (10, 10))

        result = subprocess.run([sys.executable, str(SCRIPT), 'concept', '--title', 'Export',
                                 '--root', str(self.root)], capture_output=True, text=True,
                                preexec_fn=small_limit)
        self.assertEqual(result.returncode, 1, result.stderr)
        self.assertNotIn('Traceback', result.stderr)
        self.assertFalse((self.root / 'CONCEPT.md').exists())
        self.created('concept', '--title', 'Export')

    def test_failed_cleanup_keeps_original_error(self):
        original_open = Path.open

        class FailingWriter:
            def __init__(self, handle):
                self.handle = handle

            def __enter__(self):
                return self

            def __exit__(self, *exc):
                self.handle.close()

            def write(self, data):
                raise OSError('Plattenfehler beim Schreiben')

        def fake_open(path, mode='r', *args, **kwargs):
            handle = original_open(path, mode, *args, **kwargs)
            return FailingWriter(handle) if mode == 'xb' else handle

        stderr = io.StringIO()
        with mock.patch.object(Path, 'open', fake_open), \
                mock.patch.object(Path, 'unlink', side_effect=OSError('unlink verweigert')), \
                contextlib.redirect_stderr(stderr):
            code = create.main(['concept', '--title', 'Export', '--root', str(self.root)])
        self.assertEqual(code, 1)
        self.assertIn('Plattenfehler beim Schreiben', stderr.getvalue())
        self.assertNotIn('unlink verweigert', stderr.getvalue())

    def test_missing_template_message_names_cause(self):
        (self.root / 'skills/leno-decisions').mkdir(parents=True)
        with mock.patch.object(create, 'SKILLS', self.root / 'skills'):
            stderr = io.StringIO()
            with contextlib.redirect_stderr(stderr):
                self.assertEqual(create.main(['adr', '--id', 'ADR-0001', '--title', 'X',
                                              '--root', str(self.root)]), 1)
                self.assertEqual(create.main(['feature', '--title', 'X', '--root', str(self.root)]), 1)
        text = stderr.getvalue()
        self.assertIn('Vorlage adr.md im Skill leno-decisions fehlt', text)
        self.assertIn('Skill leno-core-function fehlt', text)

    def test_invalid_ids_slugs_and_missing_titles(self):
        for args in [('intent', '--id', '../x', '--title', 'Test'),
                     ('feature', '--title', 'Test', '--slug', '../../x'),
                     ('trd', '--id', 'TRD-0001')]:
            with self.subTest(args=args):
                self.assertNotEqual(self.run_tool(*args).returncode, 0)
        self.assertEqual(list(self.root.iterdir()), [])

    def test_missing_template_or_values_create_no_output(self):
        for template in ['missing.md', 'custom.md']:
            self.write('leno.yaml', f'files:\n  concept:\n    template: {template}\n')
            self.write('custom.md', '# {{unknown}}\n')
            self.assertNotEqual(self.run_tool('concept').returncode, 0)
            self.assertFalse((self.root / 'CONCEPT.md').exists())

    def test_paths_and_symlinks_cannot_escape_project(self):
        with tempfile.TemporaryDirectory() as outside:
            (self.root / 'outside').symlink_to(outside, target_is_directory=True)
            for cfg in ['concept: ../escape.md\n', 'concept: outside/escape.md\n',
                        'files:\n  concept:\n    template: ../template.md\n']:
                self.write('leno.yaml', cfg)
                self.assertNotEqual(self.run_tool('concept').returncode, 0)
            self.assertEqual(list(Path(outside).iterdir()), [])

    def test_invalid_config_does_not_fall_back_silently(self):
        for cfg in ['files: invalid\n', 'files:\n  typo:\n    template: x.md\n',
                    'files:\n  concept:\n    path: x.md\n', 'concept: /tmp/x.md\n']:
            self.write('leno.yaml', cfg)
            self.assertNotEqual(self.run_tool('concept').returncode, 0)
            self.assertFalse((self.root / 'CONCEPT.md').exists())

    def test_invalid_project_intent_template_rejected_before_write(self):
        self.write('leno.yaml', 'files:\n  intent:\n    template: intent.md\n')
        for template in ['# Kein Intent\n', '---\ntype: feature\nstatus: planned\ntasks: []\n---\n']:
            self.write('intent.md', template)
            result = self.run_tool('intent', '--id', 'I-0001', '--title', 'Test')
            self.assertNotEqual(result.returncode, 0)
            self.assertNotIn('Traceback', result.stderr)
            self.assertFalse((self.root / 'docs').exists())

    def test_git_root_used_from_subdirectory(self):
        subprocess.run(['git', 'init', '-q', str(self.root)], check=True)
        child = self.root / 'src'
        child.mkdir()
        result = subprocess.run([sys.executable, str(SCRIPT), 'concept'], cwd=child,
                                text=True, capture_output=True)
        self.assertEqual(result.returncode, 0, result.stderr)
        self.assertTrue((self.root / 'CONCEPT.md').exists())
        self.assertFalse((child / 'CONCEPT.md').exists())


if __name__ == '__main__':
    unittest.main()
