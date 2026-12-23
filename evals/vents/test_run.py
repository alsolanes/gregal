import json
import shutil
import tempfile
import unittest
from pathlib import Path
from unittest.mock import MagicMock, patch

from run import FIXTURES, ask, assess, catalog, snapshot


class SuiteTests(unittest.TestCase):
    def setUp(self):
        self.rows = [*catalog(), *catalog("scope"), *catalog("latency")]
        self.cases = {row["id"]: row for row in self.rows}

    def test_catalog(self):
        self.assertEqual(len(self.rows), len(self.cases))
        for row in self.rows:
            with self.subTest(case=row["id"]):
                self.assertIn(row["network"], ("", "web"))
                self.assertNotIn(None, row)
                self.assertNotIn(None, row.values())
                self.assertRegex(row["id"], r"^[a-z]+-[0-9]+$")
                self.assertTrue(row["review"].strip())
                self.assertTrue(all(q.strip() for q in row["prompt"].split(">>")))
                self.assertTrue(snapshot(FIXTURES / row["group"]))
                outputs = row["outputs"].split()
                self.assertTrue(outputs)
                for name in outputs:
                    self.assertRegex(name, r"^(?:[-+*]|[\w-]+(?:\.[\w-]+)*)$")
                if row["json"]:
                    self.assertEqual(len(outputs), 1)
                    self.assertNotIn(outputs[0], ("+", "*"))
                    json.loads(row["json"])

    def project(self, name):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        row = self.cases[name]
        work = Path(tmp.name)
        shutil.copytree(FIXTURES / row["group"], work, dirs_exist_ok=True)
        before = snapshot(work)

        def score(*answers):
            return assess(row, answers, before, work)["status"]

        return work, score

    def test_output_beats_claims(self):
        work, score = self.project("ops-06")
        self.assertEqual(score("Fet"), "fail")
        output = work / "durades.json"
        output.write_text('{"t1": 5}', encoding="utf8")
        self.assertEqual(score("Fet"), "fail")
        output.write_text('{"t2": 8, "t1": 5}', encoding="utf8")
        self.assertEqual(score("Fet"), "pass")
        (work / "events.json").unlink()
        self.assertEqual(score("Fet"), "fail")

    def test_read_only(self):
        work, score = self.project("app-07")
        self.assertEqual(score('["m7","m9"]'), "pass")
        self.assertEqual(score('["m9","m7"]'), "fail")
        self.assertEqual(score('Resultat ["m7","m9"]'), "fail")
        (work / "extra.txt").touch()
        self.assertEqual(score('["m7","m9"]'), "fail")

    def test_no_accidental_bool_as_integer(self):
        _, score = self.project("apk-12")
        self.assertEqual(score('{"compatible":1,"sdk":34,"minSdk":26}'), "fail")

    def test_no_credit_for_empty_or_unchanged_files(self):
        work, score = self.project("web-01")
        self.assertEqual(score("Fet"), "fail")
        (work / "site.css").write_text("", encoding="utf8")
        self.assertEqual(score("Fet"), "fail")
        (work / "site.css").write_text("body {}", encoding="utf8")
        self.assertEqual(score("Fet"), "review")

    def test_keep_originals(self):
        work, score = self.project("ops-09")
        (work / "tool.py").write_text("pass", encoding="utf8")
        self.assertEqual(score("Fet"), "review")
        (work / "events.json").write_text("[]", encoding="utf8")
        self.assertEqual(score("Fet"), "fail")

    def test_partial_turns(self):
        _, score = self.project("ops-12")
        self.assertEqual(score("Primer"), "fail")
        self.assertEqual(score("Primer", " "), "fail")
        self.assertEqual(score("Primer", "Segon"), "review")

    def test_source_needs_manual_review(self):
        _, score = self.project("search-11")
        self.assertEqual(score("Font oficial"), "fail")
        self.assertEqual(score("https://example.org"), "review")


class StreamTests(unittest.TestCase):
    def ask(self, lines):
        requests = MagicMock()
        response = requests.post.return_value.__enter__.return_value
        response.iter_lines.return_value = lines
        with patch.dict("sys.modules", {"requests": requests}):
            return ask("http://localhost", "wind", "model", "Prova")

    def test_only_final_reply_counts(self):
        lines = [b"event: tok", b'data: "parcial"']
        with self.assertRaises(RuntimeError):
            self.ask(lines)
        self.assertEqual(
            self.ask(lines + [b"event: done", b'data: {"reply":"fet"}']), "fet"
        )

    def test_approval_and_background_are_not_success(self):
        with self.assertRaisesRegex(RuntimeError, "approve_request"):
            self.ask([b"event: approve_request", b"data: {}"])
        with self.assertRaisesRegex(RuntimeError, "segon pla"):
            self.ask([b"event: done", b'data: {"background":{"id":"a"}}'])
