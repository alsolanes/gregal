---
name: gregal-mistral-nano
description: mistral nano|mistral-5-nano|nemochonk|model local|local model|compact|revisador|reviewer|harness
---
Mistral 5 Nano local (NemoChonk, 95B MoE amb 6,7B actius) s'executa amb Crucible darrere de `llama-swap` a `http://127.0.0.1:8087/v1`, amb l'id `mistral-5-nano-local`. Si el proveïdor `crucible` apunta a un altre port, comprova que `GET /health` i `GET /v1/models` responguin; `8087` aixeca el model quan cal.

Gregal reconeix aquest model i li aplica automàticament el **perfil compacte** (prompt curt i eines bàsiques: `read`, `write`, `edit`, `patch`, `bash`, `grep`, `glob`, `question`), perquè Nano és molt sensible al harness: poques eines i un prompt estable rendeixen millor. Al banc de 5 tasques, el perfil compacte va passar 5/5, va gastar un 73% menys de tokens de prompt i va ser molt més ràpid en la tasca web (34 s → 6 s). Si una feina necessita `screenshot`, `delegate`, navegador o documents, posa `prompt: full` al rol; el perfil compacte no les ofereix.

El perfil de mostreig local de Mistral Nano és el de Crucible: `temperature: 1`, `top_p: 1`, `min_p: 0.005` (no el 0,15 genèric de Mistral/Devstral). La temperatura explícita del rol mana. En aquest model, `reasoning_effort: low` no estalvia gairebé res davant del raonament per defecte; `think: "no"` o `enable_thinking: false` és el que salta el raonament. El rol `reviewer` del config continua portant `think: "low"`; per a JSON molt curt o revisions on la velocitat mana, `think: "no"` és més ràpid.

La variant `mistral-5-nano-local-prime` amplia els experts de raonament de 10 a 14 (171/200 contra 167/200 a l'avaluació de Crucible, diferència no significativa, una mica més lenta). És opcional: cal que el servidor l'anuncie o afegir-la a `llama-swap`.

Per aprofitar la caché de Crucible, mantén el prefix estable (system, eines i historial només amb afegits) i evita contexts molt llargs; la sessió reutilitza el prefix i el replay de respostes. Les proves de seguretat i permisos es mantenen igual.

Als Vents, quan el model actiu és Mistral Nano local, el harness compacte també s'activa: eines actives reduïdes (web, lectura, escriptura, bash, pregunta i `load_tool` per a la resta), descripcions d'eines escurçades, el bloc de documents omès fins que la conversa en parla, historial limitat a uns 16.000 caràcters recents i raonament desactivat (`think: no`) si el rol o el selector no en fixen cap; un nivell explícit a la interfície encara mana. La identitat, l'ofici, les targetes i les regles dels Vents es mantenen; els altres models no canvien.
