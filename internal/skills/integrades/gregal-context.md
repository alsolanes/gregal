---
name: gregal-context
description: prompt del xat|eines sota demanda|chat prompt|context window|compactació|context compactat|eines d'Office|estalviar context|Office tools|hidden|deepseek
---
La finestra de context surt del `context_window` del rol si n’hi ha; posa’l a 0 perquè surti del model que has triat. Si tries DeepSeek V4.1 Flash, el catàleg li dona 1.000.000 de tokens; un `context_window: 122880` antic d’un altre model tancava la finestra i feia compactar abans del compte. El selector de model és al compositor i a Configuració → Models; en canviar de model comprova la finestra del rol.

Quan la conversa supera el 75% del pressupost del prompt, Gregal compacta automàticament: desa un resum al davant i conserva només una cua recent que hi càpiga amb marge per sota del llindar, de manera que no es torna a compactar a cada eina. El missatge «Context compactat automàticament» és una nota del torn, no un error. Si surt repetit cada pas, comprova el model triat i la finestra; un servidor local pot reduir la finestra a la que tingui configurada en engegar-se.

Consultar-ho no demana permisos ni eines d’escriptura. El límit real de sortida depèn del model i de `max_tokens`; la compactació conserva el resum i les lectures recents emmascarades es poden recuperar tornant a cridar l’eina. Un model local amb menys context o una finestra forçada al config del rol poden fer compactar abans del que indica la fitxa del model.

Les eines de documents (Office, PDF, notebook i documents vius) només s'ensenyen al model quan la conversa en parla: en una tasca de codi normal no s'envien els seus esquemes i el context és molt més curt. Si demanes un Word, un PowerPoint, un Excel, un PDF o un notebook, s'activen automàticament. Les descripcions de les eines i les regles del prompt també són més curtes, sense canviar la verificació visual ni la seguretat.

Als xats normals de Vents es carreguen primer les eines habituals. Per a la resta, utilitza load_tool amb els noms o una consulta i després crida l’eina. Això manté els permisos i les confirmacions. Les guies de documents i de fitxes s’afegeixen segons la conversa. Els encàrrecs, les revisions i les rutines conserven les seves instruccions. El perfil full del rol manté el menú habitual. El context pot créixer amb l’historial, els adjunts, la memòria i les eines carregades.

Amb HY 4.1 Flash i raonament automàtic, el primer pas d’una operació mecànica curta pot anar sense raonament addicional. La tria explícita del model i del nivell de raonament té prioritat.
