---
name: gregal-context
description: prompt del xat|eines sota demanda|chat prompt|context window|compactació|context compactat|eines d'Office|estalviar context|Office tools|deepseek|cache hit
---
Al compositor o a Configuració → Models, revisa `context_window` del rol. Amb 0 s’utilitza la finestra del model. DeepSeek V4.1 Flash té 1.000.000 de tokens al catàleg, però un valor antic de 122880 o el límit d’un servidor local poden reduir la finestra. La sortida depèn del model i de `max_tokens`.

En superar el 75% del pressupost del prompt, «Context compactat automàticament» indica que Gregal conserva un resum i els missatges recents amb marge. Si passa a cada pas, revisa la finestra. Pots repetir una lectura per recuperar el contingut emmascarat. Consultar la configuració no requereix escriptura.

Als xats normals de Vents les instruccions i les eines habituals van primer perquè el proveïdor pugui reutilitzar el prefix (cache hit). L’historial, els adjunts i les eines poden augmentar el context. La memòria cau depèn del proveïdor. La data i l’idioma corresponen a cada torn.

Per a les altres eines, utilitza load_tool amb els noms o una consulta i després crida l’eina. Les eines de documents només s'ensenyen quan la conversa ho demana (Word, PowerPoint, Excel, PDF, notebook o documents vius). Es mantenen la verificació visual, els permisos i les confirmacions. Les guies de fitxes depenen de la conversa. Els encàrrecs, les revisions i les rutines conserven les seves instruccions. El perfil full manté el menú habitual.

Amb HY 4.1 Flash en automàtic, una operació mecànica curta al primer torn del xat pot anar sense raonament addicional. La tria explícita del model i del nivell de raonament té prioritat.
