---
name: gregal-cos-json
description: avís JSON|JSON warning|segon valor JSON|second JSON value|cos de la petició|request body|diagnòstic Go|Go diagnostic
---
## Comprovar el cos JSON d’una petició

A Gregal Codi pots demanar que revisi si un endpoint en Go rebutja un segon valor JSON. Amb els diagnòstics complets, quan afegeixes una lectura simple amb `encoding/json` des de `http.Request.Body`, les eines write, edit i patch poden indicar la línia i explicar què falta comprovar. Es manté el permís d’escriptura de l’eina. L’avís es calcula localment durant l’anàlisi del fitxer, sense enviar peticions al servei.

Si el contracte requereix un únic document, comprova que després del primer valor només hi hagi espais en blanc i s’arribi al final de l’entrada abans d’aplicar canvis. Conserva els protocols que admeten una seqüència de valors. L’avís és orientatiu. Cal provar les entrades correctes i les que l’API ha de rebutjar.

S’omet en mode de sintaxi, en edicions aïllades i en fitxers de més d’1 MiB. L’anàlisi reconeix patrons simples. Pot ometre descodificadors compartits amb altres funcions, bucles, usos indirectes i fragments ambigus. Cap avís equival a una prova superada.

Quan l’encàrrec directe o el document de feina indicat descriu un endpoint JSON, Gregal Codi també pot recordar al model que validi el cos sencer abans de modificar dades. Es té en compte si el text descriu un flux de documents. Aquest recordatori no executa proves ni amplia els permisos de lectura.
