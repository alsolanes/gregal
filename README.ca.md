# <img src="internal/web/app/ventet.svg" width="44" alt=""> Gregal

[English](README.md) · [Català](README.ca.md) · [Versions](https://github.com/alsolanes/gregal/releases/latest) · [Manual](docs/manual.ca.md) · [Contribucions](CONTRIBUTING.md)

Gregal és un assistent d’intel·ligència artificial i un agent de programació que pots allotjar al teu servidor. Treballa des del terminal o l’escriptori i connecta-hi el navegador, Android o Telegram. Pots triar un model local o un proveïdor compatible amb l’API d’OpenAI.

- **Codi** llegeix i edita projectes, executa ordres i proves i mostra l’activitat de les eines. Pots revisar els canvis, recuperar punts de control i configurar els permisos.
- **Vents** agrupa converses, tasques, recordatoris i documents compartits. Amb Gregal Docs pots editar textos, fulls de càlcul i presentacions i intercanviar-los en formats de Microsoft Office i OpenDocument.
- **Persistent** alterna feina i revisió amb criteris comprovables. Pots triar models locals per a cada pas, afegir indicacions i reprendre una tasca llarga.
- **[Estudi](docs/workspace.ca.md)** crea plantilles editables amb IA a partir d’una idea, un estil o una referència visual. Adapta-les per capes i genera sèries amb dades d’un full de càlcul. **Notícies** segueix els temes que triïs i prepara reculls a Docs.
- **Integracions** amb eines MCP, una API HTTP i un [client Python](python). Hi ha un [exemple d’integració en Go](examples/company-chat).

La [guia de l’escriptori](docs/workspace.ca.md) explica com connectar un servidor de models, traslladar la connexió a altres equips i fer servir els sis espais de treball.

## Primer ús a Android

[Descarrega l’APK de Gregal](https://github.com/alsolanes/gregal/releases/latest). Inclou Vents i Codi. Tria on vols treballar.

- **Al mòbil** — Tria un proveïdor i enganxa la clau d’API. Gregal s’executa al telèfon i envia els missatges al proveïdor. No cal un PC.
- **Al meu servidor** — Per continuar una feina amb el mòbil tancat, [connecta un ordinador de confiança](docs/server.ca.md). Cada dispositiu té el seu historial.

Si tots dos dispositius són a la mateixa Wi-Fi de confiança, obre **Gregal Server** al PC. Quan aparegui el QR, escaneja’l amb la càmera del mòbil. Autoritza la connexió al PC només si els sis dígits coincideixen. La connexió local per HTTP no està xifrada.

## Primers passos des del codi font

Instal·la la versió de Go indicada a [go.mod](go.mod). Des de l’arrel del repositori, executa aquesta ordre.

```sh
go run . init
```

Configura el proveïdor, l’adreça del servei i els identificadors dels models. Els valors inicials són exemples. Mantén les credencials fora de Git. Consulta la [guia de primers passos](docs/getting-started.ca.md) o la [guia de models locals](docs/local-models.ca.md).

Obre el terminal amb `go run .` o la interfície web amb `go run . --serve`. Obre l’adreça que apareix al terminal. Comença en un projecte de prova i revisa els permisos abans d’autoritzar canvis en fitxers o l’execució d’ordres.

## Descarrega l’aplicació

Tria el fitxer que et correspon a la [darrera versió estable](https://github.com/alsolanes/gregal/releases/latest).

| Plataforma | Fitxer |
| --- | --- |
| Windows x64 | `Gregal-Setup-<versió>-x64.exe` amb actualitzacions automàtiques o `Gregal-Portable-<versió>-x64.exe` |
| Android | `Gregal-<versió>.apk` per a instal·lacions noves. Descarrega el motor local des de Gregal quan et calgui. Si ja tens Vents, actualitza des de l’app o amb `Gregal-Vents-<versió>.apk` per conservar el motor. |
| Linux, macOS i Windows | Tria el binari del terminal per al teu sistema i arquitectura (amd64 o arm64). |

L’instal·lador de Windows encara no està signat. Comprova les sumes de verificació de la versió. Les d’Android són a `gregal-vents-version.json`.

## Servidor propi

La [guia del servidor](docs/server.ca.md) explica l’autenticació, l’accés remot i les còpies de seguretat. Revisa la [política de seguretat](SECURITY.md) abans de connectar eines a dades privades o d’obrir el servei a la xarxa. Per crear un client, consulta el [contracte de l’API](docs/api-contract.md) i les [notes de compatibilitat](docs/compatibility.md).

## Comunitat

Pots [comunicar un error o proposar una funció](https://github.com/alsolanes/gregal/issues/new/choose), [contribuir al projecte](CONTRIBUTING.md) o [informar en privat d’una vulnerabilitat](SECURITY.md). Per preparar una versió, consulta la [guia de publicació](docs/release.md).

Gregal es distribueix amb [llicència MIT](LICENSE). Les dependències conserven els [avisos de tercers](internal/web/app/vendor/THIRD_PARTY_NOTICES.md), la [llicència de les fonts](internal/web/app/fonts/OFL.txt) i les [llicències dels recursos gràfics](internal/web/app/assets/pixel-office/README.md).

## Coneixement dels vents

[Importar skills, crear un vent des d’un perfil i revisar el coneixement](docs/skills-vents.ca.md)
