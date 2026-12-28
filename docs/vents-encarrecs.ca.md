# Encàrrecs dels vents: feina llarga que continua sola

Demanes a un vent des del mòbil «fes-me una app per comptar passos» o «fes-me una web de receptes», tanques l'app i te'n vas. El vent hi treballa tot el temps que calgui, sobreviu als reinicis del servidor i, quan acaba, t'envia el resultat (l'APK, el ZIP, l'enllaç de la web) amb un avís al mòbil.

Codi: `internal/web/winds_encarrec.go`. API: `/api/winds/encarrecs` a [api-contract.md](api-contract.md).

## Quan un torn és un encàrrec

Un missatge al xat d'un vent que demana fer alguna cosa (construir, crear, fer) és un encàrrec. Són els mateixos senyals que treuen un torn de «A fons»: `/api/winds/intent` → `work`, o una petició com «Vull una pàgina web…» que no és una pregunta, una negació ni una recerca. Una pregunta curta continua sent un torn normal.

No cal cap botó nou als clients:

- Si la feina hi cap en el torn, la resposta arriba al xat i es retira el registre temporal de l’encàrrec.
- Si no hi cap, el torn no tanca amb una resposta parcial i «Continua». El vent diu «segueixo treballant-hi en segon pla» i continua sol.
- Una conversa corrent que es queda sense passos acaba amb una resposta parcial. El servidor només continua en segon pla les peticions identificades com a encàrrecs.

## Com aguanta

- **Desament.** L’encàrrec es desa a `windStateDir/encarrecs/<id>.json` abans de decidir permisos, després de cada lot amb els resultats i quan arriba una correcció. Si el servidor no pot desar el progrés, el vent s’atura. Comprova l’espai i els permisos del servidor i revisa els canvis recents abans de reprendre la feina.
- **Trams de fons.** En segon pla l'encàrrec corre com un run de la cua compartida, en un carril propi (`encarrec:<id>`), sense bloquejar el directori. Així unes hores de feina no fan esperar Codi ni les altres converses. Cada tram continua des de l'últim punt desat. Té una hora activa per ronda (`encarrecLegRound`) i no els 15 minuts del torn en directe: altrament un build llarg (Rust, Gradle) o un model local lent quedarien tallats a cada tram i el tram següent els trobaria interromputs una vegada i una altra. Quan l'encàrrec s'acaba ho decideix el pressupost.
- **Context.** Un encàrrec fa servir com a màxim 240k tokens de context (`encarrecMaxWindow`), encara que el model en tingui 1M. Per sobre d'aquest sostre, el bucle poda les sortides d'eina velles. L'estat de la tasca viu al registre, no al context.
- **Reinicis.** En arrencar, el servidor reprèn els encàrrecs actius. Si hi ha una crida sense resultat, el vent ha de comprovar què va passar. Per repetir una mateixa escriptura o ordre interrompuda al servidor cal una nova aprovació puntual. Les lectures continuen sense aquest tràmit.
- **Aprovacions.** Instal·lar un JDK o l'SDK d'Android, baixar o esborrar fora del projecte continuen demanant permís. Si ningú no respon en 3 minuts, l'encàrrec s'aparca amb el mecanisme de les decisions durables (72 hores, avís al mòbil). Quan respons, continua com a encàrrec de fons, no com un sol torn.
- **Permisos concrets.** L'aprovació d'una instal·lació o d'una baixada cobreix l'ordre mostrada. Una altra ordre necessita un permís nou, encara que sigui del mateix encàrrec o del mateix domini. Si un pas conté diverses accions pendents, l'encàrrec conserva les respostes anteriors, incloses les negatives. Abans d'executar el lot torna a comprovar el compte, el fil, la carpeta, els arguments i la política actual.
- **Pas a segon pla.** El servidor desa l'avís al fil abans d'encuar la feina. Si falla el desament, conserva el darrer punt recuperable i evita enviar una notificació sense destí. Una decisió vinculada a un missatge que s'ha esborrat deixa de ser vàlida.
- **Errors del proveïdor.** Una caiguda passatgera (timeout, 429, 5xx) es reintenta fins a 5 vegades amb una pausa d'un minut, des del punt desat.

## Quan para

- **Passos sense avenç.** El bucle executa fins a vuit crides per pas. No demana aprovació per a les que queden fora d'aquest límit ni per a repeticions que ja ha descartat. Si tots els intents queden bloquejats durant quatre passos seguits, o tots es descarten com a repetits durant dos, tanca la ronda amb un resum parcial. Una correcció de la persona reinicia aquests comptadors.
- **Seqüències repetides.** Si tornen els mateixos dos a sis passos amb els mateixos resultats, a la tercera repetició el model rep una indicació per canviar d’estratègia. A la cinquena, l’encàrrec queda en pausa amb el motiu `stuck`. Pots reprendre’l des del darrer punt desat. Un resultat diferent trenca la seqüència. Les imatges i les consultes amb `bash_output` d’un procés encara actiu en queden fora.
- **Processos.** Consultar un procés en marxa no indica per si sol que el vent s'hagi encallat. Si un servei anuncia que escolta i deixa de produir sortida durant tres segons, `bash_output` torna el control perquè el vent el provi. Si s'ha demanat esperar un senyal concret amb `until`, el respecta. Tornar a consultar un procés ja acabat amb el mateix resultat sí que compta com a repetició.
- **Proves fallides.** Si una prova ha fallat i encara no hi ha una execució posterior satisfactòria de la mateixa prova, el vent rep un únic avís per corregir-ho i tornar-la a passar. En directe, el torn passa a segon pla. Si la prova queda pendent, l’encàrrec es pausa amb el motiu `tests`. S’hi pot tornar amb **Reprèn**. Una edició sense proves no activa per si sola aquest reintent.
- **Respostes sense feina.** Si el model no retorna res o anuncia una acció sense fer-la, Gregal li demana un cop que continuï. Si hi insisteix, es pausa. Una afirmació de feina feta sense cap acció confirmada també deixa l’encàrrec en pausa (`unverified`).
- **Acabat:** el vent dona la resposta final. Si ha construït un instal·lable (`.apk`, `.aab`, `.ipa`, `.exe`, `.msi`, `.dmg`, `.AppImage`, `.deb`) a la carpeta del projecte i no l'ha enviat, el servidor l'envia sol amb un enllaç `/f/` a la resposta i el posa al prestatge del vent.
- **Bloquejat:** el vent comença la resposta amb `BLOCKED:` perquè et necessita (una decisió, un compte, un pagament). Al fil hi queda el que necessita, sense la marca.
- **Encallat:** tres trams seguits sense avançar. Avançar és escriure alguna cosa (`write`, `edit`, `patch`, `publish`, `send_file`…) o executar una ordre que no havia executat mai en aquest encàrrec (un build nou, una instal·lació, els tests després d'un canvi fet amb `bash`). Tornar a llegir fitxers o tornar a llançar la mateixa ordre no compta. Abans de rendir-se, li demana una vegada que digui què el bloqueja i ho provi d'una altra manera (`nudged` al registre); si després d'això torna a avançar, ho pot tornar a demanar més endavant. Només para si el tram següent tampoc no avança.
- **Pressupost.** El límit és de 8 hores de feina activa o 400 passos. El vent comprova els passos que queden a cada petició al model, també en les verificacions i els reintents. Les esperes d’aprovació no hi compten.
- **Aturat:** «Atura» al xat (`/api/winds/cancel`) o `POST /api/winds/encarrecs {id, action:"stop"}`.

En tots els casos el vent ho diu al mateix fil, i l'avís arriba pel canal per on es va demanar. Avui els vents només es poden demanar des de l'app, així que l'avís és una novetat (font `feina:encarrec`, urgent) amb push al mòbil. Telegram encara no parla amb els vents; quan ho faci, l'encàrrec en recordarà l'origen (`origin`) per avisar per allà.

## Mentre treballa

- El vent surt ocupat (`busy:true` a `GET /api/winds/chat`) i «Atura» l'atura.
- Al xat directe del web i d’Android, escriu una indicació mentre el vent treballa. Enviar l’afegeix al pròxim pas segur. **Redirigeix ara** permet retirar la proposta del model, un permís en directe o l’espera d’un procés. Gregal conserva la feina feta i descarta les accions del mateix pas que encara no havien començat, incloses les que ja s’havien aprovat. Les edicions i els processos en marxa continuen. Una decisió que ja ha quedat aparcada encara requereix resposta.
- Si el servidor confirma que el torn ha acabat abans de rebre una redirecció, el text torna a l’esborrany del mateix fil. Una resposta de xarxa perduda deixa el lliurament sense confirmar. Revisa la conversa abans de repetir l’ordre.

- Es veu què fa. `GET /api/winds/encarrecs` dona els passos i el temps del tram en curs (no només els dels trams acabats) i, mentre treballa, l'eina que corre (`now_tool`), sobre què (`now`: l'ordre, el fitxer) i des de quan (`now_at`). `GET /api/winds/encarrecs/trace?id=` dona el rastre: el que pensa i les crides a eines amb els arguments i el resultat, el mateix que es veu en un torn en directe. Les apps el pinten al xat, desplegable, mentre l'encàrrec treballa en segon pla. El rastre és en memòria: es perd en reiniciar el servidor i es llença 30 minuts després d'acabar.
- En segon pla, l’encàrrec desa les correccions fins que entren a l’historial del pas corresponent. Una correcció rebuda durant la resposta final exigeix que el vent la consideri abans de tancar l’encàrrec, dins del pressupost disponible. Les preguntes sobre el progrés poden rebre una resposta breu basada en els passos, l’estat de les proves i fins a quatre missatges recents del vent. Redirigir o aturar des d’un altre fil no afecta la conversa activa.

## Eines de construir

En un torn d'encàrrec, el vent rep al final del missatge (no al system, perquè no trenqui la cache entre torns):

- l'estat de les eines de la màquina: `java`, `gradle`, `sdkmanager`, `adb`, `node`, `npm`, `python3`, `git`, `docker` i l'SDK d'Android;
- la regla de demanar totes les instal·lacions que falten d'una vegada i al principi, a nivell d'usuari i sense sudo, mai a mitja feina;
- la guia per construir, signar i lliurar APK, que abans només tenien els vents amb poders de servidor;
- l'ordre de lliurar el resultat amb `send_file` o `publish` i posar-ne l'enllaç a la resposta.

## Lliurament al mòbil

- L'avís d'una resposta desada porta el fil i l'identificador del missatge. Android pot preparar-ne una còpia breu en arribar la notificació i mostrar-la mentre consulta l'estat actual. La còpia queda separada per servidor, compte i fil. Les aprovacions tornen a consultar el servidor.
- Si es talla la connexió després d'enviar el missatge, l'app consulta el fil abans de donar el torn per acabat. Si en desconeix el resultat, ho indica i evita reenviar automàticament la mateixa feina. Els missatges locals que encara no s'havien enviat conserven el fil original encara que obris una notificació d'un altre xat.
- Els fitxers enviats amb `send_file` (enllaços `/f/<clau>/<nom>`) surten al prestatge del vent (`/api/winds/outputs`, `kind:"file"`).
- Android baixa els enllaços `/f/` del servidor connectat i els documents de Gregal a trossos, sense carregar-los sencers a la memòria. Un APK s'obre directament a l'instal·lador d'Android. La primera vegada demana permetre aquesta font, igual que les actualitzacions de l'app.

## Límits

- Mentre un vent fa un encàrrec, un missatge seu en una altra conversa no s'executa.
- El vent fa servir el model de sempre (el mateix enrutament per tasca que en el torn en directe), no un de diferent per a la feina llarga.
- La rotllana i la colla no fan encàrrecs. La colla segueix sent la feina d'equip, i si el servidor es reinicia diu «interrompuda».
