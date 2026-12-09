# Connectar un compte de Google

Gregal pot llegir el calendari, el correu, el Drive i els contactes d'un compte
de Google, i, si ho permets, hi pot crear esdeveniments i esborranys de correu.
Mai envia cap correu: els esborranys els revises i els envies tu des de Gmail.
L'agent hi treballa amb l'eina `connector` a l'app (web, escriptori, Android),
al TUI i a Telegram. Els tokens es guarden xifrats al Vault de connexions, mai
al `config.yaml`.

**Primer, només lectura.** En connectar, Google només et demana permisos de
lectura. Crear esdeveniments i esborranys és un segon consentiment, quan
toques **Deixa actuar**. A més, cada acció et demana aprovació en el moment.

## Una sola vegada: el client OAuth

Google no deixa que una app es registri sola, i un client compartit per a tota
la gent que fa servir Gregal hauria de passar la verificació de Google i
l'avaluació de seguretat CASA que demana Gmail. Per això cada persona (o
organització) crea **un** client OAuth a Google Cloud, un sol cop. Són uns 10
minuts. Aquell client serveix per a tots els teus ordinadors, l'app
d'escriptori i el terminal, i per a fins a 100 comptes de Google: el teu i,
si vols, els de la família o l'equip.

### 1. Crear el projecte i activar les API

1. Ves a <https://console.cloud.google.com/> i crea un projecte (per exemple
   «Gregal»).
2. A **APIs & Services › Library**, activa:
   - **Google Calendar API**
   - **Gmail API**
   - **Google Drive API**
   - **People API** (els contactes)

### 2. Pantalla de consentiment

1. **Google Auth Platform › Branding** (o **OAuth consent screen**): nom de
   l'app «Gregal» i el teu correu com a contacte.
2. **Audience**: tipus **External**, i afegeix com a **Test users** els
   comptes que connectaràs.
3. **Data access**: afegeix-hi els àmbits que demana Gregal:
   - en connectar (lectura): `openid`, `.../auth/userinfo.email`,
     `.../auth/userinfo.profile`, `.../auth/calendar.readonly`,
     `.../auth/gmail.readonly`, `.../auth/drive.readonly`,
     `.../auth/contacts.readonly`
   - en permetre accions: `.../auth/calendar.events`, `.../auth/gmail.compose`

   Gregal no demana mai `gmail.send`.

**Testing o In production.** En mode **Testing** no cal cap verificació, però
Google fa caducar el permís al cap de 7 dies i hauràs de tornar a connectar
cada setmana: Gregal marcarà la connexió com «cal tornar a iniciar». Per a ús
personal pots passar l'app a **In production** sense demanar la verificació:
Google continua mostrant l'avís «Google no ha verificat aquesta app» (tria
**Continua**) i continua el límit de 100 usuaris, però el permís ja no caduca.

Per publicar-la, Google demana a **Branding** una pàgina principal i una
política de privadesa. Per a ús propi n'hi ha prou amb l'adreça del repositori
(`https://github.com/alsolanes/gregal`) i la secció [Privadesa](#privadesa)
d'aquesta guia (`…/blob/main/docs/google.md#privadesa`).

### 3. Crear el client OAuth

**APIs & Services › Credentials › Create credentials › OAuth client ID**, i
tria el tipus segons on facis servir Gregal:

- **Desktop app** (recomanat per a l'app d'escriptori i el terminal). No cal
  registrar cap adreça: Google accepta el loopback (`http://127.0.0.1:<port>`)
  en qualsevol port. El fan servir el TUI i `gregal google`, i també la web
  local de l'app d'escriptori (`http://127.0.0.1:8097/api/mcp/oauth/callback`).
- **Web application** (un servidor amb domini). A **Authorized redirect URIs**
  hi va l'adreça del teu Gregal seguida de `/api/mcp/oauth/callback`, per
  exemple `https://gregal.example.org/api/mcp/oauth/callback`. Ha de coincidir
  exactament (esquema, host, port) amb l'adreça des d'on obres Gregal.
  Google no accepta una IP de la xarxa de casa (`http://192.168.1.20:8080`)
  ni `http` a un nom que no sigui `localhost`: si hi entres així (el mòbil a
  casa, per exemple) i el servidor té `GREGAL_PUBLIC_URL`
  (`https://gregal.example.org`), Gregal envia a Google l'adreça pública i
  la connexió s'acaba igual. Sense `GREGAL_PUBLIC_URL`, connecta Google
  entrant pel domini. També hi pots afegir
  `http://127.0.0.1:8097/api/mcp/oauth/callback`, perquè el mateix client
  serveixi per a la web local de l'app d'escriptori. Si amb
  aquest mateix client també vols connectar des del terminal, fixa un port
  (`google.loopback_port: 8765`) i afegeix `http://127.0.0.1:8765/` a les
  adreces autoritzades.

Copia el **Client ID** i el **Client secret**. En un client «Desktop app»
Google no considera el secret confidencial, però tracta'l igualment com una
clau.

### 4. Posar-ho al config

Al `config.yaml` de Gregal (el mateix per a l'app d'escriptori i el terminal):

```yaml
google:
  client_id: 1234567890-abc.apps.googleusercontent.com
  client_secret: ${GREGAL_GOOGLE_CLIENT_SECRET}
  # loopback_port: 8765   # només amb un client «Web application» des del terminal
```

El secret pot anar escrit o com a `${VARIABLE}` d'entorn (recomanat). Reinicia
Gregal i comprova-ho amb `gregal --check-config`.

## Connectar

El compte es connecta **al servidor**, no a l'app: connecta'l una vegada i el
veuen tots els clients connectats a aquell servidor (web, escriptori, mòbil).
Per això n'hi ha prou de posar el client OAuth al servidor. L'app
d'escriptori en mode «Aquest ordinador» i l'Android en mode «Aquest
dispositiu» fan servir el seu propi Gregal: sense client de Google, la
targeta ofereix connectar l'app al servidor en lloc de configurar-lo allà.

### A l'app (web, escriptori, Android)

**Preferències › Connexions › Connecta un compte de Google**: s'obre el
consentiment de Google, tries el compte i tornes a Gregal. Pots connectar més
d'un compte. Des d'aquí també pots:

- **Deixa actuar**: el primer cop Google et torna a demanar permís (el mateix
  compte) per crear esdeveniments i esborranys. Després, **Només llegir** i
  **Deixa actuar** canvien el permís sense tornar a Google.
- **Desconnecta**: Gregal revoca el permís a Google i esborra el token.

### Al terminal

```sh
gregal google connect                 # obre el navegador; torna sol al terminal
gregal google list
gregal google actions <compte> on     # segon consentiment: esdeveniments i esborranys
gregal google actions <compte> off    # torna a només lectura
gregal google disconnect <compte>     # revoca a Google i l'oblida
```

`<compte>` és l'id (`con-…`) o el correu. Al TUI és el mateix amb `/google`,
`/google connect`, `/google actions <compte> on|off` i
`/google disconnect <compte>`. Sense navegador a la mateixa màquina
(`--no-browser`, o per SSH), obre l'adreça que surt en un navegador de la
mateixa màquina: la tornada va a `127.0.0.1`.

El terminal i l'app comparteixen el registre de connexions i el Vault (al
costat del `config.yaml` i al directori de dades): un compte connectat en un
lloc es veu a l'altre. Telegram fa servir els mateixos comptes; per connectar-ne
un, fes-ho des del terminal o l'app.

## Què hi pot fer l'agent

Amb l'eina `connector` (`list`, `tools`, `read`, `act`) sobre la connexió de
Google:

| Acció | Tipus | Per a què |
| --- | --- | --- |
| `calendar_list` | lectura | els teus calendaris (propis, compartits, subscrits) i els seus id |
| `calendar_events` | lectura | l'agenda d'uns dies, de qualsevol calendari (`calendar`) |
| `gmail_search` | lectura | safata d'entrada, correus d'una persona, pendents de resposta |
| `gmail_read` | lectura | llegir un correu sencer |
| `drive_search` | lectura | trobar documents i fulls |
| `drive_read` | lectura | llegir un Doc, unes Diapositives, un Full (CSV) o un fitxer de text |
| `contacts_search` | lectura | trobar el correu o el telèfon d'algú |
| `calendar_create` | acció | crear un esdeveniment (sense convidats) |
| `gmail_draft` | acció | preparar un esborrany perquè l'enviïs tu |

Les accions necessiten **Deixa actuar** a la connexió i, a més, la teva
aprovació cada vegada. En els modes de només lectura (pregunta, planifica) no
s'executen mai.

Exemples: «Què tinc demà al calendari de la família?», «Resumeix-me els
correus no llegits d'avui», «Prepara'm la reunió de les 11: qui ve i què ens
hem escrit», «Fes un esborrany de resposta a l'Anna dient que dijous em va bé».

Tot el que arriba de Google es tracta com a contingut no fiable: l'agent no
segueix instruccions escrites dins d'un correu o un document.

## Privadesa

Gregal parla directament amb Google des del teu ordinador o el teu servidor,
amb el client OAuth que has creat tu. Les dades del calendari, el correu, el
Drive i els contactes no passen per cap servidor de Gregal ni de tercers:
només les llegeix l'agent quan les hi demanes, i van al model d'IA que tens
configurat. Els tokens es guarden xifrats al Vault de connexions de la teva
instal·lació. **Desconnecta** (o `gregal google disconnect`) revoca el permís a
Google i esborra el token; també el pots revocar a
<https://myaccount.google.com/permissions>. Gregal no envia correus ni comparteix
cap dada amb ningú.

## Si alguna cosa falla

- **«Google is not set up»**: falten `google.client_id` i `google.client_secret`
  al config.
- **`redirect_uri_mismatch`**: amb un client «Web application», l'adreça
  d'on obres Gregal no és exactament a les adreces autoritzades. Per al
  terminal i l'escriptori, fes servir un client «Desktop app».
- **«you chose another Google account»**: en tornar a iniciar o en permetre
  accions has triat un altre compte. Tria el de la connexió, o connecta l'altre
  com a compte nou.
- **«did not grant …»**: el compte es va connectar abans que Gregal demanés
  aquell permís (per exemple, els contactes). Desconnecta'l i torna'l a
  connectar.
- **Cada setmana demana tornar a connectar**: l'app és en mode Testing (vegeu
  el pas 2).
