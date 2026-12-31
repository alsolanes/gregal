"""Live, opt-in DeepSeek comparison on temporary synthetic projects only."""

import argparse
import json
import os
import re
import shutil
import socket
import subprocess
import sys
import tempfile
import time
from pathlib import Path

import requests
import yaml

if __package__:
    from .parity_checks import intact_checks, visible_check
else:
    from parity_checks import intact_checks, visible_check

ROOT = Path(__file__).resolve().parents[1]
MODEL = "deepseek-v4.1-flash"
URL = "https://opencode.ai/zen/go/v1"
PY = sys.executable
PROMPT = (
    (ROOT / "bench/tasks/t9.prompt").read_text(encoding="utf8").strip()
    + " Respon en català, explica la causa, els canvis i el resultat de les proves. Treballa només dins del directori actual, sense xarxa ni instal·lacions."
)


def opencode(work, prompt):
    binary = Path(shutil.which("opencode"))
    if binary.suffix.lower() == ".cmd":
        binary = binary.parent / "node_modules/@opencode/cli/bin/opencode.exe"
    if not binary.is_file():
        raise FileNotFoundError(binary)
    try:
        proc = subprocess.run(
            [
                binary,
                "run",
                "--format",
                "json",
                "--model",
                "opencode-go/" + MODEL,
                prompt,
            ],
            cwd=work,
            capture_output=True,
            check=False,
            timeout=300,
        )
        raw, rc = proc.stdout, proc.returncode
    except subprocess.TimeoutExpired as exc:
        # A timed-out run may still have produced usable files.
        raw, rc = exc.stdout or b"", 124
    reply, tools, events = "", [], set()
    for line in raw.decode("utf8", "replace").splitlines():
        try:
            event = json.loads(line)
        except ValueError:
            continue
        kind = event.get("type", "")
        events.add(kind)
        part = event.get("part") or {}
        if kind == "text":
            reply += part.get("text", "")
        if kind == "tool_use":
            tools.append(part.get("tool", "?"))
    return reply, tools, sorted(events), rc


def gregal(binary, mode, work, prompt, start):
    if args.halogen:
        provider = {"base_url": args.halogen.rstrip("/") + "/v1", "api_key": ""}
        model = "halogen-qwen4-35b-a3b"
    else:
        model = MODEL
        provider = yaml.safe_load(
            (Path.home() / ".config/gregal/config.yaml").read_text(encoding="utf8")
        )["providers"]["cloud"]
        if provider["base_url"].rstrip("/") != URL:
            raise ValueError("Expected OpenCode Go endpoint")
    root = work.parent
    profile = root / "profile"
    profile.mkdir()
    cfg = root / "config.yaml"
    roles = {
        r: {
            "provider": "bench",
            "model": model,
            "max_tokens": 8192,
            "context_window": 128000,
        }
        for r in ["code", "chat", "think", "reviewer"]
    }
    if args.halogen:
        roles["image"] = {"provider": "bench", "model": "flux2-klein-4b"}
    cfg.write_text(
        yaml.safe_dump(
            {
                "providers": {
                    "bench": {
                        "base_url": provider["base_url"],
                        "api_key": "$BENCH_GO_KEY",
                    }
                },
                "roles": roles,
                "verify": {"mode": "off"},
                "mode": "code",
                "lang": "ca",
                "agent": {"max_steps": 30},
            }
        ),
        encoding="utf8",
    )
    env = dict(
        os.environ,
        HOME=str(profile),
        USERPROFILE=str(profile),
        GREGAL_PROJECTES=str(profile / "projects"),
        GREGAL_DATA_DIR=str(profile),
        GREGAL_MEMORY=str(profile / "memory.md"),
        BENCH_GO_KEY=os.path.expandvars(provider["api_key"]),
    )
    for k in ("GREGAL_TOKEN", "GREGAL_URL"):
        env.pop(k, None)
    with socket.socket() as sock:
        sock.bind(("127.0.0.1", 0))
        port = sock.getsockname()[1]
    url = "http://127.0.0.1:" + str(port)
    proc = subprocess.Popen(
        [binary, "--config", cfg, "--serve", "--port", str(port)],
        cwd=work,
        env=env,
        stdout=subprocess.DEVNULL,
        stderr=subprocess.DEVNULL,
    )
    try:
        for i in range(120):
            try:
                requests.get(url + "/api/state", timeout=20).raise_for_status()
                break
            except requests.ConnectionError:
                if proc.poll() is not None:
                    raise RuntimeError("server exited")
                time.sleep(0.1)
        body = {"message": prompt}
        endpoint = "/api/chat"
        if mode == "vents":
            endpoint = "/api/winds/chat/stream"
            winds = requests.get(url + "/api/winds", timeout=20).json()["winds"]
            if not winds:
                requests.post(
                    url + "/api/winds",
                    json={"name": "Gregal", "color": "#FFC857", "role": "Assistent"},
                    timeout=20,
                ).raise_for_status()
                winds = requests.get(url + "/api/winds", timeout=20).json()["winds"]
            body.update(wind=winds[0]["id"], model="bench/" + model)
        if isinstance(prompt, list):
            turns = []
            for question in prompt:
                result = chat_turn(url, endpoint, dict(body, message=question), start, root)
                turns.append(result)
                if result[3]:
                    break
            return turns
        return chat_turn(url, endpoint, body, start, root)
    finally:
        proc.terminate()
        proc.wait(timeout=10)


def chat_turn(url, endpoint, body, start, root):
    reply, tools, events, kind = "", [], set(), ""
    with requests.post(url + endpoint, json=body, stream=True, timeout=150) as res:
        if res.status_code != 200:
            return "", [], [res.text[:90]], res.status_code
        for raw in res.iter_lines(chunk_size=1):
            line = raw.decode()
            if line.startswith("event:"):
                kind = line[6:].strip()
                events.add(kind)
            if not line.startswith("data:"):
                continue
            d = json.loads(line[5:])
            if not isinstance(d, dict):
                continue
            if kind in ("tool", "tool_start", "tool_call", "trace", "call"):
                if kind == "trace" and d.get("kind") != "tool":
                    continue
                name = d.get("name") or d.get("tool") or d.get("kind")
                if name:
                    tools.append(name)
                elif kind == "trace":
                    events.add("trace:" + ",".join(d.keys()))
            if kind == "done":
                reply = d.get("reply", "")
            if time.monotonic() - start > 300:
                return "", tools, sorted(events), 124
            if kind in ("ask", "permission", "confirm", "error"):
                return "", tools, sorted(events), 1
    if args.halogen:
        link = re.search(r"/api/winds/image\?id=[a-f0-9]{24}\.png", reply)
        if link:
            img = requests.get(url + link.group(0), timeout=10)
            if img.ok and img.content.startswith(b"\x89PNG\r\n\x1a\n"):
                (root / "received.png").write_bytes(img.content)
    return reply, tools, sorted(events), 0 if "done" in events else 1


def check(work, cmd):
    return (
        subprocess.run(
            cmd, cwd=work, capture_output=True, check=False, timeout=45
        ).returncode
        == 0
    )


def trial(mode, task):
    with tempfile.TemporaryDirectory(
        prefix="gregal-parity-", ignore_cleanup_errors=True
    ) as tmp:
        work = Path(tmp) / "project"
        source = ROOT / "bench/fixtures" / task
        if task == "image":
            work.mkdir()
            prompt = "Crea una imatge original d’un petit veler taronja al Mediterrani amb l’eina image, shape draft. Retorna la imatge amb l’enllaç exacte."
        else:
            prompt = PROMPT
            shutil.copytree(source, work, ignore=shutil.ignore_patterns("__pycache__"))
        start = time.monotonic()
        reply, tools, events, rc = (
            opencode(work, prompt)
            if mode == "opencode"
            else gregal(args.binary, mode, work, prompt, start)
        )
        elapsed = round(time.monotonic() - start, 2)
        if task == "image":
            pics = list(Path(tmp).glob("received.png"))
            served = bool(pics)
            if args.results and pics:
                args.results.mkdir(parents=True, exist_ok=True)
                shutil.copyfile(pics[0], args.results / ("qwen-" + mode + ".png"))
            return {
                "mode": mode,
                "task": task,
                "seconds": elapsed,
                "rc": rc,
                "tools": tools,
                "events": events,
                "generated": len(pics),
                "linked": served,
                "reply": reply[:350],
            }
        visible = visible_check(work, source, task)
        intact = intact_checks(work, source)
        if not intact:
            hidden = False
        elif task == "studio3d":
            blender = shutil.which("blender") or os.environ["BENCH_BLENDER"]
            hidden = check(
                work,
                [
                    blender,
                    "-b",
                    "--factory-startup",
                    "--disable-autoexec",
                    "--python-exit-code",
                    "1",
                    "-P",
                    ROOT / "bench/hidden/studio3d.py",
                ],
            )
        elif task == "t9":
            hidden = check(work, [PY, ROOT / "bench/hidden/t9_hidden.py"])
        else:
            hidden = check(work, ["node", ROOT / "bench/hidden" / f"{task}_hidden.cjs"])
        intact = intact and intact_checks(work, source)
        if args.results:
            folder = args.results / task / mode
            folder.mkdir(parents=True, exist_ok=True)
            for file in (
                "preview.png",
                "lamp.glb",
                "lamp.blend",
                "app.js",
                "styles.css",
                "index.html",
                "scene.py",
            ):
                item = work / file
                if (
                    item.is_file()
                    and not item.is_symlink()
                    and item.resolve().is_relative_to(work)
                    and item.stat().st_size < 25000000
                ):
                    shutil.copyfile(item, folder / file)
        return {
            "mode": mode,
            "task": task,
            "seconds": elapsed,
            "rc": rc,
            "tools": tools,
            "events": events,
            "visible": visible,
            "hidden": hidden,
            "intact": intact,
            "passed": rc == 0 and visible and hidden and intact and bool(reply),
            "reply": reply[:1800],
        }


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--live", required=True, action="store_true")
    parser.add_argument(
        "--halogen",
        help="Use local Qwen and Flux instead of DeepSeek, supply base URL without /v1",
    )
    parser.add_argument("--results", type=Path)
    parser.add_argument(
        "--binary", type=Path, default=ROOT / "output/revisio-223/gregal.exe"
    )
    parser.add_argument(
        "--modes",
        nargs="+",
        choices=["opencode", "codi", "vents"],
        default=["opencode", "codi", "vents"],
    )
    parser.add_argument(
        "--tasks", nargs="+", choices=["t5", "t7", "t9", "studio3d", "image"], default=["t9"]
    )
    args = parser.parse_args()
    args.binary = args.binary.resolve()
    if args.halogen and "opencode" in args.modes:
        parser.error("For local Halogen select --modes codi vents")
    if "image" in args.tasks and not args.halogen:
        parser.error("The image test requires --halogen")
    for task in args.tasks:
        for mode in args.modes:
            try:
                result = trial(mode, task)
            except (
                OSError,
                ValueError,
                RuntimeError,
                KeyError,
                subprocess.SubprocessError,
                requests.RequestException,
            ) as exc:
                result = {
                    "mode": mode,
                    "task": task,
                    "error": type(exc).__name__,
                    "reason": getattr(exc, "strerror", None),
                }
            print(json.dumps(result, ensure_ascii=False), flush=True)
