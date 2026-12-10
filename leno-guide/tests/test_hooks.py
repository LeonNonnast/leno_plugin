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

    def run_with_fake_leno(self, command, body):
        with tempfile.TemporaryDirectory() as bin_dir:
            fake = Path(bin_dir) / 'leno'
            fake.write_text('#!/bin/sh\n' + body + '\n', encoding='utf-8')
            fake.chmod(0o755)
            env = {**os.environ, 'PATH': bin_dir + os.pathsep + '/usr/bin:/bin'}
            return subprocess.run([shutil.which('sh'), '-c', command], input='{}', env=env,
                                  capture_output=True, text=True)

    @unittest.skipUnless(shutil.which('sh'), 'sh fehlt')
    def test_exit_2_does_not_block(self):
        # Exit 2 hieße für Claude Code „blockieren“; leno liefert 2 bei Aufruffehlern
        # (älteres leno ohne `intent hook`) und bei Abstürzen. Dann warnen und durchlassen.
        for event in ('SessionStart', 'PreToolUse'):
            for _, h in commands(event):
                with self.subTest(event=event):
                    run = self.run_with_fake_leno(h['command'], 'echo "unbekannter Intent-Befehl" >&2; exit 2')
                    self.assertEqual(run.returncode, 0, run.stderr)
                    out = json.loads(run.stdout)
                    self.assertIn('leno zu alt oder abgestürzt', out['systemMessage'])
                    self.assertNotIn('hookSpecificOutput', out)

    @unittest.skipUnless(shutil.which('sh'), 'sh fehlt')
    def test_passes_leno_answer_and_exit_through(self):
        answer = '{"hookSpecificOutput": {"hookEventName": "PreToolUse", "permissionDecision": "deny"}}'
        for event in ('SessionStart', 'PreToolUse'):
            for _, h in commands(event):
                with self.subTest(event=event):
                    run = self.run_with_fake_leno(h['command'], f"cat >/dev/null; printf '%s\\n' '{answer}'")
                    self.assertEqual(run.returncode, 0, run.stderr)
                    self.assertEqual(json.loads(run.stdout), json.loads(answer))
                    run = self.run_with_fake_leno(h['command'], 'echo kaputt >&2; exit 1')
                    self.assertEqual((run.returncode, run.stdout), (1, ''))
                    self.assertIn('kaputt', run.stderr)


if __name__ == '__main__':
    unittest.main()
