# Verificació del Qwen local

Gregal aplica una instrucció curta a Qwen 3.8 i 4 locals en els torns de Codi i Vents. Elimina còpies idèntiques de resultats llargs només a la petició. Conserva íntegra la primera còpia dins de cada torn. Les repeticions apunten al resultat anterior i mantenen els identificadors. El control de proves i enllaços utilitza sempre l’historial original.

El control final pot afegir un avís a certes afirmacions sobre proves, fitxers i enllaços. Compara els enllaços amb els resultats web del torn sense visitar-los. Comprova l’existència de fitxers dins el projecte. Aquestes comprovacions són parcials i no validen el contingut de les fonts. La cerca continua subjecta a les eines i els permisos del torn.

## Raonament adaptatiu

En mode automàtic, Gregal tria l’esforç segons la petició i el resultat de les últimes eines. Les salutacions curtes i les síntesis poden prescindir de raonament. Les consultes breus reben un nivell baix, les de programació un nivell mitjà i els errors un nivell alt. Les tasques d’arquitectura poden usar `xhigh` a Halogen. La detecció és heurística. Una tria explícita té prioritat. Els models locals amb identificador `halogen-qwen` també fan servir aquest perfil quan el rol no especifica cap nivell.

## Revisió opcional

Per defecte el control no envia res a cap revisor. La variable d’entorn GREGAL_GROUNDING_REVIEWER activa la segona opinió si coincideix exactament amb proveïdor/model del rol reviewer. Quan hi ha avisos, es pot enviar el text complet de la resposta de fins a 4.000 bytes i els avisos a aquest proveïdor. La resposta pot contenir dades privades. El límit de temps és de vuit segons. El revisor no pot autoritzar accions ni eliminar avisos.

## Prova sintètica local amb PowerShell

Indica l'adreça del teu servidor i comprova el model anunciat abans de començar. Les proves següents no necessiten credencials a Halogen.

```powershell
$env:GREGAL_QUALITY_URL = "http://127.0.0.1:8731/v1"
(Invoke-RestMethod "$env:GREGAL_QUALITY_URL/models").data.id
$env:GREGAL_QUALITY_MODEL = "halogen-qwen3.8-flash-next"
foreach ($baseline in '1','0','0','1') {
    $env:GREGAL_QUALITY_BASELINE = $baseline
    go test -tags live -count=1 -v ./internal/agent -run '^TestGroundingLive$'
}
Remove-Item Env:GREGAL_QUALITY_BASELINE
go test -tags live -count=1 -v ./internal/agent -run '^TestOutputQualityLive$'
```

El valor 1 omet la instrucció nova a TestGroundingLive. Cada ronda descarta una petició inicial i registra 24 respostes. La prova registra els errors en lloc de fallar per variacions de mostreig. Cal revisar les respostes literals, especialment les abstencions. Una resposta «cap» afirma una absència i compta com a error quan el registre no permet saber-ho. Compara les medianes i les cues de latència amb el mateix model, servidor i nivell de raonament.


Per comparar el mode adaptatiu amb la configuració del servidor, mantén la mateixa instrucció de verificació i executa la prova anterior amb `GREGAL_QUALITY_EFFORT=auto` i després `GREGAL_QUALITY_EFFORT=server`. Tots dos perfils disposen de 4.096 tokens. Sense aquesta variable es conserva la prova curta sense raonament de 96 tokens.
