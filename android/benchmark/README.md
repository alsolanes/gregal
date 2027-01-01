# Rendiment de Gregal Vents

## Paquets de la mateixa app

Des d’`android/`, fes servir l’embolcall Gradle del projecte. A Windows substitueix `./gradlew` per `.\gradlew.bat`.

- `./gradlew -Pgregal.plotsPreview -Pgregal.abi=arm64-v8a :app:assembleRelease` crea l’edició completa per a ARM64.
- `./gradlew -Pgregal.plotsPreview -Pgregal.client :app:assembleRelease` crea Gregal sense el motor, amb el mateix identificador i OTA. Per actualitzar una instal·lació amb motor utilitza el paquet complet.
- `-Pgregal.skipBackend` només omet una tasca i pot reutilitzar biblioteques generades anteriorment. Per distribuir el client fes servir sempre `-Pgregal.client`.

Compara només APK de producció amb R8. Comprova amb APK Analyzer que el client no inclou cap `libgregal.so`. Per mesurar el pes de descàrrega real, evita reutilitzar un APK incremental.

## Perfils i mesures

Es necessita un dispositiu de proves sense dades personals. El perfil es pot generar sense root a partir d’Android 13. Mesura els temps en un dispositiu físic amb la mateixa versió d’Android, temperatura i càrrega. La pantalla de prova és un fil de 120 missatges locals que utilitza les bombolles i el compositor reals. No mesura la latència de xarxa, el servidor ni la inferència.

```sh
./gradlew -Pgregal.plotsPreview -Pgregal.client -Pgregal.perf :app:installRelease :benchmark:installRelease
adb shell am instrument -w -e class xyz.solanes.gregal.measure.ProfileTest xyz.solanes.gregal.measure/androidx.test.runner.AndroidJUnitRunner
adb shell am instrument -w -e class xyz.solanes.gregal.measure.PerfTest xyz.solanes.gregal.measure/androidx.test.runner.AndroidJUnitRunner
```

Amb `-Pgregal.perf` la compilació release de proves té el sufix `.perf`, permet el perfilat i conserva els noms originals dels mètodes. No la distribueixis. La pantalla de prova i el permís de perfilat només formen part d’aquesta compilació.

Recupera amb `adb pull` el fitxer de perfil indicat per ProfileTest. Conserva les regles de Gregal, exclou ChatPerfActivity i les classes auxiliars de la prova. Desa-les a `app/src/main/baseline-prof.txt`. Torna a compilar les dues edicions sense `-Pgregal.perf` perquè R8 adapti les regles al DEX final. Verifica la presència de `assets/dexopt/baseline.prof` i `baseline.profm` dins de cada APK.

PerfTest mesura l’arrencada en fred i el desplaçament del fil amb CompilationMode.None. Aquest mode mesura el cost sense precompilació. Per mesurar l’efecte del perfil, repeteix les proves amb CompilationMode.Partial i el perfil empaquetat. No extrapolïs els temps d’un emulador a un telèfon.
