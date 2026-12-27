# Coneixement dels vents

## Crear l’Ada des d’un perfil propi

1. Obre **Vents → Importa un agent**, al costat de **Crea un vent**, al web, a l’escriptori o a Android. També hi ha l’accés de Biblioteca al web. A Android tria la carpeta del perfil amb el selector del dispositiu.
2. Tria l’agent d’Hermes de la llista de perfils detectats. No cal triar carpetes. El web i Android consulten el servidor connectat. Amb **Torna a buscar** actualitzes la llista. **Altres opcions** permet obrir manualment una carpeta del dispositiu si l’agent és en una altra màquina.
3. Cerca i desplega els fitxers per llegir-los. Revisa si contenen dades personals, claus, instruccions inadequades o dependències d’eines que Gregal no té. Les skills pròpies i apreses del perfil d’Hermes es premarquen per crear un vent. Deixa marcades només les que vulguis. En triar una carpeta, fins aquí la lectura es fa al navegador.
4. Escull **Un vent nou**, escriu **Ada** i prem **Revisa la importació**. En aquest pas les instruccions seleccionades s’envien al servidor de Gregal per comparar-les amb el catàleg. També pots triar vents concrets o compartir les skills amb tots els teus vents i Codi.
5. Comprova el destí i el recompte. **Importa** crea les còpies noves. Si hi ha noms coincidents, Gregal conserva el que ja tenies i indica quines versions difereixen. Pots tornar a obrir el perfil per detectar novetats.

La importació visual copia el nom, la descripció i el cos de cada `SKILL.md`. Si el perfil del servidor conté un fitxer SOUL.md de fins a 16 KiB, també pots revisar i editar les instruccions de personalitat abans de marcar que les vols copiar al vent nou. No se sincronitzen fitxers adjunts, credencials, records ni converses. Si el text inclou secrets, també es copiaran. L’Ada és un vent nou. Personalitza’n el perfil a El meu equip. Per copiar carpetes de skills d’Hermes amb recursos locals, consulta primer `gregal skills import --dry-run`. Aquesta ordre opera sobre les skills generals de la instal·lació.

## Com es consulta el coneixement

L’índex té 4.000 caràcters per defecte. El servidor admet `GREGAL_SKILL_INDEX_CHARS` entre 512 i 32.000. És una aproximació al cost de context, que varia segons el model. La cerca `skill(action="search", name="termes")` revisa noms, descripcions i contingut de skills habilitades i mostra fins a vuit coincidències. El vent pot demanar el cos amb `skill(name="nom")`. Les fitxes del producte es recuperen per vocabulari del torn actual.

## Revisió

Al perfil del vent, obre **Bibliotecari → Suggeriments de skills**. La revisió compara textos normalitzats, busca peticions repetides i assenyala preguntes que mencionen Gregal i no coincideixen amb cap fitxa. Examina com a màxim 80 peticions breus del fil actual. Les coincidències són pistes que cal revisar. Per consolidar dues fitxes, edita la que vols conservar abans d’arxivar l’altra.

## Avisos de perfils del servidor

En obrir l’inici de Vents, Gregal mostra una proposta per a un perfil amb fitxers SKILL.md. Pots crear un vent nou, afegir skills a vents existents o descartar l’avís. Si el descartes o importes des de la proposta, només tornarà a aparèixer quan canviïn els fitxers detectats. Es comparen els noms, la mida i la data de modificació. El recompte inicial pot incloure fitxers arxivats o no vàlids que es filtren en obrir el perfil. L’avís és dins l’aplicació.

Gregal detecta Hermes a HERMES_HOME, ~/.hermes i les ubicacions hermes de LOCALAPPDATA i APPDATA a Windows, tant per al perfil principal com per als agents de profiles/. En un servidor personal també hi accedeix el client autenticat amb el token del propietari. En comptes amb nom es comproven les ubicacions autoritzades, incloses .hermes i hermes dins del directori personal i de les arrels permeses. Un perfil amb SOUL.md es pot importar sense skills si es marca explícitament la còpia de la personalitat. Si un perfil queda fora d’aquestes ubicacions, l’administrador pot establir la variable d’entorn `GREGAL_AGENT_PROFILES` abans d’iniciar el servidor. El valor és un objecte JSON amb el nom exacte del compte i les arrels absolutes dels perfils autoritzats. Exemple fictici per a un servidor Windows:

```json
{"carla":{"Hermes · Ada":"C:/Agents/Hermes/profiles/ada"}}
```

L’arrel ha de contenir una carpeta de skills o un SOUL.md. L’assignació concedeix al compte accés de lectura als SKILL.md del perfil i a SOUL.md si existeix. No la configuris per a perfils que no pertanyin a la persona. No s’associa cap compte només perquè coincideixi el nom.

## Crear i mantenir skills

Al perfil del vent, obre **Bibliotecari → Crea una skill**. Explica el procediment i prem **Genera**. La petició s’envia al model configurat. Revisa el nom, el criteri d’ús i les instruccions abans de desar-les. Al web també pots convertir una petició repetida de **Suggeriments de skills** en un esborrany.

Per adaptar una skill existent, tria **Millora la skill** en una fitxa sense fixar. El model rep la petició de canvi i la fitxa actual, fins a 16.000 bytes. En desar la revisió es conserva la versió anterior a l’arxiu durant 30 dies. Si una altra persona o sessió l’ha modificada, torna a obrir la fitxa abans de desar.

Després d’una tasca complexa al xat directe del web o Android pot aparèixer «Converteix-ho en una skill». El vent té en compte la varietat d’eines i els errors resolts en un mínim de cinc passos. No ho proposa en mode autònom ni en torns parcials, represos o derivats a segon pla. «Ara no» descarta la proposta. Revisa la petició, els noms de les eines i la resposta resumida abans de generar l’esborrany. Treu-ne qualsevol dada privada. La skill només es desa per a aquest vent quan ho confirmes.

## Aprenentatge del vent

Al perfil de cada vent, obre Bibliotecari → Aprenentatge al web o a Android. Els esborranys automàtics estan desactivats d’entrada. Si els actives, després d’un torn complex del xat directe el vent pot enviar al model fragments filtrats de la petició i la resposta i els noms de les eines. Una segona consulta revisa el procediment. Els filtres poden deixar passar dades privades. Evita aquesta opció en converses sensibles. Com a màxim s’intenta un esborrany per hora i vent. Se’n conserven cinc fins a 30 dies. Revisa, edita i desa o descarta cadascun. El vent no pot usar-los abans que els desis. Desactivar l’opció atura noves propostes i impedeix desar les que estan en curs.

A cada skill del Bibliotecari, «Valora o comparteix» permet indicar si ha funcionat o copiar-la a un altre vent del mateix compte. Cal confirmar la còpia completa. Revisa si conté informació privada. La còpia conserva les instruccions i és independent. No sobreescriu noms existents, ni transfereix converses, valoracions o memòria.

La cerca de skills del vent retorna fins a tres coincidències per text i qualitat. Si hi ha un proveïdor de vectors configurat pots activar la cerca semàntica per vent. Envia la consulta i noms i descripcions filtrats de fins a 256 skills pròpies al proveïdor. La cerca textual continua si falla.

A «Revisa les skills» o de matinada, el Bibliotecari resumeix les darreres 24 hores a partir de les 80 activitats més recents. Assenyala còpies, temes per reforçar i fitxes que cal verificar. «Consolida» arxiva una còpia si en queda una altra amb instruccions idèntiques. Les versions anteriors es poden recuperar durant 30 dies. Les mètriques d’una versió compten les consultes al xat directe, les proves automàtiques posteriors, les valoracions i les edicions. L’èxit d’una prova del torn no garanteix que la skill sigui correcta.
