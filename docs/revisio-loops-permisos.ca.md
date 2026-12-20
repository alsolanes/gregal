# Revisió dels torns, els permisos i les notificacions dels Vents

## Què canvia a la v2.1.31

La [v2.1.29](https://github.com/alsolanes/gregal/releases/tag/v2.1.29)
introdueix la precàrrega breu del fil quan arriba un avís a Android i
millora la indicació que rep el model quan un procés continua en marxa.
La v2.1.30 va reorganitzar l’inici i les targetes de permís. La v2.1.31
millora la recuperació dels torns, el control de repeticions i les
comprovacions abans d’actuar.

Per fer feina habitual de desenvolupament recomanem **Actua** amb
**Aprova les edicions** en un projecte de confiança. Permet editar,
compilar i provar dins de la carpeta. En projectes desconeguts és preferible
**Demana abans de canviar**. Els Vents comparteixen el nivell de permís amb
Codi i tenen el seu propi mode de treball. Consulta els [modes](modes.ca.md).

## Què passava quan semblava que el torn havia fallat

| Símptoma | Canvi | Com es comprova |
|---|---|---|
| Una notificació obria la pantalla de connexió o un fil desfasat | El servidor desa el missatge abans de notificar. Android consulta la pàgina corresponent al servidor, el compte, el fil i el missatge. Pot mostrar-ne una vista prèvia mentre es connecta. | Obre l'avís amb l'app tancada i retarda la resposta d'estat. La vista prèvia ha de ser de lectura i s'ha de substituir pel fil actualitzat. |
| El mòbil perdia el flux mentre el servidor continuava treballant | Si el servidor pot haver rebut la petició, es consulta el fil. La resposta desada, l'error real i el resultat desconegut tenen tractaments diferents. | Talla la connexió just després de rebre el cos del missatge. Comprova que el servidor rep un sol enviament. |
| S'encallava l'espera d'un servidor de desenvolupament | Si anuncia que escolta i queda en silenci tres segons, es torna el control al model per provar el servei. Es respecta un senyal explícit d'espera. | Verifica que una compilació sense aquest anunci continua esperant. L'anunci no acredita que el servei funcioni. |
| El model repetia accions bloquejades o interrompia cerques útils | Es limiten els passos sense avenç i es distingeixen les cerques numerades. Es manté un resultat per crida, incloses les ajornades. | Contrasta una mateixa crida repetida amb la lectura de fitxers numerats, la paginació i el seguiment d'un procés actiu. |
| Un permís tornava a aparèixer després d'aprovar-ne un segon | El lot conserva cada resposta, inclosos els rebuigs. La represa comprova la revisió de la targeta, el compte, el fil, la carpeta, els arguments i les regles vigents. | Atura el lot amb dues aprovacions, reinicia el servidor i respon la segona. La primera no s'ha de perdre ni executar-se dues vegades. |

**Redirigeix el torn ara** permet canviar una proposta o interrompre una
espera passiva sense matar el procés. El missatge ordinari entra al pas
segur següent. **Atura** cancel·la el torn corresponent. Una instrucció
nova no desfà els canvis que ja s'han aplicat. Els [encàrrecs](vents-encarrecs.ca.md)
detallen els límits de passos i la recuperació en segon pla.

Quan la resposta en directe acaba amb el mòbil en segon pla, l’app
aprofita l’última pàgina rebuda si coincideixen el compte, el fil i el
missatge. Així pot obrir l’avís local sense una altra descàrrega.
Si toques un avís remot mentre encara es prepara la vista prèvia, l’app
pot aprofitar la consulta en curs. La memòria cau privada admet fins a
vuit pàgines d’1 MiB i deixa de mostrar-les passats quinze minuts.

La pantalla **Feina** separa els encàrrecs que esperen una decisió i
els que s’han aturat per repetició o per límit de passos. Obre el fil
de l’encàrrec per revisar què s’ha fet i decidir com continuar.

## Qui pren cada decisió

| Situació | Comportament previst |
|---|---|
| Lectures autoritzades, cerca i consulta de l'estat | Pot avançar. A les exploracions les ordres d'intèrpret es limiten a consultes de lectura reconegudes. |
| Edicions, comprovacions i ordres ordinàries del projecte | Depèn del nivell de permís. Una prohibició explícita continua vigent. |
| Instal·lació al sistema, baixada de binaris detectada, descart de canvis, esborrat extern, control de serveis, captura de tota la pantalla o obertura d'un túnel | Cal confirmar l'operació. Aprovar una ordre no cobreix una altra baixada del mateix domini. |
| Acció d'un compte connectat, eina MCP sense registre de només lectura, publicació de canvis amb Git o obertura d'una petició de canvis | Es confirma l'acció concreta. Quan correspon, la targeta identifica el compte, el destinatari i el contingut. |
| Navegador | Els permisos de lloc són per sessió i perfil. Es torna a comprovar el destí abans d'actuar. Els efectes sensibles detectats es confirmen per separat. |
| Contrasenya, targeta o codi d'un sol ús al navegador, canvi de contrasenya o transferència reconeguts | El pas el fa la persona. Desar una credencial al formulari segur tampoc dona permís permanent per usar-la en ordres. |
| Treball en segon pla, delegació i regles personals | Si cal una decisió personal, el torn espera, s'aparca o rebutja l'acció quan no pot preguntar. Un revisor ambigu no atorga permisos. Si no es pot verificar una prohibició aplicable, l'acció queda bloquejada. |
| Compartició de fitxers | `send_file` crea un enllaç públic. Els plans i les consultes no publiquen. Pregunta demana confirmació. Actua conserva el lliurament des de les carpetes autoritzades. Es bloquegen els fitxers reconeguts com a secrets. |

## Referència i límits

La distinció entre feina ordinària, aprovacions concretes i passos
personals segueix els criteris descrits per OpenAI a la
[guia de seguretat de Dots](https://openai.com/index/how-we-build-safety-security-and-privacy-into-dots/).
La [guia de permisos de Dots](https://help.openai.com/en/articles/20001529-dots-privacy-security-and-safety-faqs)
també descriu autoritzacions anticipades per a accions delimitades.
Gregal manté la confirmació individual per a les operacions sensibles
dels connectors. No pressuposem equivalència amb Dots.

La classificació d'ordres, de camps web i d'etiquetes de botons té límits.
Un script de projecte pot tenir efectes que el nom de l'ordre no revela.
Les comprovacions de Gregal no aïllen el sistema operatiu ni la xarxa.
Les carpetes d'entrega i les actualitzacions de llocs ja públics mereixen
especial atenció si s'hi treballa amb dades privades.

## Validació i seguiment

- Al servidor, compara `first_progress_ms` amb `first_token_ms` i `total_ms`.
  Revisa també els passos, el temps del model, el de cada eina i el motiu
  dels finals parcials. Separa els torns aturats, pendents, traspassats a
  segon pla, descartats i fallats realment.
- Les proves de transport, decisions i persistència simulen talls de
  connexió, errors de disc, reinicis i respostes duplicades. Les del navegador
  fan servir un perfil temporal i un lloc de prova local.
- A Android, `NoticeDeliveryDeviceTest` comprova l'obertura d'una notificació
  del sistema abans que el servidor respongui. `StreamingSmoothDeviceTest`
  comprova el desplaçament mentre arriba text. La prova d'emulador no mesura
  el lliurament de Firebase ni les restriccions de bateria d'un mòbil físic.
- Per mesurar la millora real cal comparar torns del mateix tipus i model
  amb el client i el servidor actualitzats. Les proves locals per si soles
  no permeten atribuir una reducció de latència o d'errors en producció.
