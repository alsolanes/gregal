import importlib.util
from pathlib import Path
import tempfile
import unittest
from unittest.mock import Mock, patch

spec = importlib.util.spec_from_file_location("updater", Path(__file__).with_name("gregal-backend-update.py"))
u = importlib.util.module_from_spec(spec)
spec.loader.exec_module(u)
wait_ready = u.wait_ready


class UpdateTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.file = self.root / "installed"
        self.file.write_bytes(b"old")
        self.new = self.root / "candidate"
        self.new.write_bytes(b"new")
        self.units = {u.TIMER: "active", "gregal-rutines.service": "inactive"}
        self.commands = []

        def ctl(action, unit, *args):
            if action == "show":
                return self.units[unit]
            self.commands.append((action, unit))

        mocks = patch.multiple(u, STATE=self.root, BIN=self.file, ctl=ctl, healthy=Mock(return_value=True),
                               installed=Mock(return_value="v2.1.5"), wait_ready=Mock(), snapshot=Mock())
        mocks.start()
        self.addCleanup(mocks.stop)

    def deploy(self):
        return u.activate(self.new, self.root, "v2.1.5", "v2.1.6")

    def test_rollback(self):
        u.wait_ready.side_effect = [RuntimeError("unhealthy"), None]
        with self.assertRaisesRegex(RuntimeError, "unhealthy"):
            self.deploy()
        self.assertEqual(self.file.read_bytes(), b"old")
        self.assertEqual((self.root / "rejected").read_text(), "v2.1.6")
        self.assertEqual(self.commands[-2:], [("restart", u.UNITS[0]), ("start", u.TIMER)])
        u.wait_ready.assert_called_with("v2.1.5")

    def test_waits_while_the_process_is_starting(self):
        u.healthy.side_effect = [StopIteration, True, True]
        with patch.object(u.time, "sleep"):
            wait_ready("v2.1.6")
        self.assertEqual(u.healthy.call_count, 3)

    def test_success(self):
        self.assertTrue(self.deploy())
        self.assertEqual(self.file.read_bytes(), b"new")
        u.wait_ready.assert_called_once_with("v2.1.6")
        self.assertEqual(self.commands[-1], ("start", u.TIMER))

    def test_defer(self):
        self.units["gregal-rutines.service"] = "active"
        self.assertFalse(self.deploy())
        self.assertEqual(self.commands, [("stop", u.TIMER), ("start", u.TIMER)])

    def test_skip(self):
        import json
        (self.root / "rejected").write_text("v2.1.6")
        for tag, draft, pre in [("v2.1.4", False, False), ("v2.1.5", False, False),
                                ("v2.1.6", False, False), ("v2.1.7", True, False), ("v2.1.7", False, True)]:
            data = json.dumps(dict(tag_name=tag, draft=draft, prerelease=pre))
            with patch.object(u, "fetch", return_value=data), patch.object(u, "download") as download:
                u.update()
                download.assert_not_called()
        self.assertGreater(u.version("v2.1.10"), u.version("v2.1.9"))

    def test_corrupt_download(self):
        base = f"https://github.com/{u.REPO}/releases/download/v2.1.6/"
        assets = [dict(name=n, browser_download_url=base+n, state="uploaded", digest="sha256:bad")
                  for n in (u.ASSET, "SHA256SUMS.txt")]
        with patch.object(u, "fetch", return_value="bad  " + u.ASSET):
            with self.assertRaisesRegex(ValueError, "checksum"):
                u.download(dict(tag_name="v2.1.6", assets=assets), self.new)
        u.installed.assert_not_called()


if __name__ == "__main__":
    unittest.main()
