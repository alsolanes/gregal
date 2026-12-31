---
name: gregal-icones-projecte
description: icona del projecte|project icon|icona a la barra lateral|favicon|launcher icon|icona de l'app|icona
---
## Icona del projecte

La barra lateral i el selector de projectes ensenyen la icona real de cada projecte al costat del nom: la de l'app Android o el favicon del web. A Android, la portada de Codi i la llista de xats també la mostren al costat del nom del projecte. Si el projecte no en té cap, surt la carpeta de sempre; no es mou res de lloc i la fila no canvia de mida en carregar la icona.

D'on surt, en aquest ordre: el manifest d'Android (`AndroidManifest.xml` → `android:icon`, cercant les densitats de `res/` i, a les icones adaptatives `anydpi-v26`, el foreground si és un raster); el manifest de la web app (`manifest.json` o `site.webmanifest`, la icona més gran); un `<link rel="icon">`, `apple-touch-icon` o `rel="manifest"` d'un `index.html` en una carpeta convencional (com `internal/web/index.html`; si n'hi ha diverses, guanya la de més mida); o els favicons de sempre (`favicon.png`, `apple-touch-icon.png`, `favicon.ico`) a l'arrel o a `public/`, `static/`, `web/`…

Permisos i límits: la icona es llegeix de només lectura i només dins d'un projecte autoritzat (la carpeta d'ara o una de la llista de recents; un worktree hi va amb el repo mare). Les candidates venen de llistes tancades, els enllaços simbòlics que escapen del projecte s'ignoren, els fitxers de més de 2 MiB i els SVG no serveixen mai i cap referència externa (`https://…`, `data:`) es fa servir: res de peticions fora de l'ordinador. La icona es demana un cop per projecte i es recorda (també si no n'hi ha): repintar la llista no torna a escanejar res. Un foreground vectorial d'Android no es renderitza: en falten els PNG de densitat perquè surti una icona. La icona llegeix el projecte al servidor on corre el backend; amb una carpeta que ja no existeix, no n'hi ha.
