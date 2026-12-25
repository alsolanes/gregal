#!/usr/bin/env python3
"""Update the Linux amd64 user services from the latest public Gregal release."""
import fcntl
import hashlib
import http.client
import json
import os
from pathlib import Path
import re
import shutil
import signal
import subprocess
import tempfile
import time

HOME = Path.home()
BIN = HOME / ".local/bin/gregal"
WORK = HOME / "gregal-live"
STATE = HOME / ".local/state/gregal-backend-update"
UNITS = ("gregal-web.service", "gregal-telegram.service")
TIMER = "gregal-rutines.timer"
REPO = "alsolanes/gregal"
ASSET = "gregal-linux-amd64"


def run(*args, timeout=60):
    return subprocess.check_output(args, text=True, timeout=timeout).strip()


def ctl(*args):
    return run("systemctl", "--user", *args, timeout=150)


def version(tag):
    if not re.fullmatch(r"v[0-9]+\.[0-9]+\.[0-9]+", tag):
        raise ValueError("Unexpected release version")
    return tuple(map(int, tag[1:].split(".")))


def installed(path):
    name, tag = run(path, "--version").split()
    if name != "gregal":
        raise ValueError("Unexpected executable")
    version(tag)
    return tag


def fetch(url, *args):
    return run("curl", "-q", "--proto", "=https", "-fsSL", "--retry", "2",
               "--max-time", "120", "--connect-timeout", "10", *args, url, timeout=390)


def download(release, path):
    tag = release["tag_name"]
    version(tag)
    assets = {a["name"]: a for a in release["assets"] if a["state"] == "uploaded"}
    base = f"https://github.com/{REPO}/releases/download/{tag}/"
    for name in (ASSET, "SHA256SUMS.txt"):
        if assets[name]["browser_download_url"] != base + name:
            raise ValueError("Unexpected download URL")
    sums = fetch(base + "SHA256SUMS.txt").splitlines()
    fetch(base + ASSET, "--output", path)
    digest = hashlib.sha256(path.read_bytes()).hexdigest()
    if (assets[ASSET]["digest"] != "sha256:" + digest or
            not any(line.split() == [digest, ASSET] for line in sums)):
        raise ValueError("Release checksum mismatch")
    path.chmod(0o755)
    if installed(path) != tag:
        raise ValueError("Binary version mismatch")
    subprocess.run([path, "--check-config"], check=True, cwd=WORK, timeout=60,
                   stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)


def healthy(tag):
    pids = [int(ctl("show", unit, "-p", "MainPID", "--value")) for unit in UNITS]
    if not all(Path(f"/proc/{pid}/exe").samefile(BIN) for pid in pids):
        return False
    env = Path(f"/proc/{pids[0]}/environ").read_bytes().split(b"\0")
    token = next(x.split(b"=", 1)[1] for x in env if x.startswith(b"GREGAL_API_TOKEN="))
    conn = http.client.HTTPConnection("127.0.0.1", 8097, timeout=3)
    try:
        conn.request("GET", "/api/health", headers={"Authorization": b"Bearer " + token})
        response = conn.getresponse()
        if response.status != 200:
            return False
        data = json.load(response)
        return data.get("status") == "ok" and data.get("version") == tag
    finally:
        conn.close()


def wait_ready(tag):
    deadline = time.monotonic() + 45
    while time.monotonic() < deadline:
        try:
            if healthy(tag):
                time.sleep(3)
                if healthy(tag):
                    return
        # StopIteration: a process that is just starting has an empty environ.
        except (OSError, http.client.HTTPException, ValueError, StopIteration):
            pass
        time.sleep(1)
    raise RuntimeError(f"Health check failed for {tag}")


def snapshot(dest):
    subprocess.run(["rsync", "-aR", "--delete", ".config/gregal/", ".local/share/gregal/",
                    "gregal-live/.gregal/", str(dest) + "/"], cwd=HOME, check=True, timeout=600)


def activate(candidate, backup, current, tag):
    timer = ctl("show", TIMER, "-p", "ActiveState", "--value") == "active"
    if timer:
        ctl("stop", TIMER)
    try:
        if ctl("show", "gregal-rutines.service", "-p", "ActiveState", "--value") not in ("inactive", "failed"):
            print("Routine running, deferring update")
            return False
        if installed(BIN) != current or not healthy(current):
            raise RuntimeError("Running services changed during staging")
        previous = candidate.with_name("previous")
        os.link(BIN, previous)
        try:
            ctl("stop", *UNITS)
            snapshot(backup / "data")
            candidate.replace(BIN)
            ctl("start", *UNITS)
            wait_ready(tag)
        except BaseException:
            if not candidate.exists():
                print(f"Rolling back {tag} to {current}")
                previous.replace(BIN)
            ctl("restart", *UNITS)
            wait_ready(current)
            if not candidate.exists():
                (STATE / "rejected").write_text(tag)
            raise
        return True
    finally:
        if timer:
            ctl("start", TIMER)


def update():
    current = installed(BIN)
    release = json.loads(fetch(f"https://api.github.com/repos/{REPO}/releases/latest"))
    tag = release["tag_name"]
    if release["draft"] or release["prerelease"] or version(tag) <= version(current):
        print(f"Keeping {current}")
        return
    rejected = STATE / "rejected"
    if rejected.exists() and rejected.read_text() == tag:
        print(f"Skipping rejected release {tag}")
        return
    print(f"Staging {current} -> {tag}")
    with tempfile.TemporaryDirectory(dir=BIN.parent, prefix=".gregal-update-") as tmp:
        candidate = Path(tmp) / "gregal"
        download(release, candidate)
        if not healthy(current):
            raise RuntimeError("Current services not healthy")
        pending = STATE / "pending"
        pending.mkdir(exist_ok=True)
        shutil.copy2(BIN, pending / "gregal")
        snapshot(pending / "data")
        if not activate(candidate, pending, current, tag):
            return
        pending.rename(STATE / f"backup-{time.time_ns()}-{current}")
        print(f"Deployed {tag}")
        backups = sorted(p for p in STATE.iterdir() if re.fullmatch(
            r"backup-[0-9]+-v[0-9]+\.[0-9]+\.[0-9]+", p.name))
        for old in backups[:-3]:
            shutil.rmtree(old)


if __name__ == "__main__":
    os.umask(0o077)
    STATE.mkdir(parents=True, exist_ok=True)
    with (STATE / "lock").open("a") as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        signal.signal(signal.SIGTERM, signal.default_int_handler)
        update()
