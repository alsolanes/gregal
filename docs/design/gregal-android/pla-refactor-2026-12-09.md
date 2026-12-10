# Pla de refactor de l'agent Android

Data: 2026-12-09 · Branca: `refactor/android-fases`
Basat en el codi de `android/app/src/main/java/xyz/solanes/gregal` i en les revisions
`revisio-1.96.md`, `revisio-codex-2026-11-28.md`, `revisio-gemini4-2026-11-28.md` i
`vies-millora-ui-2026-12-07.md`.

Aquest document és el pla. La branca `refactor/android-fases` ja ha executat F0, F1, F2a i F5
(vegeu el balanç); F2b, F3, F4 i F6 queden pendents.

## 0. Balanç d'execució (2026-12-10)

Base: **`origin/main`** (`dbb55c21`, 34 commits més nou que el `main` local inicial).

| Fase | Estat | Evidència |
|---|---|---|
| F0 · fre i mesura | ✅ | `ScreenCatalogTest`, `scripts/android-metrics.sh` |
| F1 · una sola porta a la xarxa | ✅ | `ApiAccess.kt`; construccions a mà → 0; cancel/steer per la connexió |
| F2a · partir el fitxer per àmbits | ✅ | ViewModel **7.739 → 597 línies**; ~39 fitxers `Gregal*.kt` |
| F2b · state holders | ✅ | **8 holders** (`Settings`, `Work`, `Vents`, `Chat`, `Shell`, `Connection`, `Content`, `Company`): **187 flows fora**; el ViewModel no en té cap |
| F3 · paquets | ✅ | `data/` (xarxa), `state/` (8 holders + Navigator) i `ui/` (118 fitxers Compose) |
| F4 · un sol vocabulari | ✅ | `Wind` → `Vent`: 163 símbols i 62 fitxers, manifest inclòs |
| F5 · navegació | ✅ | `Navigator.kt` + `NavigatorTest` |
| F6 · UI per àrea | 🟡 | V2 (salutació en text pla); V1/V3/V4/V5 ja eren al codi actual; V6–V8 depenen de disseny |

F2 s'ha fet en dues etapes: **F2a** parteix el fitxer per àmbits amb extensions `internal`;
**F2b** comença a convertir aquests àmbits en state holders amb estat propi (Settings ja hi és).

## 1. Estat de partida (mesurat el 2026-12-09)

| Mètrica | Valor |
|---|---|
| Fitxers Kotlin a `src/main` | 163 |
| Línies a `src/main` | ~59.140 |
| Paquets Kotlin | **1** (`xyz.solanes.gregal`; cap subpaquet) |
| `GregalViewModel.kt` | **7.519 línies · 455 `fun` · 77 `MutableStateFlow`** |
| `GregalApi.kt` | 2.142 línies; la classe és a la línia 90, els DTO a partir de 1.647 |
| `AppStrings.kt` | 3.865 línies (strings incrustats, no a `res/values`) |
| `CompanyScreen.kt` | 2.744 línies |
| Valors d'`enum Screen` | **23** (18 quan es va escriure `encarrec-revisio-ia.md`) |
| Prefixos de fitxer | 23 `Vents*`, 20 `Wind*`, 3 `Chat*` |
| Tests | 198 fitxers unitaris (Robolectric) + 1 d'instrumentat |
| `GregalApi(...)` construït a mà | **12 llocs** (5 al ViewModel, 7 en sis fitxers) + 55 usos d'`api.` |

**Diagnòstic en una frase:** el problema no és que falti capa de xarxa (ja existeix
`GregalApi`), sinó que **el ViewModel no la posseeix** i que **l'estat de 23 pantalles viu en un
sol objecte**; la resta (noms, calaix, pantalles) és conseqüència d'això.

### Troballa prèvia (es corregeix a F1)

`Conn.api()` (`GregalViewModel.kt:44-52`) construeix l'API amb `ServerPick.base(...)`, que tria
LAN o domini exterior. Però `cancelTurn` i `steerWind` (`GregalViewModel.kt:6457, 6477`)
construeixen l'API amb `baseUrlOf(...)`, que **no** fa aquesta tria. És a dir: la resta de crides
d'una connexió per túnel van a l'adreça bona, i aquestes dues no. No és un problema de gust: és
una inconsistència que es pot manifestar com «aturar un torn falla quan ets fora de casa».

---

## 2. Regles del joc

1. **Refactor, no redisseny.** El comportament visible no canvia. Els canvis de UI són F6, no
   aquest pla.
2. **Cada fase compila i passa `./gradlew testDebugUnitTest`.** Si una fase necessita canviar
   tests per passar, és que ha canviat comportament: aturar-se i revisar.
3. **No barrejar «moure» amb «canviar».** Un commit per moviment; un altre per comportament.
4. **Si una fase toca més de ~15 fitxers, es parteix.**
5. **`Screen` congelat** fins a F5: cap valor nou. Les pantalles noves, primer a la llista i al
   pla de navegació, no al codi.
6. **La xarxa de seguretat és la suite existent** (198 fitxers). No cal escriure tests nous per
   a cada línia moguda; sí per a cada comportament tocat.

---

## 3. Fases

### F0 · Fre i mesura (½ dia)

**Objectiu.** Que el creixement es vegi abans de tocar res.

- `ScreenCatalogTest`: fixa la llista exacta de valors de `Screen` i la seva `AppArea`
  (`ModeNavigation.kt`). Afegir una pantalla passa a ser un acte deliberat, no un side effect.
- `scripts/android-metrics.sh`: línies per fitxer, top-10, funcions per classe i comptador per
  prefix (`Vents*`/`Wind*`/`Chat*`). Sortida abans/després per mesurar el progrés.

**No es toca.** Cap fitxer de producció.

**Verificació.** `./gradlew testDebugUnitTest --tests '*ScreenCatalogTest'`; l'script corre en
menys d'un segon.

**Risc.** Nul.

---

### F1 · Una sola porta a la xarxa (pilot, 1-2 dies)

**Objectiu.** Cap `GregalApi(` construït a mà fora d'una fàbrica; i corregir la troballa.

**Talls.**

1. Afegir una fàbrica amb dos camins **amb noms que no es puguin confondre**:
   - `Conn.api()` (ja existeix) per a connexions vives → `ServerPick.base`.
   - `apiDirecte(host, port, token)` per a quan encara no hi ha connexió → `baseUrlOf`.
     Només per a `entra` i `registerAccount`, que és exactament el seu cas.
2. `entra` i `registerAccount` (`GregalViewModel.kt:1708, 1733`) passen a `apiDirecte`.
   Semàntica idèntica, intenció explícita. La resta de llocs que ja usaven `baseUrlOf` es
   migren igual (CompanyScreen, VentsPush, WindWatch, VentsImages); els que apunten al backend
   local, a `apiLocal` (JobAlarms, LocalServer).
3. `cancelTurn`, `steerWind` i `steerRotllana` (`6457, 6477, 6513`) passen a `_conn.value.api()`
   → **corregeix la inconsistència LAN/domini**.
4. Test nou amb `FakeGregal`: per a una `Conn` remota, `cancelTurn`/`steerTurn` han de picar la
   mateixa base que `Conn.api()`, no `baseUrlOf()`.

**No es toca.** Ni la UI, ni les rutes, ni el format de les peticions.

**Verificació.** `./gradlew testDebugUnitTest`; i `grep -rn 'GregalApi(' android/app/src/main` ha
de retornar només la fàbrica.

**Risc.** Mitjà-baix: cancel·lar/steer toquen el xat. Rollback: `git revert` del commit de F1.

---

### F2 · Partir el ViewModel per àmbits (F2a ✅, F2b pendent)

**Objectiu.** Que `GregalViewModel` sigui una **fachada** que delega, no un monòlit. Objectiu
mesurable: **per sota de 1.500 línies** al final de F2.

**F2a (fet).** Les funcions s'han repartit per àmbit en ~24 fitxers (`GregalChat.kt`,
`GregalVents.kt`, `GregalSettings.kt`, `GregalNavigation.kt`, …) com a extensions `internal` de
`GregalViewModel`; l'estat (els 78 `StateFlow`) s'ha quedat al fitxer principal, que ha passat de
7.519 a 914 línies. Els tests existents passen sense canvis de comportament.

**F2b (fet).** Vuit holders amb estat propi: `SettingsState` (12), `WorkState` (15),
`VentsState` (32), `ChatState` (25), `ShellState` (17), `ConnectionState` (28),
`ContentState` (34) i `CompanyStateHolder` (25). El ViewModel no té cap `StateFlow`:
només vars efímeres del torn i 9 funcions.

L'ordre d'extracció (de menys a més acoblament) continua sent el de sota.

**Ordre d'extracció** (de menys a més acoblament, perquè cada pas consolidi el següent):

1. **`SettingsState`** — idioma, tema, preferències, pàgines de settings. Tests: `PrefsPagesUi`,
   `LocalePreferences`, `SettingsPage`.
2. **`WorkState`** — work items, jobs, flows, automatitzacions. Tests: `WorkCardShot`,
   `Programats`, `Automatitzacions`, `JobSchedule`.
3. **`VentsState`** — vents, company, avui, inbox, watch, activitat. Tests: `CompanyMode`,
   `VentsWebParity`, `Avui`, `VentsInbox`.
4. **`ChatState`** — missatges, streaming SSE, torns, aprovacions, preguntes, previews. És
   l'últim perquè és el més entrellaçat amb el protocol. Tests: `ChatThread`, `ChatSpace`,
   `CodeTurnBackground`, `SteerNotTaken`, `ApprovePlan`.

Cada state holder rep **només** els `MutableStateFlow` i les funcions que hi toquen; la resta de
funcions del ViewModel el criden. No es mou la UI ni els fitxers encara.

**No es toca.** `Screen`, navegació, ni signatures públiques que facin servir els `*Screen.kt`.

**Verificació.** Tests de l'àmbit + build complet. `android-metrics.sh` ha de baixar el top-1.

**Risc.** Alt si es fa de cop; per això va per àmbits i de dins cap enfora. Cada àmbit és un
commit independent i revertible.

---

### F3 · Paquets (fet)

**Objectiu.** Trencar el paquet únic.

Fet: `data/` (`GregalApi`, `ServerPick`, `ApiAccess`), `state/` (els 8 holders + `Navigator`) i
`ui/` (118 fitxers Compose). Les activitats (`MainActivity`, `VentsActivity`) es queden a l'arrel
perquè el manifest i els tests les referencien allà.

`ui/` és un sol paquet, no `ui/chat`/`ui/vents`/…: els fitxers es criden entre ells i més
profunditat hauria multiplicat els imports sense guanyar claredat; l'àmbit ja es llegeix pels noms
(`VentsChat*`, `Wind*`, `Chat*`).

**Regla.** Cada commit només mou fitxers i afegeix imports. Si cal tocar lògica, és un altre
commit.

**Verificació.** Compilació + tests; `git diff --stat` ha de mostrar només `package`/`import`.

**Risc.** Mecànic però voluminós; el compilador ho atrapa tot.

---

### F4 · Un sol vocabulari (fet al nucli)

**Objectiu.** Un concepte, un nom.

Fet: el tipus `Wind` passa a `Vent` i tots els símbols `Wind*` a `Vent*` (163 identificadors, 62
fitxers, serveis del manifest inclosos). Els noms visibles a l'usuari no canvien.

Es queden en minúscula els camps i variables interns (`windId`, `windChat`): canviar-los no aporta
claredat i faria molt més soroll. `Chat` i `VentsChat` també es queden: són dos conceptes
diferents (el xat de Codi i el xat dels vents).

**Verificació.** Tests verds; cap `Wind*`/`Vents*` barrejat dins del mateix concepte.

**Risc.** Baix; el compilador i l'IDE fan la feina. Fer-ho **després** de F3 per no renombrar
fitxers que encara s'han de moure.

---

### F5 · Navegació (1 setmana)

**Objectiu.** Treure la navegació del ViewModel i decidir l'inventari de pantalles.

- Extreure `Navigator` (enum `Screen` + `backStack` + `go`/`back`, avui `663-780`) a una classe
  pròpia amb els seus tests (`BackStackTest`, `ModeNavigation`, `OneAppNavigation`).
- Amb la base estable, executar la consolidació de pantalles de les revisions d'IA (V1-V8 de
  `vies-millora-ui-2026-12-07.md`): una porta per pantalla, portada d'una capa, barra inferior.
  Això ja és canvi visible i es fa amb captures abans/després com les de `docs/design/android/`.

**Verificació.** Els tests de navegació + recorregut manual dels camins que obren pantalles
notificacions i enllaços.

**Risc.** Mitjà; toca hàbits d'usuari. Fer-ho al final, quan el codi ja perdona.

---

### F6 · UI per àrea (parcial)

Auditat contra el codi actual (2026-12): **V3** (barra inferior) ja hi és i la càpsula `AskTabs`
ja no existeix; **V4** (paleta d'acció) i **V5** (Desat) també estan resolts. **Fet:** V2, la
salutació de la portada en text pla en lloc de bombolles d'assistent.

Pendent: la resta de V2 (mida de la cara a la capçalera), V6 (estats buits), V7 (menú «…») i V8
(Codi dins Vents). Són decisions de producte, no refactor.

---

## 4. Què **no** farem en aquest pla

- No reescrivim Compose ni migrem a Navigation Compose.
- No toquem el backend Go ni el protocol.
- No movem els strings d'`AppStrings.kt` a `res/values` (tasca pròpia, un cop el codi estigui
  partit).
- No canviem el comportament visible fins a F5.

---

## 5. Mètriques d'èxit

| Mètrica | Avui | Objectiu |
|---|---|---|
| `GregalViewModel.kt` | **914 línies (F2a ✅)** | < 1.500; F2b en treu l'estat |
| Fitxers > 2.000 línies (sense `AppStrings`) | 3 | 2 (F2) |
| `GregalApi(` fora de la fàbrica | 4 | 0 (F1) |
| Paquets | 1 | 4 (`data`, `state`, `ui`, arrel) ✅ |
| `Screen` | 23 i creixent | congelat a F0; consolidat a F5 |
| Tests | 198 + 1 | sense baixar; +1 per comportament tocat |

Com es comprova cada fase: `cd android && ./gradlew testDebugUnitTest`, més
`scripts/android-metrics.sh` abans/després.

---

## 6. Ordre recomanat

```
F0  (fre)  ─▶  F1  (xarxa, pilot)  ─▶  F2.1 settings ─▶ F2.2 work ─▶ F2.3 vents ─▶ F2.4 chat
                                             │
                                             └─▶ F3 (paquets) intercalat
                                                              └─▶ F4 (vocabulari) ─▶ F5 (navegació) ─▶ F6 (UI)
```

Cada fletxa és un punt de revisió on es pot aturar el pla sense deixar res a mitges.
