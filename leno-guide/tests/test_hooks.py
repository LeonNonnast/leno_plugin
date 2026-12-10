import json
import os
import shutil
import subprocess
import tempfile
import unittest
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
HOOKS = ROOT / 'hooks' / 'hooks.json'


def commands(event):
    data = json.loads(HOOKS.read_text(encoding='utf-8'))
    return [(group.get('matcher'), h) for group in data['hooks'][event] for h in group['hooks']]


class Hooks(unittest.TestCase):
    """Agenten-Hooks des Plugins (Feature intent-workflow, AC-06 und AC-09)."""

    def test_events_and_calls(self):
        data = json.loads(HOOKS.read_text(encoding='utf-8'))
        self.assertEqual(set(data['hooks']), {'SessionStart', 'PreToolUse'})
        [(_, start)] = commands('SessionStart')
        self.assertIn('leno intent hook session-start', start['command'])
        [(matcher, write)] = commands('PreToolUse')
        self.assertEqual(set(matcher.split('|')), {'Edit', 'Write', 'MultiEdit', 'NotebookEdit'})
        self.assertIn('leno intent hook pre-write', write['command'])
        for _, h in commands('SessionStart') + commands('PreToolUse'):
            self.assertEqual(h['type'], 'command')
            self.assertNotIn('PLUGIN_ROOT', h['command'])

    @unittest.skipUnless(shutil.which('sh'), 'sh fehlt')
    def test_without_leno_warns_and_lets_through(self):
        # Fehlt leno, melden die Hooks das und lassen durch (Vorschlag, offen).
        with tempfile.TemporaryDirectory() as empty:
            env = {**os.environ, 'PATH': empty}
            for event in ('SessionStart', 'PreToolUse'):
                for _, h in commands(event):
                    with self.subTest(event=event):
                        run = subprocess.run([shutil.which('sh'), '-c', h['command']], input='{}', env=env,
                                             capture_output=True, text=True)
                        self.assertEqual(run.returncode, 0, run.stderr)
                        out = json.loads(run.stdout)
                        self.assertIn('leno nicht gefunden', out['systemMessage'])
                        self.assertNotIn('hookSpecificOutput', out)


if __name__ == '__main__':
    unittest.main()
