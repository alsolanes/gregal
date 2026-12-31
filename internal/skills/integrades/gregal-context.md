---
name: gregal-context
description: finestra de context|context window|context del model|compactació|compaction|context compactat|1M de context|1M context|deepseek
---
La finestra de context surt del `context_window` del rol si n’hi ha; posa’l a 0 perquè surti del model que has triat. Si tries DeepSeek V4.1 Flash, el catàleg li dona 1.000.000 de tokens; un `context_window: 122880` antic d’un altre model tancava la finestra i feia compactar abans del compte. El selector de model és al compositor i a Configuració → Models; en canviar de model comprova la finestra del rol.

Quan la conversa supera el 75% del pressupost del prompt, Gregal compacta automàticament: desa un resum al davant i conserva només una cua recent que hi càpiga amb marge per sota del llindar, de manera que no es torna a compactar a cada eina. El missatge «Context compactat automàticament» és una nota del torn, no un error. Si surt repetit cada pas, comprova el model triat i la finestra; un servidor local pot reduir la finestra a la que tingui configurada en engegar-se.

Consultar-ho no demana permisos ni eines d’escriptura. El límit real de sortida depèn del model i de `max_tokens`; la compactació conserva el resum i les lectures recents emmascarades es poden recuperar tornant a cridar l’eina. Un model local amb menys context o una finestra forçada al config del rol poden fer compactar abans del que indica la fitxa del model.
