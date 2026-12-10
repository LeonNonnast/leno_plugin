import json
import re
import sys
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
SKILLS = sorted((ROOT / 'skills').glob('*/SKILL.md'))
COMMON = ROOT / 'skills' / 'leno-guide' / 'scripts' / 'leno_common.py'

# Skills, die bereits in dieses Plugin übernommen sind. Bei jeder Übernahme ergänzen.
MIGRATED = {'leno-problem-value', 'leno-core-function', 'leno-intent', 'leno-setup'}
# Verweise auf Dateien, die erst mit einem noch fehlenden Skill kommen. Nur hier eintragen,
# was wirklich folgt; jeder andere fehlende Verweis lässt den Test scheitern.
PENDING_REFS = {'../leno-guide/references/session-start.md'}  # folgt mit der SKILL.md von leno-guide


class Skills(unittest.TestCase):
    def test_expected_skills_present(self):
        self.assertEqual({p.parent.name for p in SKILLS}, MIGRATED)

    def test_frontmatter(self):
        for path in SKILLS:
            with self.subTest(skill=path.parent.name):
                head = path.read_text(encoding='utf-8').split('---', 2)[1]
                self.assertRegex(head, r'(?m)^name: ' + re.escape(path.parent.name) + r'$')
                self.assertRegex(head, r'(?m)^description: \S')

    def test_referenced_files_exist(self):
        for path in SKILLS:
            text = path.read_text(encoding='utf-8')
            refs = set(re.findall(r'`((?:\.\./leno-[a-z-]+/)?(?:references|templates)/[^`]+)`', text))
            # Skriptpfade auch innerhalb von Befehlen, z. B. `python3 ../leno-guide/scripts/create.py concept`.
            refs |= {r.rstrip('.') for r in re.findall(
                r'(?<![\w./-])((?:\.\./leno-[a-z-]+/)?scripts/[\w./-]+\.(?:py|sh))', text)}
            for ref in sorted(refs):
                if ref in PENDING_REFS:
                    continue
                with self.subTest(skill=path.parent.name, ref=ref):
                    self.assertTrue((path.parent / ref).is_file())
            self.assertNotIn('PLUGIN_ROOT', text)

    def test_script_references_are_checked(self):
        text = (ROOT / 'skills' / 'leno-setup' / 'SKILL.md').read_text(encoding='utf-8')
        self.assertIn('scripts/leno_check.py', text)
        self.assertIn('../leno-guide/scripts/create.py', text)

    def test_pending_refs_are_still_missing(self):
        # Sobald eine ausstehende Datei existiert, gehört sie aus PENDING_REFS entfernt.
        for ref in PENDING_REFS:
            with self.subTest(ref=ref):
                self.assertFalse((ROOT / 'skills' / 'leno-guide' / ref).is_file())

    @unittest.skipUnless((ROOT / 'skills' / 'leno-guide' / 'SKILL.md').is_file(),
                         'SKILL.md von leno-guide ist noch nicht übernommen')
    def test_listed_perspectives_exist(self):
        text = (ROOT / 'skills' / 'leno-guide' / 'SKILL.md').read_text(encoding='utf-8')
        for name in re.findall(r'^\| `(leno-[a-z-]+)` \|', text, re.M):
            with self.subTest(skill=name):
                self.assertTrue((ROOT / 'skills' / name / 'SKILL.md').is_file())

    def test_intent_template_is_valid(self):
        sys.path.insert(0, str(COMMON.parent))
        import leno_common
        text = (ROOT / 'skills' / 'leno-intent' / 'templates' / 'intent.md').read_text(encoding='utf-8')
        text = text.replace('{{id}}', 'I-0001').replace('{{type}}', 'feature').replace('{{title_yaml}}', '"Test"')
        data, errors = leno_common.parse_intent(text, 'intent.md')
        self.assertEqual(errors, [])
        self.assertEqual(data['tasks'][0]['duties'], [])

    def test_shared_parts_exist_only_in_leno_common(self):
        script = (ROOT / 'skills' / 'leno-setup' / 'scripts' / 'leno_check.py').read_text(encoding='utf-8')
        for name in ('def parse_yaml', 'def frontmatter', 'def parse_intent', 'DEFAULTS = {', 'VERSION = '):
            with self.subTest(part=name):
                self.assertNotIn(name, script)
                self.assertIn(name, COMMON.read_text(encoding='utf-8'))

    @unittest.skipUnless((ROOT / '.claude-plugin' / 'plugin.json').is_file(), 'Plugin-Manifest folgt')
    def test_plugin_version_matches_script(self):
        plugin = json.loads((ROOT / '.claude-plugin' / 'plugin.json').read_text(encoding='utf-8'))
        self.assertIn(f"VERSION = '{plugin['version']}'", COMMON.read_text(encoding='utf-8'))


if __name__ == '__main__':
    unittest.main()
