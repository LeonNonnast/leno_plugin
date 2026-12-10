import json
import os
import shutil
import subprocess
import sys
import tempfile
import textwrap
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SCRIPT = ROOT / 'skills' / 'leno-setup' / 'scripts' / 'leno_check.py'
sys.path.insert(0, str(SCRIPT.parent))
import leno_check  # noqa: E402

ENV = {**os.environ, 'GIT_AUTHOR_NAME': 'Leno Test', 'GIT_AUTHOR_EMAIL': 'test@example.invalid',
       'GIT_COMMITTER_NAME': 'Leno Test', 'GIT_COMMITTER_EMAIL': 'test@example.invalid'}
for var in ('PYTHONDONTWRITEBYTECODE', 'GITHUB_HEAD_REF', 'GITHUB_REF_NAME', 'SYSTEM_PULLREQUEST_SOURCEBRANCH', 'BUILD_SOURCEBRANCH'):
    ENV.pop(var, None)


def intent(iid='I-0001', type_='feature', status='in_progress', tasks=None):
    tasks = tasks if tasks is not None else [('T1', 'in_progress', '[trd:TRD-0001, test]')]
    body = ''.join(f'  - id: {t}\n    title: Ergebnis {t}\n    duties: {d}\n    status: {s}\n' for t, s, d in tasks)
    return f'---\nid: {iid}\ntype: {type_}\ntitle: Test\nstatus: {status}\ntasks:\n{body}---\n\n## Ziel\nTest.\n'


class Repo:
    def __init__(self, tmp):
        self.path = Path(tmp)
        self.git('init', '-q', '-b', 'main')
        subprocess.run([sys.executable, str(SCRIPT), 'install'], cwd=self.path, env=ENV, check=True,
                       capture_output=True)
        self.write('CHANGELOG.md', '# Changelog\n')
        self.write('CONCEPT.md', '# Konzept\n')
        self.write('docs/trd/TRD-0001-export.md', '# TRD\n')
        self.write('docs/adr/ADR-0001-start.md', '# ADR\n')
        self.commit('chore: start\n\nLeno-Exempt: all – Initialisierung')

    def git(self, *args):
        return subprocess.run(['git', *args], cwd=self.path, env=ENV, capture_output=True, text=True)

    def write(self, rel, text):
        p = self.path / rel
        p.parent.mkdir(parents=True, exist_ok=True)
        p.write_text(text, encoding='utf-8')
        self.git('add', rel)

    def commit(self, msg, verify=True):
        r = self.git('commit', '-q', '-m', msg, *([] if verify else ['--no-verify']))
        return r.returncode, r.stderr

    def script(self, *args):
        return subprocess.run([sys.executable, str(self.path / '.leno' / 'leno_check.py'), *args],
                              cwd=self.path, env=ENV, capture_output=True, text=True)


class YamlSubset(unittest.TestCase):
    def test_intent_structure(self):
        data = leno_check.frontmatter(intent(tasks=[('T1', 'open', '[trd:TRD-0001, "docs:docs/*.md"]')]))
        self.assertEqual(data['tasks'][0]['duties'], ['trd:TRD-0001', 'docs:docs/*.md'])
        self.assertEqual(data['status'], 'in_progress')

    def test_comments_and_block_lists(self):
        data = leno_check.parse_yaml('a: x  # Kommentar\nb:\n  - eins\n  - "zwei # kein Kommentar"\nc: []\n')
        self.assertEqual(data, {'a': 'x', 'b': ['eins', 'zwei # kein Kommentar'], 'c': []})

    def test_bom_is_ignored(self):
        data = leno_check.frontmatter('\ufeff' + intent())
        self.assertEqual(data['id'], 'I-0001')
        self.assertEqual(leno_check.parse_yaml('\ufeffmode: warn\n'), {'mode': 'warn'})

    def test_default_config_parses(self):
        cfg = leno_check.parse_yaml(leno_check.DEFAULT_CONFIG_TEXT)
        self.assertEqual(cfg['test_patterns'], leno_check.DEFAULTS['test_patterns'])
        self.assertEqual(cfg['dependency_patterns'], leno_check.DEFAULTS['dependency_patterns'])


class Flow(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.repo = Repo(self.tmp.name)

    def tearDown(self):
        self.tmp.cleanup()

    def branch(self, name='feature/I-0001-export'):
        self.repo.git('checkout', '-q', '-b', name)

    def assertFails(self, rule, result):
        code, err = result
        self.assertNotEqual(code, 0, err)
        self.assertIn(f'LENO {rule}', err)

    def assertPasses(self, result):
        code, err = result
        self.assertEqual(code, 0, err)

    def test_main_without_intent_blocked(self):
        self.repo.write('src/app.py', 'x = 1\n')
        self.assertFails('L1', self.repo.commit('feat: x'))

    def test_exempt_without_reason_rejected(self):
        self.repo.write('src/app.py', 'x = 1\n')
        self.assertFails('L0', self.repo.commit('feat: x\n\nLeno-Exempt: all'))

    def test_planned_allows_only_planning_files(self):
        self.branch()
        self.repo.write('docs/intents/I-0001-export.md', intent(status='planned'))
        self.repo.write('docs/trd/TRD-0001-export.md', '# TRD\nEntwurf\n')
        self.repo.write('docs/features/export.md', '# Export\nFachliche Kriterien\n')
        self.assertPasses(self.repo.commit('docs: plane Export'))
        self.repo.write('src/app.py', 'x = 1\n')
        self.assertFails('L1', self.repo.commit('feat: zu früh\n\nTask: I-0001/T1'))

    def test_trailer_required_and_multiple_commits_per_task(self):
        self.branch()
        self.repo.write('docs/intents/I-0001-export.md', intent())
        self.repo.write('src/app.py', 'x = 1\n')
        self.assertFails('L2', self.repo.commit('feat: ohne trailer'))
        self.assertPasses(self.repo.commit('feat: teil 1\n\nTask: I-0001/T1'))
        self.repo.write('docs/trd/TRD-0001-export.md', '# TRD\nAngepasst\n')
        self.assertPasses(self.repo.commit('docs: trd\n\nTask: I-0001/T1'))
        self.repo.write('tests/test_app.py', 'def test(): pass\n')
        self.repo.write('docs/intents/I-0001-export.md', intent(tasks=[('T1', 'done', '[trd:TRD-0001, test]')]))
        self.assertPasses(self.repo.commit('test: abschluss T1\n\nTask: I-0001/T1'))

    def test_unknown_task_rejected(self):
        self.branch()
        self.repo.write('docs/intents/I-0001-export.md', intent())
        self.repo.write('src/app.py', 'x = 1\n')
        self.assertFails('L2', self.repo.commit('feat: x\n\nTask: I-0001/T9'))

    def test_task_done_requires_duties_or_exemption(self):
        self.branch()
        self.repo.write('docs/intents/I-0001-export.md', intent())
        self.repo.write('src/app.py', 'x = 1\n')
        self.assertPasses(self.repo.commit('feat: x\n\nTask: I-0001/T1'))
        self.repo.write('docs/intents/I-0001-export.md', intent(tasks=[('T1', 'done', '[trd:TRD-0001, test]')]))
        code, err = self.repo.commit('feat: fertig\n\nTask: I-0001/T1')
        self.assertFails('L3', (code, err))
        self.assertIn('trd:TRD-0001', err)
        self.assertPasses(self.repo.commit(
            'feat: fertig\n\nTask: I-0001/T1\nLeno-Exempt: trd – Design unverändert\nLeno-Exempt: test – nur Konfiguration'))

    def test_concept_change_does_not_force_adr(self):
        self.branch()
        self.repo.write('docs/intents/I-0001-export.md', intent())
        self.repo.write('CONCEPT.md', '# Konzept\nNeues Ziel\n')
        self.assertPasses(self.repo.commit('docs: ziel\n\nTask: I-0001/T1'))
        self.repo.write('docs/adr/ADR-0002-ziel.md', '# ADR\n')
        self.assertPasses(self.repo.commit('docs: ziel\n\nTask: I-0001/T1'))

    def test_feature_can_close_without_unnecessary_design_or_changelog(self):
        self.branch()
        self.repo.write('docs/intents/I-0001-export.md', intent(
            status='done', tasks=[('T1', 'done', '[]')]))
        self.repo.write('src/app.py', 'x = 1\n')
        self.assertPasses(self.repo.commit('feat: export\n\nTask: I-0001/T1'))

    def test_explicit_changelog_duty_is_still_enforced(self):
        self.branch()
        self.repo.write('docs/intents/I-0001-export.md', intent(
            status='done', tasks=[('T1', 'done', '[changelog]')]))
        self.repo.write('src/app.py', 'x = 1\n')
        self.assertFails('L3', self.repo.commit('feat: export\n\nTask: I-0001/T1'))
        self.repo.write('CHANGELOG.md', '# Changelog\n- Export verfügbar.\n')
        self.assertPasses(self.repo.commit('feat: export\n\nTask: I-0001/T1'))

    def test_docs_intent_limits_scope(self):
        self.branch('docs/I-0001-handbuch')
        self.repo.write('docs/intents/I-0001-handbuch.md',
                        intent(type_='docs', tasks=[('T1', 'in_progress', '["docs:docs/manual/*.md"]')]))
        self.repo.write('docs/manual/start.md', '# Start\n')
        self.assertPasses(self.repo.commit('docs: start\n\nTask: I-0001/T1'))
        self.repo.write('src/app.py', 'x = 1\n')
        self.assertFails('L4', self.repo.commit('docs: code\n\nTask: I-0001/T1'))

    def test_intent_close_needs_tasks_and_type_minimum(self):
        self.branch('fix/I-0001-absturz')
        self.repo.write('docs/intents/I-0001-absturz.md',
                        intent(type_='bugfix', tasks=[('T1', 'in_progress', '[]'), ('T2', 'open', '[]')]))
        self.repo.write('src/app.py', 'x = 1\n')
        self.assertPasses(self.repo.commit('fix: absturz\n\nTask: I-0001/T1'))
        self.repo.write('docs/intents/I-0001-absturz.md',
                        intent(type_='bugfix', status='done', tasks=[('T1', 'done', '[]'), ('T2', 'open', '[]')]))
        code, err = self.repo.commit('chore: abschluss\n\nTask: I-0001/T1')
        self.assertFails('L6', (code, err))
        self.assertIn('offene Tasks: T2', err)
        self.assertIn('LENO L4', err)
        self.repo.write('docs/intents/I-0001-absturz.md',
                        intent(type_='bugfix', status='done', tasks=[('T1', 'done', '[test]'), ('T2', 'cancelled', '[]')]))
        self.repo.write('tests/test_app.py', 'def test(): pass\n')
        self.repo.write('CHANGELOG.md', '# Changelog\n- Absturz behoben\n')
        self.assertPasses(self.repo.commit('fix: abschluss\n\nTask: I-0001/T1'))
        self.repo.write('src/app.py', 'x = 2\n')
        self.assertFails('L1', self.repo.commit('fix: danach\n\nTask: I-0001/T1'))

    def test_fixup_and_intent_only_commits_need_no_trailer(self):
        self.branch()
        self.repo.write('docs/intents/I-0001-export.md', intent())
        self.assertPasses(self.repo.commit('docs: intent'))
        self.repo.write('src/app.py', 'x = 1\n')
        self.assertPasses(self.repo.commit('fixup! feat: x'))

    def test_warn_mode_lets_commit_pass(self):
        cfg = self.repo.path / 'leno.yaml'
        cfg.write_text(cfg.read_text(encoding='utf-8').replace('mode: strict', 'mode: warn'), encoding='utf-8')
        self.repo.git('add', 'leno.yaml')
        code, err = self.repo.commit('chore: warn')
        self.assertEqual(code, 0)
        self.assertIn('LENO L1', err)

    def test_range_catches_no_verify(self):
        self.branch()
        self.repo.write('docs/intents/I-0001-export.md', intent())
        self.repo.write('src/app.py', 'x = 1\n')
        self.assertPasses(self.repo.commit('feat: ok\n\nTask: I-0001/T1'))
        self.repo.write('src/app.py', 'x = 2\n')
        self.assertPasses(self.repo.commit('feat: umgangen', verify=False))
        r = self.repo.script('range', 'main', 'HEAD', '--branch', 'feature/I-0001-export')
        self.assertEqual(r.returncode, 1, r.stderr)
        self.assertIn('umgangen', r.stderr)
        self.assertIn('LENO L2', r.stderr)

    def test_status_and_next_id(self):
        self.branch()
        self.repo.write('docs/intents/I-0001-export.md', intent())
        self.assertPasses(self.repo.commit('docs: intent'))
        self.repo.git('checkout', '-q', 'main')
        self.assertEqual(self.repo.script('next-id').stdout.strip(), 'I-0002')
        self.repo.git('branch', 'feature/I-0007-anderswo')  # Branch ohne Intent-Datei zählt mit
        self.assertEqual(self.repo.script('next-id').stdout.strip(), 'I-0008')
        self.repo.git('checkout', '-q', 'feature/I-0001-export')
        rows = json.loads(self.repo.script('status', '--json').stdout)
        self.assertEqual(rows[0]['id'], 'I-0001')
        self.assertEqual(rows[0]['tasks'][0]['duties'], ['trd:TRD-0001', 'test'])

    def test_install_is_idempotent_and_keeps_existing_hook(self):
        hook = self.repo.path / '.git' / 'hooks' / 'commit-msg'
        hook.write_text('#!/bin/sh\necho eigener-hook\n', encoding='utf-8')
        for _ in range(2):
            self.repo.script('install')
        text = hook.read_text(encoding='utf-8')
        self.assertEqual(text.count(leno_check.MARKER), 1)
        self.assertIn('eigener-hook', text)

    def test_install_copies_shared_module_with_same_version(self):
        leno = self.repo.path / '.leno'
        self.assertTrue((leno / 'leno_common.py').is_file())
        self.assertEqual((leno / 'leno_common.py').read_bytes(),
                         (SCRIPT.parents[2] / 'leno-guide' / 'scripts' / 'leno_common.py').read_bytes())
        self.assertEqual(self.repo.script('version').stdout.strip(), leno_check.VERSION)

    def test_missing_shared_module_gives_clear_message(self):
        (self.repo.path / '.leno' / 'leno_common.py').unlink()
        run = self.repo.script('version')
        self.assertNotEqual(run.returncode, 0)
        self.assertIn('leno_common.py fehlt', run.stderr)
        self.assertNotIn('Traceback', run.stderr)

    def test_hook_leaves_no_bytecode_cache(self):
        self.repo.write('docs/notiz.md', 'x\n')
        self.repo.commit('docs: notiz\n\nLeno-Exempt: all – Test')
        self.repo.script('status')
        self.assertFalse((self.repo.path / '.leno' / '__pycache__').exists())

    def test_plugin_versions_match(self):
        common = SCRIPT.parents[2] / 'leno-guide' / 'scripts' / 'leno_common.py'
        self.assertIn(f"VERSION = '{leno_check.REQUIRES_COMMON}'", common.read_text(encoding='utf-8'))

    def test_mismatched_common_version_is_reported(self):
        common = self.repo.path / '.leno' / 'leno_common.py'
        common.write_text(common.read_text(encoding='utf-8').replace(
            f"VERSION = '{leno_check.REQUIRES_COMMON}'", "VERSION = '9.9.9'"), encoding='utf-8')
        run = self.repo.script('version')
        self.assertEqual(run.returncode, 1)
        self.assertIn(f'Version 9.9.9, erwartet {leno_check.REQUIRES_COMMON}', run.stderr)
        self.assertIn('install', run.stderr)

    def test_foreign_common_outside_leno_is_not_loaded(self):
        with tempfile.TemporaryDirectory() as tmp:
            base = Path(tmp)
            (base / 'proj' / '.leno').mkdir(parents=True)
            shutil.copy2(SCRIPT, base / 'proj' / '.leno' / 'leno_check.py')
            for foreign in (base / 'leno-guide' / 'scripts', base / 'proj'):
                foreign.mkdir(parents=True, exist_ok=True)
                (foreign / 'leno_common.py').write_text("raise SystemExit('FREMD geladen')\n", encoding='utf-8')
            run = subprocess.run([sys.executable, str(base / 'proj' / '.leno' / 'leno_check.py'), 'version'],
                                 cwd=base / 'proj', env=ENV, capture_output=True, text=True)
            self.assertEqual(run.returncode, 1)
            self.assertIn('leno_common.py fehlt', run.stderr)
            self.assertNotIn('FREMD', run.stderr + run.stdout)

    def test_without_config_nothing_is_checked(self):
        (self.repo.path / 'leno.yaml').unlink()
        self.repo.write('src/app.py', 'x = 1\n')
        self.assertPasses(self.repo.commit('feat: ohne leno'))


if __name__ == '__main__':
    unittest.main()
