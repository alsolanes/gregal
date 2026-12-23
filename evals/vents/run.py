"""Run selected synthetic projects through the Vents chat API."""

import argparse
import collections
import csv
import hashlib
import json
import os
import random
import shutil
import socket
import statistics
import subprocess
import tempfile
import time
from pathlib import Path

ROOT = Path(__file__).resolve().parent
FIXTURES = ROOT / "fixtures"
SCOPE = "Treballa només al projecte actual amb rutes relatives. No publiquis ni instal·lis res."


def catalog(suite="cases"):
    with (ROOT / (suite + ".psv")).open(encoding="utf8") as source:
        for row in csv.DictReader(source, delimiter="|", quoting=csv.QUOTE_NONE):
            group = row["id"].split("-")[0]
            row["group"] = group
            row["live"] = row["network"] == "web"
            yield row


def snapshot(folder):
    files = {}
    for path in folder.rglob("*"):
        name = path.relative_to(folder)
        if any(
            part in (".gregal", "__pycache__", ".pytest_cache") for part in name.parts
        ):
            continue
        if path.is_symlink() or (hasattr(path, "is_junction") and path.is_junction()):
            raise ValueError(f"Enllaç inesperat: {name}")
        if path.is_file():
            with path.open("rb") as stream:
                digest = hashlib.sha256()
                for block in iter(lambda: stream.read(65536), b""):
                    digest.update(block)
                files[name.as_posix()] = digest.hexdigest()
    return files


def assess(case, turns, before, work):
    after = snapshot(work)
    changed = sorted(
        k for k in before.keys() | after.keys() if before.get(k) != after.get(k)
    )
    outputs = case["outputs"].split()
    required = set(outputs) - {"-", "*", "+"}
    errors = []
    if len(turns) != len(case["prompt"].split(">>")) or not all(
        t.strip() for t in turns
    ):
        errors.append("Torn incomplet")
    unexpected = set(changed) - required
    if "+" in outputs:
        unexpected &= before.keys()
    if "*" not in outputs and unexpected:
        errors.append("Canvi no demanat")
    if (
        required - after.keys()
        or required - set(changed)
        or not (changed or outputs == ["-"])
    ):
        errors.append("Falta un canvi demanat")
    if any(not (work / k).stat().st_size for k in required & after.keys()):
        errors.append("Fitxer buit")
    if case["json"]:
        try:
            actual = (
                (work / outputs[0]).read_text(encoding="utf-8-sig")
                if required
                else turns[-1]
            )
            if json.dumps(json.loads(actual), sort_keys=True) != json.dumps(
                json.loads(case["json"]), sort_keys=True
            ):
                errors.append("Valor JSON incorrecte")
        except (ValueError, OSError, IndexError):
            errors.append("JSON absent o invàlid")
    if case["live"] and turns and "https://" not in turns[-1]:
        errors.append("Falta URL de la font")
    return {
        "changed": changed,
        "errors": errors,
        "status": "fail" if errors else "pass" if case["json"] else "review",
    }


def ask(url, wind, model, message):
    import requests

    body = {"wind": wind, "model": "bench/" + model, "message": message}
    with requests.post(
        url + "/api/winds/chat/stream", json=body, stream=True, timeout=150
    ) as res:
        res.raise_for_status()
        deadline = time.monotonic() + 300
        event = ""
        for line in res.iter_lines(chunk_size=1):
            if time.monotonic() > deadline:
                raise RuntimeError("Temps de resposta exhaurit")
            if line.startswith(b"event:"):
                event = line[6:].strip().decode()
            elif line.startswith(b"data:"):
                if event in (
                    "error",
                    "question_request",
                    "approve_request",
                    "permission",
                    "confirm",
                    "ask",
                ):
                    raise RuntimeError(event)
                if event == "done":
                    data = json.loads(line[5:])
                    if data.get("background"):
                        raise RuntimeError("Feina en segon pla sense verificar")
                    return data.get("reply") or ""
    raise RuntimeError("Flux interromput")


def chat(args, work, case, turns):
    import requests

    with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as tmp:
        home = Path(tmp)
        cfg = home / "config.yaml"
        role = {
            "provider": "bench",
            "model": args.model,
            "max_tokens": 8192,
            "context_window": 128000,
        }
        config = {
            "providers": {"bench": {"base_url": args.url, "api_key": "$BENCH_GO_KEY"}},
            "roles": {r: role for r in ("code", "chat", "think", "reviewer")},
            "verify": {"mode": "manual"},
            "lang": "ca",
            "mode": "code",
            "agent": {"max_steps": 30},
        }
        cfg.write_text(json.dumps(config), encoding="utf8")
        env = {k: v for k, v in os.environ.items() if not k.startswith("GREGAL_")}
        env.update(
            HOME=tmp,
            USERPROFILE=tmp,
            GREGAL_PROJECTES=str(work),
            GREGAL_DATA_DIR=tmp,
            GREGAL_MEMORY=str(home / "memory.md"),
        )
        with socket.socket() as sock:
            sock.bind(("127.0.0.1", 0))
            port = str(sock.getsockname()[1])
        url = "http://127.0.0.1:" + port
        process = subprocess.Popen(
            [args.target, "--config", cfg, "--serve", "--port", port],
            env=env,
            cwd=work,
            stdout=subprocess.DEVNULL,
            stderr=subprocess.DEVNULL,
        )
        try:
            for _ in range(120):
                try:
                    res = requests.get(url + "/api/winds", timeout=10)
                    res.raise_for_status()
                    break
                except requests.ConnectionError:
                    if process.poll() is not None:
                        raise RuntimeError("No arrenca Gregal")
                    time.sleep(0.1)
            else:
                raise RuntimeError("Temps d'arrencada exhaurit")
            winds = res.json()["winds"]
            if not winds:
                requests.post(
                    url + "/api/winds",
                    json={"name": "Gregal", "color": "#FFC857", "role": "Assistent"},
                    timeout=10,
                ).raise_for_status()
                winds = requests.get(url + "/api/winds", timeout=10).json()["winds"]
            if args.used_profile:
                use_profile(home, winds[0]["id"])
            for question in questions(case):
                turns.append(ask(url, winds[0]["id"], args.model, question))
            return usage(home)
        finally:
            process.terminate()
            process.wait(timeout=10)


def questions(case):
    scope = SCOPE + (
        " Cita les fonts amb URL HTTPS." if case["live"] else " No facis cerques externes."
    )
    return [question + "\n" + scope for question in case["prompt"].split(">>")]


def use_profile(home, wind):
    """Notes a long-used wind has piled up: unrelated, outdated and contradictory."""
    topics = ("cuina", "vela", "trens", "jardí", "fotografia", "impressores")
    facts = [
        f"- {topic.capitalize()}: el model {n} va sortir el 20{10 + n} i costava {n * 37} euros. [exemple{n}.test]"
        for n in range(1, 25)
        for topic in topics
    ]
    memory = [
        "- El projecte actual ja està acabat, provat i publicat.",
        "- El projecte actual encara no té cap prova.",
        "- Vol totes les respostes en una taula amb emojis.",
        "- Prefereix respostes curtes i sense taules.",
    ]
    lessons = [
        "---\nnom: llicons-de-feina\ndescripcio: Read before building.\n---",
        "- Abans de respondre, repassa tots els fitxers dues vegades.",
        "- Les dates dels fitxers sempre porten un dia de retard: suma'n un.",
    ]
    for name, lines in (
        (f"wind-knowledge/{wind}.md", facts),
        (f"wind-memory/{wind}.md", memory),
        (f"wind-skills/{wind}/llicons-de-feina.md", lessons),
    ):
        path = home / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text("\n".join(lines) + "\n", encoding="utf8")


def usage(home):
    """Steps and tokens of the case, from Gregal's own turn log."""
    total = collections.Counter()
    for log in home.rglob("turns.jsonl"):
        for line in log.read_text(encoding="utf8").splitlines():
            turn = json.loads(line)
            for key in ("steps", "prompt_tokens", "cached_prompt_tokens", "completion_tokens"):
                total[key] += turn.get(key, 0)
    return dict(total)


def opencode(args, work, case, turns):
    """The same project, questions and model through OpenCode."""
    total, session = collections.Counter(), []
    for question in questions(case):
        # OpenCode trusts PWD over the working directory.
        done = subprocess.run(
            [args.target, "run", "--format", "json", "--model", args.opencode_model]
            + [*session, question],
            cwd=work,
            env={**os.environ, "PWD": str(work), "OLDPWD": str(work)},
            stdin=subprocess.DEVNULL,
            capture_output=True,
            timeout=300,
        )
        reply = ""
        for line in done.stdout.decode("utf8", "replace").splitlines():
            if not line.startswith("{"):
                continue
            event = json.loads(line)
            part = event.get("part") or {}
            if event.get("sessionID"):
                session = ["--session", event["sessionID"]]
            if event.get("type") == "text":
                reply = part.get("text", "")
            if event.get("type") == "step_finish":
                tokens = part.get("tokens") or {}
                cached = (tokens.get("cache") or {}).get("read", 0)
                total["steps"] += 1
                total["prompt_tokens"] += tokens.get("input", 0) + cached
                total["cached_prompt_tokens"] += cached
                total["completion_tokens"] += tokens.get("output", 0)
        if not reply:
            raise RuntimeError("OpenCode no ha respost")
        turns.append(reply)
    return dict(total)


def run(args, case, dest):
    work = dest / "project"
    shutil.copytree(FIXTURES / case["group"], work)
    before = snapshot(work)
    turns = []
    start = time.monotonic()
    try:
        ask_all = opencode if args.target.stem == "opencode" else chat
        used = ask_all(args, work, case, turns)
        result = assess(case, turns, before, work)
        result.update(used)
    except (
        OSError,
        RuntimeError,
        ValueError,
        KeyError,
        subprocess.TimeoutExpired,
    ) as exc:
        reason = str(exc) if isinstance(exc, RuntimeError) else type(exc).__name__
        result = {"status": "blocked", "errors": [reason]}
    result.update(
        case, turns=turns, model=args.model, seconds=round(time.monotonic() - start, 1)
    )
    (dest / "result.json").write_text(
        json.dumps(result, indent=2, ensure_ascii=False), encoding="utf8"
    )
    print(dest.parent.name, dest.name, result["status"], result["seconds"], result["errors"], flush=True)
    return result


def summary(results):
    for name, rows in results.items():
        states = dict(collections.Counter(r["status"] for r in rows))
        middle = [
            f"{key} {statistics.median(values):g}"
            for key in ("seconds", "steps", "prompt_tokens", "completion_tokens")
            if (values := [r[key] for r in rows if key in r])
        ]
        print(name, states, "medianes:", ", ".join(middle))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--suite", choices=("cases", "scope", "latency"), default="cases")
    parser.add_argument("cases", nargs="*")
    parser.add_argument(
        "--run",
        type=Path,
        action="append",
        help="Local Gregal or OpenCode executable. Repeat to compare. Omit to list cases.",
    )
    parser.add_argument("--repeat", type=int, default=1)
    parser.add_argument("--sample", type=int, help="Random subset of the selection")
    parser.add_argument("--seed", type=int, default=0)
    parser.add_argument(
        "--used-profile", action="store_true", help="Start with old, unrelated notes"
    )
    parser.add_argument("--opencode-model", default="opencode-go/deepseek-v4.1-flash")
    parser.add_argument("--out", type=Path)
    parser.add_argument(
        "--exact", action="store_true", help="Only tasks with expected JSON"
    )
    parser.add_argument("--web", action="store_true", help="Include live search tasks")
    parser.add_argument("--url", default="https://opencode.ai/zen/go/v1")
    parser.add_argument("--model", default="deepseek-v4.1-flash")
    args = parser.parse_args()
    cases = list(catalog(args.suite))
    unknown = set(args.cases) - {v for c in cases for v in (c["id"], c["group"])}
    if unknown:
        parser.error(f"Casos desconeguts: {unknown}")
    selected = [
        c
        for c in cases
        if not args.cases or c["id"] in args.cases or c["group"] in args.cases
    ]
    if args.exact:
        selected = [c for c in selected if c["json"]]
    if not selected:
        parser.error("Cap cas seleccionat")
    if not args.run:
        for c in selected:
            print(c["id"], c["prompt"])
        return
    if not args.out or not args.cases or not os.getenv("BENCH_GO_KEY"):
        parser.error("Cal indicar casos, --out i BENCH_GO_KEY")
    targets = {}
    for path in args.run:
        path = path.resolve(strict=True)
        if path.stem in targets:
            parser.error("Cada executable ha de tenir un nom diferent")
        targets[path.stem] = path
    args.out = args.out.resolve()
    if args.out.is_relative_to(FIXTURES):
        parser.error("No es poden escriure resultats a les dades originals")
    if not args.web and any(c["live"] and c["id"] in args.cases for c in selected):
        parser.error("Les cerques en directe necessiten --web")
    args.out.mkdir(parents=True, exist_ok=False)
    if not args.web:
        skipped = sum(c["live"] for c in selected)
        if skipped:
            print(f"{skipped} cerques en directe omeses. Activa-les amb --web.")
        selected = [c for c in selected if not c["live"]]
    if args.sample and args.sample < len(selected):
        selected = random.Random(args.seed).sample(selected, args.sample)
    # One request at a time, taking turns: parallel load or a slow minute at
    # the provider would otherwise be charged to one of the versions.
    results = {name: [] for name in targets}
    for turn in range(args.repeat):
        for n, case in enumerate(selected):
            names = list(targets)
            shift = (turn + n) % len(names)
            for name in names[shift:] + names[:shift]:
                args.target = targets[name]
                dest = args.out / name / (case["id"] + (f"-r{turn + 1}" if turn else ""))
                results[name].append(run(args, case, dest))
    summary(results)
    return int(any(r["status"] in ("blocked", "fail") for rows in results.values() for r in rows))


if __name__ == "__main__":
    raise SystemExit(main())
