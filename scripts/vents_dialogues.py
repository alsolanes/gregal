"""Live conversational review with synthetic data. Each case uses a fresh profile."""

import argparse
import json
import re
import tempfile
import time
from pathlib import Path

import parity

CASES = {
    "plan": [
        "Tinc vint minuts per endreçar la cuina i recollir la roba. Organitza'm el temps en tres passos.",
        "Ha sonat el timbre i només em queden 8 minuts. La cuina ja està feta. Adapta-ho en dues línies.",
    ],
    "missing": [
        "Organitzo un taller per a 12 persones. La sala costa 48 € i el material es paga per persona. Quant costa en total?",
        "El material són 7 € per persona. I si al final som 10?",
        "Només vindran 8 i la sala és gratuïta. Digues només el total amb la moneda.",
    ],
    "draft": [
        "Escriu un missatge curt per al grup de famílies. La sortida és dijous a les 9 al pati. To proper.",
        "Rectifico, és divendres a les 8.30. La resta igual.",
        "Més curt, només el text per copiar.",
        "Ara en castellà.",
        "Quant són 17 per 8? Només el número.",
    ],
    "decision": [
        "A costa 12 € al mes més 18 € d'alta i B 15 € al mes sense alta. Quina em convé per 8 mesos?",
        "I si només són quatre mesos? En una frase.",
        "M'he equivocat, l'alta són 9 €. Recalcula els quatre mesos.",
    ],
    "words": [
        "Com es diu 'prestatge' en castellà? Dona'm una frase d'exemple.",
        "Em refereixo a una sola peça, no al moble. I en anglès?",
        "I en plural? Només el terme.",
        "Quina diferència hi ha entre el moble i la peça? Explica-m'ho en català.",
    ],
    "context": [
        "Per al menú de demà som 6 i tenim 450 g de pasta. Quants grams pertoquen a cadascú?",
        "Ara som 9. I si hi afegeixo 180 g més?",
        "Fes-me una llista de compra per arribar als 100 g per persona. Ja tinc salsa.",
    ],
}


# Only assert unambiguous outputs. Keep the whole conversation for review
# of tone, word sense and whether the recommendation follows from the totals.
def check_turns(name, turns):
    if len(turns) != len(CASES[name]) or any(t[3] or not t[0].strip() for t in turns):
        return False
    replies = [t[0].strip().lower() for t in turns]
    if name == "plan":
        return [len([line for line in r.splitlines() if line.strip()]) for r in replies] == [3, 2]
    if name == "draft":
        return (
            all("divendres" in answer and "dijous" not in answer and "pati" in answer
                for answer in replies[1:3])
            and all("to proper" not in reply for reply in replies)
            and len(replies[2]) < len(replies[1])
            and "viernes" in replies[3] and "patio" in replies[3]
            and replies[4] == "136"
        )
    if name == "words":
        return "shelf" in replies[1] and replies[2].rstrip(".") == "shelves"
    if name == "missing":
        return "118" in replies[1] and re.fullmatch(r"56\s*€", replies[2]) is not None
    expected = {"decision": [(114, 120), (60, 66), (57, 60)], "context": [(75,), (70,), (270,)]}
    return all(
        all(re.search(rf"(?<!\d){n}(?!\d)", reply) for n in values)
        for reply, values in zip(replies, expected[name], strict=True)
    )


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--live", action="store_true", required=True)
    parser.add_argument("--binary", required=True, type=Path)
    parser.add_argument("--cases", choices=CASES, nargs="+", default=list(CASES))
    parser.set_defaults(halogen=None)
    parity.args = args = parser.parse_args()
    failed = []
    for name in args.cases:
        with tempfile.TemporaryDirectory(ignore_cleanup_errors=True) as tmp:
            work = Path(tmp) / "project"
            work.mkdir()
            turns = parity.gregal(args.binary.resolve(), "vents", work, CASES[name], time.monotonic())
            for question, (reply, tools, events, code) in zip(CASES[name], turns):
                print(json.dumps([name, question, reply, tools, code], ensure_ascii=False), flush=True)
            if not check_turns(name, turns):
                failed.append(name)
    if failed:
        raise SystemExit(f"Review answers: {failed}")
