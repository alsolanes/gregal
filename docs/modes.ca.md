# Modes i permisos

Gregal mostra les mateixes poques opcions a la web i l'app d'escriptori, la
interfície de terminal (TUI) i l'app d'Android: tres modes i, per a Actua, un
permís. (Anglès: [modes.md](modes.md).)

## Modes

| Mode | Què fa | Id intern |
|---|---|---|
| **Pregunta** | Respon i llegeix el projecte (fitxers, ordres segures de lectura, la web). No canvia res. | `chat` |
| **Planifica** | Investiga sense canviar res i proposa un pla numerat. No toca res fins que l'aproves; executar el pla passa a Actua. | `plan` |
| **Actua** | Fa canvis, executa ordres i verifica, amb el permís de sota. | `code`, o `autonomous` amb Autonomia total |

On es trien:

- **Web / escriptori:** el commutador de mode del compositor (`···`). `Tab`
  amb el camp buit fa Pregunta → Planifica → Actua; `/mode` igual, `/pla`
  passa a Planifica.
- **TUI:** `Shift+Tab` fa el cicle; `/mode` obre el selector;
  `/mode pregunta|planifica|actua` (també `ask|plan|act`).
- **Android:** el commutador Pregunta | Planifica | Actua del compositor.

A Planifica, enviar un missatge demana un pla (la mateixa exploració de
només lectura que `/plan`); el botó **Executa** de la targeta (TUI: `e`)
passa a Actua i l'executa amb el permís d'Actua que tenies.

## Permís d'Actua

| Permís | Què passa |
|---|---|
| **Demana abans de canviar** (perfils nous) | Cada edició, també dins del projecte, i cada ordre que canviï res pregunta abans. |
| **Aprova les edicions** | La feina dins de la carpeta del projecte passa sola: les edicions, les ordres de desenvolupament (`npm install`, `pytest`, `make`, `cargo`, `git add`…), engegar una app del projecte, les notes de coneixement del projecte i un commit local. Les ordres perilloses (`git push`, instal·lacions globals, `docker`, aturar processos, esborrats grans), escriure fora de la carpeta, PRs i serveis externs (MCP) continuen preguntant. |
| **Autonomia total** | Gregal executa els passos habituals de la feina i en comprova els resultats. Les accions sensibles demanen confirmació. Les prohibicions es mantenen. |

El permís que triïs s'aplica a Codi i als Vents. Fins i tot amb autonomia
total, cal confirmar una instal·lació al sistema, baixar paquets o binaris
amb una ordre, esborrar fora del projecte, descartar canvis, tocar serveis
del sistema, fer un `git push` o obrir una sol·licitud de canvis, tret que
una regla `allow` explícita de `permissions.rules` pre-autoritzi aquella ordre
concreta. Les regles no relaxen secrets, esborrar el projecte sencer ni les
denegacions dures. Les eines
MCP registrades com a lectura poden consultar dades. Actuar sobre un compte
connectat demana aprovar l'acció concreta.

Compartir un fitxer amb `send_file` crea un enllaç públic. Planifica,
Objectiu i Consulta no en poden crear. Pregunta demana confirmació fins
i tot per a un fitxer del projecte. A Actua els fitxers ordinaris dins
de les carpetes de treball autoritzades es poden lliurar directament.
Els fitxers reconeguts com a secrets queden bloquejats.

Una captura de tota la pantalla, obrir un túnel o aturar processos amb
una ordre del sistema demana confirmació. Pots consultar o aturar un
procés que Gregal ha engegat dins la mateixa sessió. Als Vents, la primera
publicació d'una web amb nom també demana permís. Una actualització del
mateix lloc públic pot aprofitar el permís vigent.

El navegador propi de Gregal i el teu Chrome tenen permisos separats.
Un permís de lloc cobreix la navegació i les interaccions ordinàries amb
aquell domini durant la sessió. Aprovar només un enviament o un lot que
passa per diversos dominis no concedeix aquest permís. En una web externa
cal confirmar accions com pujar fitxers, enviar amb Retorn o executar
JavaScript. Quan Gregal reconeix un camp de contrasenya, targeta o codi
d'un sol ús, o un control per canviar la contrasenya o confirmar una
transferència, deixa aquest pas a la persona.

El selector de mode de Codi només afecta Codi. Els Vents treballen en
Actua i comparteixen el nivell de permís amb Codi. Posar Codi a Pregunta
o Planifica no converteix els Vents en assistents de només lectura.

A la rotllana només pot fer canvis el primer que parla. Els altres membres
i les revisions poden llegir amb ordres com `ls`, `grep` o `git status`.
Compilar i executar proves requereix Actua. Els xats compartits només cerquen
a la web. Un estudi només escriu a la carpeta de pràctiques. Si una tasca
delegada requereix una confirmació personal i no té cap canal per demanar-la,
l'acció queda aturada.

On es tria: el botó del cadenat al costat del compositor (web, escriptori),
`/permissions` o `/permissions ask|edits|full` (TUI), **+ → Permís d'Actua**
(Android). A Pregunta i Planifica no es canvia res, així que el permís només
compta a Actua; triar-ne un hi passa. Sortir d'Actua i tornar-hi el conserva.

Queda desat al config: `mode` (`autonomous` per a l'Autonomia total) i
`permissions.access`. Els perfils nous porten `ask`. Un perfil existent amb el camp buit o amb `edits` conserva les edicions automàtiques.

## Avançat, fora del selector principal

- **Objectiu** (`/goal`, `/mode goal`): concreta un objectiu persistent amb
  preguntes. Es mostra com a Planifica amb l'etiqueta «Objectiu».
- **Depuració** (`/debug`, `/mode debug`): Actua amb un contracte de
  depuració. Es mostra com a Actua amb l'etiqueta «Depuració».
- **Consulta** (`/mode inspect`): Pregunta amb eines de lectura i sense
  preguntes, per a subagents i integracions. Es mostra com a Pregunta.
- **Revisor de permisos**. Activa'l a les preferències del web o d'Android,
  amb `/autoreview` al terminal o amb `permissions.mode: auto-review`.
  Decideix sobre les accions aptes per a revisió automàtica. Una resposta
  ambigua deixa la decisió a les teves mans. Les confirmacions personals
  sempre les fas tu.
- **Permisos per eina**: al fitxer de config (`permissions.tools`,
  `permissions.rules`, `bash_allow`, `bash_deny`, `permissions.subagents`). El
  TUI també té `/permissions tools`.

## Noms antics

Els configs antics, les sessions desades i els clients de l'API continuen
funcionant: `code` és Actua, `autonomous` és Actua amb Autonomia total, `chat`
i `inspect` són Pregunta, `goal` és Planifica (Objectiu), «Primer el pla» és
ara el mode Planifica, els permisos Manual i Accepta edicions són Aprova les
edicions, Auto (`/permissiu on`) és Autonomia total i el Revisor automàtic
passa a Preferències. `/api/mode` accepta també `ask`, `plan` i `act`.
