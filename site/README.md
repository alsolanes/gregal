# La web de Gregal

Una pàgina estàtica, sense dependències ni pas de compilació: `index.html`, `site.css` i `site.js`. Els textos són en català al document i en anglès als atributs `data-en`.

Per veure-la en local:

```sh
python -m http.server 8319 --bind 127.0.0.1 --directory site
```

Per publicar-la, activa GitHub Pages amb «GitHub Actions» com a origen i executa a mà el workflow **Site**. La carpeta es pot servir tal qual des de qualsevol altre allotjament.

Les fonts (IBM Plex, llicència OFL a `fonts/OFL.txt`), la marca i les cares dels vents són les mateixes de l'app. El que diu la pàgina ha de ser cert: quan canviï una funció, canvia-hi el text.
