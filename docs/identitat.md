# Gregal Visual Identity: The Northeast Wind (Carta nàutica)

This document is the source of truth for the shared palette. `internal/tui/theme.go`,
`internal/web/index.html` (`:root`) and `android/.../Screens.kt` derive their
values from it. Go and web tests compare the implementation with these tables.

The dark and light palettes use the same token names with different values.
The TUI uses the dark palette; the web and desktop interfaces provide both and
follow the system theme unless the user chooses one.

## Paleta (Palette)

The first column contains the token names used by the interfaces and, where
applicable, identifiers from `theme.go`. Hex values are uppercase; tests
compare them case-insensitively. The names are historical (the palette used
to be sea foam and sand); the roles are what matter.

**Direction: «Instrument».** The look AI tools paint by default (near-black
cool slate, a single periwinkle accent, an accent glow at the top, 20 px cards
with 10% borders, Inter) is exactly what Gregal must not be. Gregal is an
engineering tool and dresses like one: the ground is **graphite** (a gray
with a thread of green, not blue-black), four surfaces rise in tone without
halos, and the one confident accent is a **calm, clear blue**, the clean sky
the gregal leaves behind (it used to be ochre, which made the whole app read
yellowish). The accent appears only where there is something to do: send, the
active mode, focus and the dot of the active row. Semantic colours (success,
warning, danger, info) are reserved for state. The sea-glass aqua (`onada`)
is the rare playful touch. There is **no ambient glow**: elevation is tone
(`fons` < `abisme` < `night` < `superficieAlta`), not shadows. Body text is
at least 4.5:1 (WCAG 2.2 AA) on every surface; even `faint` passes 4.5:1;
borders that matter (`boxIdle`) reach 3:1. `internal/tema` has a test that
checks these tables against `tema.go` and the contrast of every text token.

| name | hex | role |
|---|---|---|
| `escuma` | `#7FB2E5` | **primary accent** (calm blue): send, active mode, focus, active row, links |
| `escumaClara` | `#A6CBF0` | primary hover and animation highlight |
| `arena` | `#F29A74` | **warning** (coral), CODE mode |
| `onada` | `#7FC9C9` | **playful secondary** (sea glass): weathervane gusts, celebrations, autonomous mode, diff hunks |
| `algua` | `#22303A` | solid rules, rails and decorative borders |
| `fons` | `#0D1417` | main background: graphite |
| `abisme` | `#10181C` | sidebar, panels and code blocks |
| `night` | `#151F24` | raised surfaces: composer, cards, inputs and menus |
| `superficieAlta` | `#1C282E` | hovered or selected surface (highest elevation) |
| `text` | `#D9DEDF` | primary text, including assistant responses |
| `ink` | `#F3F5F4` | strong text: headings and brand name |
| `slate` | `#95A2A8` | muted text: metadata and descriptions |
| `faint` | `#8A989F` | subdued text: keyboard hints and version (still ≥4.5:1) |
| `green` | `#7FCF9E` | success, additions and completed tools |
| `red` | `#F08A8A` | danger: errors, deletions and denied actions |
| `lila` | `#C3ACF5` | **info**: GOAL mode text |
| `lilaFons` | `#2A2840` | GOAL mode badge background |

Web hairlines (`--line`, `--line-hi`, `--codi-vora`) are a cool gray
(`#9AA9B0`) at 10% and 20% opacity, not the accent: the accent stays scarce.
On the accent, text is `fons` (graphite on blue, 8.3:1).

The «Negre pur» theme (`negre`) is the same palette with true black for
`fons` and `abisme` (AMOLED) and surfaces `#0F171B` / `#182226`.

## Paleta clara (Light Palette)

The same instrument by day: a light gray ground, white surfaces, graphite
ink and a darker blue. Token roles remain the same. Accents are darker so
they read on light surfaces and light text reads on them (all ≥4.5:1).

| name | hex | role |
|---|---|---|
| `escumaClar` | `#245C9E` | **primary accent** on light backgrounds (6.8:1 on white) |
| `escumaClaraClar` | `#1B4A82` | primary hover |
| `arenaClar` | `#A3461C` | **warning**, CODE mode |
| `onadaClar` | `#0E6670` | playful secondary (deep sea glass) |
| `fonsClar` | `#F5F7F7` | main background: light gray |
| `abismeClar` | `#ECEFF0` | sidebar and panels |
| `nightClar` | `#FFFFFF` | surfaces: composer, cards and inputs |
| `superficieAltaClar` | `#E3E8EA` | hovered surface |
| `textClar` | `#1B2428` | primary text |
| `inkClar` | `#0D1417` | strong text |
| `slateClar` | `#4A575D` | muted text |
| `faintClar` | `#4E5B61` | subdued text (≥4.5:1 even on `superficieAltaClar`) |
| `alguaClar` | `#D5DCDF` | hairlines, rails and borders |
| `greenClar` | `#2D6A3F` | success and additions |
| `redClar` | `#B0283F` | danger: errors and deletions |
| `lilaClar` | `#6B3FC7` | info: GOAL mode text |
| `lilaFonsClar` | `#EEE8FD` | GOAL mode background |

The light theme's hairlines use graphite (`#0D1417`) at 14% and 28%
opacity. On the accent, text is `nightClar` (white).

## Lletra i forma

The desktop uses **Gregal Sans Cala** at 400, 500, 600 and 700 for interface text.
Codi and Vents use 600 for home headings. Local Electron windows bundle the
same files in desktop/. Font preferences and server branding take priority.
See [Gregal Sans Cala](../tools/gregal-sans/README.md) for the font sources.

Web defaults

- **IBM Plex Sans** for the interface and reading (14 px UI), weights 400,
  500 and 600: an engineering face, sober and legible. Headings are Plex at
  600, no forced capitals; section labels are small and quiet (`faint`,
  500), not tracked uppercase.
- **IBM Plex Mono** (400, 500) for code, paths, branches, the model name,
  timings and keyboard hints.
- Both are bundled (OFL, latin subset) under `internal/web/app/fonts/` and
  loaded by `app/instrument.css`; Preferències and server branding can still
  override them (`--font`, `--mono`). The TUI keeps the terminal's font;
  Android keeps the system font for now.
- **Shape:** 4–6 px radius for controls (`--r-sm`), 8–10 px for boxes
  (`--r-lg`, the composer 10 px); solid 1 px rules; no glow, no translucent
  coloured halos. The inspired themes keep their own rounder shapes.
- **Gesture: the accent dot.** The active row in a list carries a small
  blue dot, and the active mode is a blue badge. Nothing else is the accent
  colour unless it can be pressed.

## Temes inspirats

A més del fosc i el clar de casa, la finestra (web i escriptori) té tres
temes inspirats en altres eines. Són el mateix joc de tokens amb altres
valors: viuen a `internal/tema/tema.go` (`Gpt()`, `Claude()`, `Opencode()`),
el CSS es genera igual que els altres i el test d'identitat els exigeix els
mateixos tokens. El TUI continua sempre fosc.

| tema | fons | text | accent | aire |
|---|---|---|---|---|
| `gpt` (ChatGPT) | `#FFFFFF` blanc | `#1A1A1A` | `#10A37F` verd | clar neutre, grisos càlids |
| `claude` (Claude) | `#F0EEE6` closca | `#262522` | `#C15F3C` corall | crema càlid |
| `opencode` (OpenCode) | `#0A0A0C` zinc | `#E4E4E7` | `#E8833A` taronja | fosc neutre |
| `mistral` (Le Chat) | `#FFFBF4` blanc càlid | `#2A231A` | `#CE4E00` taronja | clar càlid |
| `gemini` (Gemini) | `#F8FAFF` blanc blavós | `#17294D` | `#1A73E8` blau | clar fred |
| `grok` (Grok) | `#000000` negre pur | `#EDEDEF` | `#F5F5F5` blanc | fosc mínim, monocrom |

Tot el text passa AA sobre el seu fons; els accents són només UI (botons,
vores), com al clar de casa.

## Colors del codi

Vuit categories i prou. Chroma en distingeix desenes, però amb més de vuit
colors un bloc de codi deixa de llegir-se. Els valors són els mateixos al
TUI i a la web: surten d'`internal/tema`, que és qui construeix l'estil de
chroma i el de glamour.

| categoria | fosc | clar | ve de |
|---|---|---|---|
| paraula clau | `#E0A458` | `#855614` | ocre (l'antic accent: contrasta amb el blau de les funcions) |
| cadena | `#7FCF9E` | `#2D6A3F` | `green` |
| número | `#F29A74` | `#A3461C` | `arena` |
| comentari | `#8A989F` | `#4E5B61` | `faint` |
| funció | `#8FBBD9` | `#1F5A85` | blau |
| tipus | `#C3ACF5` | `#6B3FC7` | `lila` |
| operador | `#95A2A8` | `#4A575D` | `slate` |
| nom | `#D9DEDF` | `#1B2428` | `text` |

## Insígnies de mode

Les quatre, sempre amb `Padding(0,1)` / `padding: 0 6px`, negreta, i el mateix
color a tots els fronts. El text de la insígnia és `fons` (fosc sobre clar)
llevat d'OBJECTIU.

| mode | etiqueta | fons | text |
|---|---|---|---|
| code | `CODE` | `arena` | `fons` |
| chat | `XAT` | `escuma` | `fons` |
| inspect | `CONSULTA` | `onada` | `fons` |
| goal | `OBJECTIU` | `lilaFons` | `lila` |

## Correspondència per front

**TUI** (`theme.go`): els noms de la taula són els identificadors. `boxIdle`
(`#55676F`, clar `#7D8A90`) és la vora del composer en repòs: un gris de grafit
entre `algua` i `faint` que arriba a 3:1 sobre el fons; s'hi tolera com a únic
to derivat.

**Web i escriptori** (`index.html :root`):

| token | valor |
|---|---|
| `--bg` | `fons` |
| `--sidebar`, `--panel` | `abisme` |
| `--surface` | `night` |
| `--surface-hi` | `superficieAlta` |
| `--line` / `--line-hi` | gris fred (`Vora`) al 10% / 20% (clar: 14% / 28%) |
| `--ink` | `ink` |
| `--text` | `text` |
| `--muted` | `slate` |
| `--faint` | `faint` |
| `--accent` / `--accent-hi` | `escuma` / `escumaClara` |
| `--amber` | `arena` |
| `--green` / `--red` | `green` / `red` |

La marca (`.brand-mark`) és la ratxa de vent (vegeu «Marca»), `/app/icon.png`.

**Android** (`Theme.kt`): `Sea`=`escuma`, `SeaClara`=`escumaClara`,
`Sand`=`arena`, `Onada`=`onada`, `Lila`=`lila`, `DeepTop`=`fons`,
`DeepBottom`=`abisme`, `Superficie`=`night`, `CodeDark`=`superficieAlta`,
`Ink`=`ink`, `Tinta`=`text`, `Muted`=`slate`, `Faint`=`faint`. Els noms en
anglès es poden quedar; els valors no (`PaletaTest` ho comprova).

**Complement d'Office** (`internal/web/app/addin/taskpane.html`): els mateixos
tokens, clar per defecte i fosc quan Office és fosc; la marca a la capçalera.

**VS Code**: el panell lateral hereta colors, tipografia, contrast i focus
amb els tokens `--vscode-*`. La marca apareix a la capçalera i la barra
d'activitat; la conversa, les eines i el context són llegibles en clar i fosc.
La sortida de diagnòstic conserva el glif `≋`.

**Telegram**: text pla. La identitat és el to i el vocabulari de glifs.

## Marca

- **Gràfica: la ratxa de vent amb dos ulls** (Ventet, `internal/web/app/ventet.svg`,
  vista 1024): el blau de la marca, del blanc d'escuma de la punta a un blau
  fondo a la cua (`#E6F2FF` → `#B8D8F7` → `#7FB2E5` → `#4A7FC0`), i els ulls en
  `fons`. La marca i l'accent de l'app són el mateix color (abans la marca
  era ocre i l'app blava). És la icona de l'escriptori, la web (favicon i
  `.brand-mark`), VS Code, el complement d'Office i el llançador d'Android.
  Allà on es pugui pintar una imatge, és aquesta, i cap tema ni accent no la
  tenyeix.
- **Icona d'app**: la mateixa marca sobre una rajola de grafit (radial
  `#22313A` → `#131C21` → `#0D1417`, amb un filet `#3F5562`), perquè
  contrasti a barres clares i fosques. És l'icona de Windows (`.ico` amb marcs
  de 16 a 256 px, els petits ajustats al píxel), Linux, el favicon, el manifest,
  l'extensió de Chrome i el complement d'Office. Les icones es generen amb `node desktop/brand.cjs` i `@resvg/resvg-js@2.6.2`.
- **Una sola cara.** No hi ha temes amb el nom o l'aire d'altres productes.
  Els temes són els de casa (fosc, negre pur, clar i Calma) i tots els espais
  (Codi, Vents, Docs, Android, el terminal) fan servir la mateixa paleta. Qui
  vol un altre to el tria amb l'accent a Configuració → Aparença: canvia el
  color de l'acció, no la marca.
- **Text: `≋`** on només hi ha text monoespaiat (TUI, Telegram, CLI, la
  sortida de VS Code), i la mascota de text del TUI `‹••›` (la mateixa ratxa
  amb ulls).
- El penell flotant de l'escriptori és la mascota (apagada per defecte), no la
  marca.

## Vocabulari de modes

El mateix a totes les interfícies (els ids interns no canvien: config, API i
sessions desades en depenen; `agent.ModeFromWord` accepta tots els noms):

| es veu | català | id intern | glif |
|---|---|---|---|
| Ask | Pregunta | `chat` (i `inspect`, «pregunta · eines») | `◇` |
| Act | Actua | `code` | `◆` |
| Goal | Objectiu | `goal` | `◆` |
| Autonomous | Autònom | `autonomous` | `◆` |
| Debug | Depuració | `debug` | `◆` |

Ask/Act són els dos modes principals (interruptor a la web i al mòbil, primera
fila del teclat de Telegram); els altres tres són modes especials.

## Vocabulari de glifs

Els mateixos a tots els fronts que pintin text monoespaiat.

| glif | vol dir |
|---|---|
| `≋` | Gregal (la marca, el logo, els títols d'ajuda) |
| `↗ ⇗` | Gregal: rumb 45° Nord-Est (el vent a la rosa dels vents) |
| `彡 ༄` | ràfega de vent / corrent aerodinàmic |
| `(≋ ↗)` | mascota del Gregal (el vent que guia el mar) |
| `≋ ≈ ~ ·` | l'onada, de cim a calma; també els passos de la línia d'horitzó |
| `▣` | projecte / workspace |
| `■ □` | permisos: ple = cada eina delicada demana permís; buit = permissiu |
| `•` | un caràcter d'una clau d'API mentre s'escriu |
| `◆` | acció que canvia coses (CODE, confirma) |
| `◇` | acció que no en canvia (XAT, selector, pensament) |
| `◌` | esperant (aprovació pendent) |
| `┃` | rail d'eina o de bloc |
| `↑ ↓` | tokens amunt / avall |
| `⠋⠙⠹⠸⠼⠴⠦⠧⠇⠏` | spinner de feina (braille) |

Emoji només a Telegram i al mòbil, i pocs.

## Moviment: les tres animacions de la marea

Definides a `internal/tui/anim.go` i reproduïbles en CSS i Compose. **Regla
única: es mou només mentre hi ha feina.** En repòs tot està quiet; l'única
excepció és la mascota del logo del TUI, que respira a mig segon.

| nom | què és | on | quan |
|---|---|---|---|
| **l'onada que passa** (`tideLine`) | una sola cresta `·~≈≋≈~·` que travessa un buit d'esquerra a dreta, amb mar plana entre onada i onada | capçalera, entre el logo i la versió | torn en curs |
| **la cresta que llisca** (`shimmer`) | una banda de `escumaClara` de 3 columnes que recorre una etiqueta i fa una pausa abans de tornar | l'etiqueta "TREBALLANT" del composer | torn en curs |
| **el mesurador que batega** (`tideGauge`) | barra de context amb resolució de vuitens (`▏▎▍▌▋▊▉█`); per sobre del 80% l'última cel·la plena alterna `█`/`▓` | barra d'estat | sempre visible; batega només ≥80% |

Cadència: 60 ms per frame amb feina (el tick del TUI). En CSS, l'onada dura
~4 s per travessar 60 columnes i la cresta ~1,2 s per etiqueta amb 0,6 s de
pausa. El rellotge del torn (`elapsedShort`: `7s`, `2m04s`, `1h05m`) acompanya
la cresta: que es vegi quant fa que l'agent hi és treu l'angoixa de no saber si
s'ha penjat.

## Tipografia

- Terminal i codi: monoespaiada del sistema (`ui-monospace, SFMono-Regular,
  Menlo, Consolas, "Liberation Mono"`).
- A l’escriptori fem servir Gregal Sans Cala. Al web, IBM Plex Sans. Les fonts
  i la lletra monoespaiada se serveixen des del mateix
  Gregal (no cal xarxa). Mòbil: sans del sistema. El TUI fa servir la
  lletra del terminal.
- Títols en negreta i sense majúscules forçades llevat de les insígnies i les
  etiquetes d'estat (`TREBALLANT`, `CONFIRMA L'ACCIÓ`).

## Línia d'horitzó

`waveLine(width)`: l'onada s'esmorteeix cap als extrems —cim `≋` al centre,
`≈`, `~`, `·` i calma a les vores— en comptes d'una filera massissa. Separa la
capçalera del contingut i encapçala la benvinguda (màxim 48 columnes).
