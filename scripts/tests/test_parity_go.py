"""Scoring tests with simulated go test output. No submitted code is run."""

import json
import shutil
import sys
import tempfile
import unittest
from pathlib import Path
from unittest.mock import patch

SCRIPTS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(SCRIPTS))
import parity_go


class GoReplayTest(unittest.TestCase):
    def fixture(self, task):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        work = Path(tmp.name) / task
        shutil.copytree(parity_go.BENCH / "fixtures" / task, work)
        return work

    def test_require_green_package_and_all_cases(self):
        def score(*actions, code=0):
            events = (
                json.dumps({"Test": name, "Action": action})
                for name, action in actions
            )
            return parity_go.inspect_report("\n".join(events), {"TestEco"}, code)["ok"]

        case, package = ("TestEco", "pass"), ("", "pass")
        self.assertTrue(score(case, package))
        self.assertFalse(score(package))
        self.assertFalse(score(case))
        self.assertFalse(score(case, ("", "fail")))
        self.assertFalse(score(case, package, code=1))
        self.assertFalse(score(("TestEco", "skip"), package))
        self.assertFalse(score(("TestEco/extra", "skip"), case, package))
        with self.assertRaises(ValueError):
            score(case, case, package)

    def test_input_integrity_before_any_command(self):
        with patch("parity_go.subprocess.run") as run:
            for name in ("go.mod", "TASK.md", "eco_test.go", "added_test.go"):
                work = self.fixture("t4")
                (work / name).write_bytes(b"changed")
                with self.assertRaises(ValueError):
                    parity_go.replay("t4", work)
            run.assert_not_called()

    def test_immutable_submissions_and_expected_extra_cases(self):
        for task, count in (("t4", 3), ("t6", 4), ("t8", 2)):
            work = self.fixture(task)
            with patch("parity_go.run_suite", return_value={"ok": True}) as run:
                scores = parity_go.replay(task, work)
            self.assertEqual(len(scores), 3 if task == "t8" else 2)
            calls = [call.args for call in run.call_args_list]
            self.assertEqual(len(set(args[0] for args in calls)), len(calls))
            self.assertEqual(calls[0][2], "")
            self.assertNotIn("extra_local_test.go", calls[0][1])
            self.assertFalse((work / "extra_local_test.go").exists())
            self.assertEqual(calls[-1][2], "^TestExtra")
            self.assertEqual(
                len(parity_go.TEST.findall(calls[-1][1]["extra_local_test.go"])), count
            )

    def test_full_failure_not_hidden_by_subset(self):
        with patch("parity_go.replay") as run, patch("builtins.print"):
            run.return_value = {"full": {"ok": False}, "inventory": {"ok": True}}
            with patch.object(sys, "argv", ["replay", "t8", "."]):
                self.assertEqual(parity_go.main(), 1)

    def test_input_changes_during_execution(self):
        work = self.fixture("t4")
        files = parity_go.checked_source("t4", work)
        with patch("parity_go.subprocess.run") as run:
            def change(*args, **kwargs):
                (work / "server.go").write_text("changed", encoding="utf-8")
            run.side_effect = change
            with self.assertRaises(ValueError):
                parity_go.run_suite(work, files)
