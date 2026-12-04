# Pla: equip, automanteniment i ownership

Estat: esborrany del 4 de desembre de 2026. Res d'aquest pla està construït, tret dels arreglaments del punt «Fet».

Tres funcions que es construeixen com una sola cosa:

1. **L'equip**: diversos agents amb rol propi (estètica, arquitectura, seguretat…) treballant pel mateix objectiu, cadascun en la seva zona i amb el seu propi equip de subagents.
2. **L'automanteniment**: Gregal gestiona issues i PR del seu repositori, decideix què arreglar, s'ho revisa i ens crida quan cal una decisió.
3. **L'ownership**: la persona continua sent la desenvolupadora principal del projecte i pot defensar-ne cada part.

L'equip és el motor. L'automanteniment és un objectiu permanent que se li dona a l'equip. L'ownership és la manera com l'equip demana decisions a la persona.

## Què hi ha i què falta

| Peça | Estat |
|---|---|
| Equip amb rols | Existeix: la colla (`internal/web/winds_crew*.go`) i `internal/team`. Màxim 4 membres, rols fixos, sense git. |
| Subagents | Existeix (`delegate`), sense niuament. |
| Treballar fins que estigui bé | Existeix: `RunGoalLoop` (`internal/agent/goalloop.go`) i `AutonomousReview`. |
| Executar sense humà | Existeix: `internal/jobs`, la cua de torns, les responsabilitats dels vents. |
| Worktrees | Existeix (`internal/tools/worktree.go`), però la colla no els fa servir. |
| GitHub | Parcial: llegeix issues i PR, fa commit i `gh pr create`. No crea ni comenta issues, no fa review. |
| Avisar la persona | Parcial: cada client converteix `approve_request` en notificació. El servidor només envia push per a les novetats. |
| `@` a persones | Absent. |
| Pressupost que bloqueja | Parcial: topalls per torn; `Budget.SessionUSD` només avisa. |

## Per què la colla i les rotllanes anaven malament

| Símptoma | Causa |
|---|---|
| Sempre s'aturava a esperar | Qualsevol suposició es convertia en pregunta abans de la primera volta. **Arreglat.** |
| Poques voltes | Un JSON mal format després de la volta 1 vol dir «acaba»; una ruta mal escrita tombava la feina (**arreglat**). |
| Repetitiu | Cada constructor comença de zero a cada volta, sense registre del que ja està fet. A les rotllanes, les veus responen en paral·lel sense llegir-se. |
| Tots parlen | Un membre cridat no podia passar. **Arreglat** per a qui no porta el fil. |
| No se sap qui fa què | Una línia de pla per volta i un sol estat per a tota la colla. **Arreglat** al flux (estat per membre). |
| Qualitat | El revisor no veu el diff ni pot executar proves; no rebia l'esquema del veredicte (**arreglat**); «rejected» en qualsevol frase comptava com a rebuig (**arreglat**); el coordinador corre amb el model petit. |
| No decideix seguir | «Acabat» és l'opinió del coordinador, no una comprovació contra criteris. |

Prova en viu del 4 de desembre amb la colla arreglada: tres voltes seguides sense preguntar i resultat amb «Hem suposat». El coordinador va repartir la primera volta sense assignar el full d'estils a ningú i això va costar una volta: és el que l'acord previ ha d'evitar.

### Fet

- Les suposicions es guarden i surten al resultat; ja no forcen una pregunta.
- El revisor rep l'esquema `{"approved", "feedback"}`.
- El rebuig es llegeix del veredicte, no de paraules soltes.
- Les rutes del coordinador es normalitzen i els solapaments es resolen.
- A les rotllanes, qui no porta el fil pot respondre «-».
- La colla emet l'estat de cada membre (event `tempesta`).

### Fet després

- El revisor veu què havia de fer cada part i com era abans, i una comprovació real (enllaços locals i JSON).
- Una carpeta assignada com a fitxer ja no tomba la volta (`crewPrepareRound`).
- Les rotllanes etiqueten qui parla també al camí de reserva.
- L'estat per membre continua només en memòria: l'equip nou (`internal/equip`) sí que el desa.

## Estat de la implementació

- **Fonaments**: crides i mencions `@persona` (`internal/crida`, `/api/v2/calls*`), pressupost que atura i interruptor (`internal/despesa`, `/api/v2/team/stop`), secció `team:` del config.
- **Equip** (`internal/equip`): contracte amb criteris, comprovacions i un lot per rol amb zona; cada cap de rol llegeix el contracte i pot objectar un cop. Una branca `gregal/eq-<id>-<rol>` i un worktree per lot; capes de dependències en paral·lel; el que s'edita fora de zona es desfà; `REQUEST <rol>:` porta peticions a un altre lot; `ASK:` obre una crida i només aquell lot s'espera. L'integrador fusiona a `gregal/eq-<id>` i passa les comprovacions; un altre rol revisa cada diff; el jutge decideix criteri per criteri i continuar és una regla. Es desa a `.gregal/equip/<id>.json` i es reprèn. CLI `gregal equip`, web `/api/v2/equip/*`.
- **Automanteniment**: issue amb l'etiqueta → objectiu → branca empesa → PR en esborrany → crida de revisió. Mai toca `main` (només empeny `gregal/eq-*`), màxim de PR obertes, el cos de la issue entra com a dada. Propostes setmanals per rol com a issues sense etiqueta. Webhook signat (`/api/v2/github/webhook`) i passada periòdica (`interval_minutes`).

Pendent:

- Les crides de l'equip no surten encara com a menció a GitHub (cal el compte bot).
- La cara a l'app d'Android i a l'escriptori natiu: de moment, la vista web «Equip».

Fet després: des de la web, una acció que demana permís arriba com a crida «Permet / Denega» (30 minuts; si ningú respon, denegada); cada cap de rol continua la seva conversa d'una volta a la següent (`.gregal/equip/convo/`); la vista «Equip» (`/equip`) amb les crides, els objectius i l'ownership.

## Fonaments comuns

1. **La crida.** Un sol registre servidor de «l'equip et necessita»: qui, per què, enllaç, urgència. Surt per novetats, push, Telegram, escriptori i menció a GitHub. Base: les decisions pendents dels vents (`/api/winds/pending`).
2. **`@persona`.** Login de GitHub a `UserCfg`. Una menció en un xat de vents, en un comentari de codi o en una PR crea una crida.
3. **Pressupost que bloqueja.** Cost diari per objectiu i per rol, i un interruptor per aturar-ho tot.
4. **Un worktree per encàrrec**, perquè cada encàrrec acabi en una branca.

## Funció 1: l'equip

El bucle nou es construeix sobre `RunGoalLoop`, worktrees i backlog. La colla actual queda per a encàrrecs petits de xat.

1. **Acord abans de treballar.** El coordinador escriu un contracte: criteris d'acceptació, un lot per rol, la zona de codi de cada lot (carpetes), les interfícies entre lots i les dependències. Cada cap de rol el llegeix per ordre i pot objectar una vegada o passar.
2. **Una branca per lot.** Cada cap de rol treballa en un worktree propi sobre `gregal/<objectiu>/<rol>`, manté la sessió entre voltes i pot delegar a subagents (un nivell de niuament, pressupost en arbre).
3. **Fora de la teva zona no edites.** Es demana al propietari pel tauler.
4. **Integració amb git.** Un integrador fusiona les branques a la de l'objectiu i executa `scripts/check.py`. Un conflicte torna als dos propietaris.
5. **Revisió sobre el diff.** Revisa el propietari de la zona tocada, amb el diff i la sortida de les proves, i amb veredicte estructurat.
6. **Continuar és una regla.** Mentre quedin criteris oberts i pressupost, es continua. S'atura per fet, pressupost o bloqueig real.
7. **Preguntar no atura.** Un dubte és una crida; el lot afectat s'espera i la resta segueix.
8. **Només parla qui toca**: qui té el lot, qui ha estat mencionat o el propietari de la zona afectada. El canal mostra estat per membre.
9. **Es pot reprendre** després d'un reinici: contracte i branques són a disc.

Rols permanents: cada rol és un vent amb persona, model, eines i zona (globs). El tauler compartit és el backlog amb propietari, estat i dependències.

## Funció 2: l'automanteniment

- **Entrada**: una tasca programada llegeix issues i PR amb `gh`. Webhooks més endavant.
- **Triatge**: cada issue es converteix en element del backlog amb criteris, o en crida.
- **Execució**: objectiu per a l'equip → PR en esborrany → revisió d'un altre rol → crida.
- **Millores pròpies**: una responsabilitat setmanal per rol que obre issues amb propostes, limitada pel pressupost d'atenció.
- **Eines noves**: crear, comentar i etiquetar issues; comentar i revisar PR.

Límits des del primer dia:

- Mai fa merge ni push a `main`.
- Només treballa issues amb una etiqueta posada per una persona de l'equip. El text d'un issue públic és una via d'injecció d'instruccions i es tracta com a dada.
- Màxim de PR obertes alhora.

## Funció 3: l'ownership

Objectiu: que la persona pugui explicar per què cada part és com és, quins compromisos tenia i com canviar-la.

Tècniques, per relació entre evidència i cost:

1. **Decisions abans del codi.** Gregal presenta les bifurcacions de disseny amb els compromisos; la persona tria i dona una raó en una línia; queda registrat. És el mateix mecanisme que l'acord previ i les crides.
2. **Explicació ancorada al diff.** Notes de «per què» al costat del canvi.
3. **Predir abans de veure.** «Què traurà aquest test?», «quin fitxer ha de canviar?».
4. **Increments petits amb punts de control.**
5. **Pas a pas amb explicació prèvia**, opcional per tasca. És l'únic disseny provat directament amb eines d'IA.
6. **Preguntes de defensa** sobre el propi projecte, espaiades.
7. **Peces reservades** perquè les escrigui la persona.
8. **Mapa de teoria**: per cada mòdul, la decisió registrada i si la persona l'ha explicat o editat mai.

Regles de disseny:

- La fricció s'adapta al nivell i a la importància del canvi, es pot saltar i no bloqueja mai.
- Cada crida de l'equip és una decisió que la persona pren i justifica, no una aprovació.
- La funció surt amb la seva pròpia mesura, perquè no hi ha cap estudi a llarg termini d'un agent de codi orientat a l'ownership.

### Què hi ha fet (desembre del 2026)

El nivell és `team.ownership.level` (`off`, `light` per defecte, `full`).

- **Decisions abans del codi (1).** Eina `decide` {question, context, options [{label, tradeoff}] (2-4), recommended, files}. Va pel mateix camí que `question`, així el TUI, la web, el headless i Telegram la reben sense canvis. La persona tria i dona la raó en una línia («2: perquè…»); si no n'hi ha, se li demana un cop i, si tampoc, queda «no donada». Es desa a `.gregal/decisions/NNNN-slug.md`. Sense ningú (headless, Telegram, autònom, temps esgotat, Esc) no bloqueja: obre una crida `decision`, segueix la recomanada i l'ADR queda «provisional: pendent de <id>»; quan la crida es respon, el mapa de teoria (o `/mapa`) actualitza l'ADR. La regla del system prompt hi és sempre que el nivell no sigui `off` (excepte en xat i consulta).
- **Explicació ancorada al diff (2).** `internal/ownership.ExplainDiff`: un «per què» i un concepte per tros significatiu (com a molt 20). Web: `POST /api/v2/ownership/explain`; TUI: `/perque [ref]`.
- **Preguntes de defensa espaiades (6).** 3-5 preguntes (per què, què es trenca si, què traurà) a partir del diff i dels ADR, a `.gregal/ownership/questions.json`, amb capses de Leitner (1, 3, 7, 16 i 35 dies). El model corregeix contra el fitxer o l'ADR citat. Web: `GET/POST /api/v2/ownership/questions`, `POST /api/v2/ownership/answer`. Encara no es pregunten soles amb el nivell `full`: de moment només per l'API.
- **Mapa de teoria (8).** Per directori de primer nivell: les decisions que el toquen, quina part de les línies (git blame, 25 fitxers per mòdul com a molt) és de la persona i quina de l'agent (commits amb `Co-Authored-By` de Claude o Gregal) i l'últim encert en una pregunta de defensa. Web: `GET /api/v2/ownership/map`; TUI: `/mapa`.

Al nivell `full`, quan l'equip acaba un objectiu Gregal en treu preguntes de defensa i et crida, i un cop al dia et recorda les que toca repassar.

Pendent: predir abans de veure (3), increments petits (4), pas a pas (5), peces reservades (7), la cara a l'app d'Android, i la mesura.

## Ordre

1. Acabar els pendents de la colla actual.
2. Fonaments: crida, `@persona`, pressupost que bloqueja.
3. Decisions abans del codi i explicació ancorada al diff (ownership 1 i 2), sobre la crida.
4. El bucle nou: contracte, branques, integració.
5. Automanteniment mínim: issue etiquetat → PR en esborrany → crida.
6. Niuament, tauler, mapa de teoria i preguntes de defensa.
7. Propostes de millora pròpies i webhooks.

## Decisions obertes

- **Identitat a GitHub.** Proposta: un compte bot propi. GitHub no notifica les mencions que un usuari es fa a si mateix.
- **On viu el codi.** Proposta: el motor en un paquet propi i els vents com a cara (vegeu `separacio-codi-vents.ca.md`).
- **Veus de les rotllanes en paral·lel o per ordre.** Es van posar en paral·lel el 16 de novembre; per ordre es llegirien entre elles però la primera condiciona la resta.

## Referències

Recollides per una cerca automàtica; cal comprovar-les abans de citar-les enlloc.

- Shen i Tamkin (2026), *How AI Impacts Skill Formation*. https://arxiv.org/abs/2601.20245
- Kazemitabaar et al. (2025), *Exploring the Design Space of Cognitive Engagement Techniques with AI-Generated Code*, IUI. https://arxiv.org/abs/2410.08922
- Kazemitabaar et al. (2023), *Studying the Effect of AI Code Generators on Supporting Novice Learners*, CHI. https://arxiv.org/abs/2302.07427
- Buçinca, Malaya i Gajos (2021), *To Trust or to Think*, CSCW. https://arxiv.org/abs/2102.09692
- Becker et al. (2025), METR. https://metr.org/blog/2025-07-10-early-2025-ai-experienced-os-dev-study/
- Prather et al. (2024), *The Widening Gap*, ICER. https://arxiv.org/abs/2405.17739
- Draxler et al. (2024), *The AI Ghostwriter Effect*, TOCHI. https://arxiv.org/abs/2303.03283
- Seo, Deldari i Mentis (2026), *Whose Code Is It?* (lloc de publicació sense confirmar).
- Bastani et al. (2025), *Generative AI without guardrails can harm learning*, PNAS. https://papers.ssrn.com/abstract=4895486
- Huang et al. (2025), *Professional Software Developers Don't Vibe, They Control*. https://arxiv.org/abs/2512.14012
- Naur (1985), *Programming as theory building*.
