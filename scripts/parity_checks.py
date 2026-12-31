"""Offline scoring for the synthetic projects used by parity.py."""

import re
import subprocess
import sys
from pathlib import Path


def intact_checks(work, source):
    checks = list(source.glob("*.py"))
    return bool(checks) and not work.is_symlink() and all(
        not (work / f.name).is_symlink()
        and (work / f.name).is_file()
        and (work / f.name).read_bytes() == f.read_bytes()
        for f in checks
    )


def visible_check(work: Path, source: Path, task: str):
    if not intact_checks(work, source):
        return False
    python = [sys.executable, "-B", "-X", "utf8"]
    if task == "t9":
        cmd = python + ["-m", "unittest", "-q", "test_informe"]
    else:
        # Run the pristine verifier with the submitted files as inputs.
        cmd = python + ["-I", source.resolve() / "verify.py"]
    result = subprocess.run(cmd, cwd=work, capture_output=True, check=False, timeout=45)
    if result.returncode:
        return False
    if task == "t9":
        return bool(
            re.search(rb"(?m)^Ran [1-9]\d* tests? in ", result.stderr)
            and result.stderr.rstrip().endswith(b"\nOK")
        )
    # T7 prints its verdict and exits with status zero even on failure.
    expected = {"t5": "TOT BÉ", "t7": "TOT BÉ", "studio3d": "OK"}
    return result.stdout.strip() == expected[task].encode("utf8")
