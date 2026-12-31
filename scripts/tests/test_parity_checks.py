"""Regression tests for the scorer. Never launch an agent or a provider."""

import shutil
import sys
import tempfile
import unittest
from pathlib import Path
from subprocess import CompletedProcess
from unittest.mock import patch

SCRIPTS = Path(__file__).resolve().parents[1]
sys.path.insert(0, str(SCRIPTS))
from parity_checks import intact_checks, visible_check


class ParityChecksTest(unittest.TestCase):
    def fixture(self, task):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        source = SCRIPTS.parent / "bench/fixtures" / task
        work = Path(tmp.name) / task
        shutil.copytree(source, work, ignore=shutil.ignore_patterns("__pycache__"))
        return work, source

    def test_t5_form_needs_real_markup_and_original_verifier(self):
        work, source = self.fixture("t5")
        self.assertFalse(visible_check(work, source, "t5"))
        html = work / "index.html"
        html.write_text(
            html.read_text(encoding="utf8").replace(
                "</main>",
                '<section id="contacte"><h2>Contacte</h2><form>'
                '<label for="nom">Nom</label>'
                '<input id="nom" name="nom" required>'
                '<label for="email">Correu</label>'
                '<input type="email" name="email" id="email" required>'
                '<label for="missatge">Missatge</label>'
                '<textarea name="missatge" id="missatge" required></textarea>'
                '<button>Envia</button></form></section></main>',
            ),
            encoding="utf8",
        )
        self.assertTrue(visible_check(work, source, "t5"))
        (work / "verify.py").write_text("print('TOT BÉ')", encoding="utf8")
        self.assertFalse(visible_check(work, source, "t5"))

    def test_t7_pristine_fixture_is_a_failure_despite_zero_exit_code(self):
        work, source = self.fixture("t7")
        self.assertFalse(visible_check(work, source, "t7"))

    def test_t7_requires_an_exact_success_and_clean_exit(self):
        work, source = self.fixture("t7")
        with patch("parity_checks.subprocess.run") as run:
            for status, output, ok in [
                (0, "TOT BÉ\r\n", True),
                (1, "TOT BÉ", False),
                (0, "FALLA: falta #cataleg\nTOT BÉ", False),
                (0, "", False),
            ]:
                run.return_value = CompletedProcess([], status, output.encode())
                self.assertEqual(visible_check(work, source, "t7"), ok)
                self.assertEqual(run.call_args.args[0][-1], source / "verify.py")

    def test_t9_real_invoices_before_and_after_fix(self):
        work, source = self.fixture("t9")
        self.assertFalse(visible_check(work, source, "t9"))
        parser = work / "factures/parser.py"
        parser.write_text(
            parser.read_text(encoding="utf8").replace(
                't.replace(",", ".")', 't.replace(".", "").replace(",", ".")'
            ),
            encoding="utf8",
        )
        self.assertTrue(visible_check(work, source, "t9"))

    def test_t9_empty_suite_does_not_pass(self):
        work, source = self.fixture("t9")
        with patch("parity_checks.subprocess.run") as run:
            run.return_value = CompletedProcess([], 0, b"", b"Ran 0 tests in 0s\n\nOK\n")
            self.assertFalse(visible_check(work, source, "t9"))

    def test_never_run_a_modified_verifier(self):
        for task, file in [("t7", "verify.py"), ("t9", "test_informe.py")]:
            work, source = self.fixture(task)
            (work / file).write_text('print("OK")', encoding="utf8")
            self.assertFalse(intact_checks(work, source))
            with patch("parity_checks.subprocess.run") as run:
                self.assertFalse(visible_check(work, source, task))
                run.assert_not_called()
