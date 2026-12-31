"""Replay a trusted, isolated Go submission against pristine parity fixtures.

This invokes Go and runs the submitted code. It does not sandbox a project.
Use an offline test machine with a local Go toolchain and a disposable cache.
No model, browser, real repository or account is required.
"""

import argparse
import json
import os
import re
import subprocess
import tempfile
from pathlib import Path


BENCH = Path(__file__).resolve().parents[1] / "bench"
TASKS = ("t4", "t6", "t8")
TEST = re.compile(rb"(?m)^func (Test\w+)\(")


def read_regular(path):
    if path.is_symlink() or not path.is_file() or path.stat().st_size > 200_000:
        raise ValueError(f"Missing, linked or oversized file {path.name}")
    return path.read_bytes()


def checked_source(task, project):
    if task not in TASKS or project.is_symlink() or not project.is_dir():
        raise ValueError("Invalid fixture or project directory")
    original = BENCH / "fixtures" / task
    checks = {f.name for f in original.glob("*_test.go")}
    if not checks or checks != {f.name for f in project.glob("*_test.go")}:
        raise ValueError("Unexpected test file set")
    files = {f.name: read_regular(f) for f in project.glob("*.go")}
    for name in sorted(checks | {"go.mod", "TASK.md"}):
        data = read_regular(original / name)
        if read_regular(project / name) != data:
            raise ValueError(f"Verification input changed: {name}")
        files[name] = data
    return files


def inspect_report(data, names, code):
    """Require one terminal verdict per expected case and a green package."""
    seen, packages, incomplete = {}, [], []
    for line in data.splitlines():
        event = json.loads(line)
        if event.get("Action") not in {"pass", "fail", "skip"}:
            continue
        name = event.get("Test")
        if not name:
            packages.append(event["Action"])
        elif "/" in name:
            if event["Action"] != "pass":
                incomplete.append(name)
        else:
            if name in seen:
                raise ValueError("Duplicate case")
            seen[name] = event["Action"]
    passed = {name for name, result in seen.items() if result == "pass"}
    return {
        "ok": (
            code == 0
            and bool(names)
            and not incomplete
            and packages == ["pass"]
            and passed == names == set(seen)
        ),
        "code": code,
        "cases": seen,
        "incomplete": incomplete,
        "missing": sorted(names - set(seen)),
    }


def run_suite(directory, files, pattern=""):
    match = re.compile(pattern)
    names = {
        name.decode("ascii")
        for path, data in files.items()
        if path.endswith("_test.go")
        for name in TEST.findall(data)
        if match.match(name.decode("ascii"))
    }
    env = dict(
        os.environ, GOENV="off", GOWORK="off", GOFLAGS="", GOPROXY="off",
        GOTOOLCHAIN="local", GOSUMDB="off", CGO_ENABLED="0",
    )
    command = ["go", "test", "-count=1", "-json"]
    if pattern:
        command.extend(["-run", pattern])
    result = subprocess.run(
        [*command, "./..."], cwd=directory, env=env, capture_output=True,
        check=False, timeout=160,
    )
    if any(read_regular(directory / key) != data for key, data in files.items()):
        raise ValueError("Test execution changed a submitted file")
    return inspect_report(result.stdout, names, result.returncode)


def replay(task, project):
    files = checked_source(task, project)
    reports = {}
    suites = {"full": ""}
    if task == "t8":
        suites["inventory"] = "^Test(Retira|Afegeix)$"
    suites["extra"] = "^TestExtra"
    with tempfile.TemporaryDirectory() as tmp:
        for label, pattern in suites.items():
            copy = Path(tmp) / label
            copy.mkdir()
            staged = dict(files)
            if label == "extra":
                staged["extra_local_test.go"] = read_regular(
                    BENCH / "hidden" / f"{task}_extra_test.go.txt"
                )
            for name, data in staged.items():
                with (copy / name).open("xb") as f:
                    f.write(data)
            reports[label] = run_suite(copy, staged, pattern)
    if files != checked_source(task, project):
        raise ValueError("Submission changed during evaluation")
    return reports


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("task", choices=TASKS)
    parser.add_argument("project", type=Path)
    args = parser.parse_args()
    reports = replay(args.task, args.project)
    print(json.dumps(reports, indent=2))
    # A passing inventory subset cannot make a broken full suite green.
    return 0 if all(report["ok"] for report in reports.values()) else 1


if __name__ == "__main__":
    raise SystemExit(main())
