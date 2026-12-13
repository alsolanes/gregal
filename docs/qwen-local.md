# Verificació del Qwen local

Gregal aplica una instrucció curta a Qwen 3.8 i 4 locals en els torns de Codi i Vents. Elimina còpies idèntiques de resultats llargs només a la petició. Conserva l’historial original, els identificadors i el resultat més recent.

El control final pot afegir un avís a certes afirmacions sobre proves, fitxers i enllaços. Compara els enllaços amb els resultats web del torn sense visitar-los. Comprova l’existència de fitxers dins el projecte. Aquestes comprovacions són parcials i no validen el contingut de les fonts. La cerca continua subjecta a les eines i els permisos del torn.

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
