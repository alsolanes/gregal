# Gregal Sans Cala

La família de la interfície parteix dels traços de Gregal Brisa introduïts a android/brisa.py. El generador dibuixa els glifs a partir de trajectòries vectorials, sense llegir fitxers de fonts externes. La e té un travesser ascendent, la i i la j tenen punts en forma de gota i la l té un peu corbat per distingir-la de la I. Els quatre pesos són Regular, Medium, SemiBold i Bold.

Des de l’arrel del repositori, amb Python en un entorn virtual, executa

    python -m pip install -r tools/gregal-sans/requirements.txt
    python tools/gregal-sans/cala.py output/cala --desktop
    node --test desktop/typography.test.js

Sense --desktop només es desen els TTF i WOFF2 al directori de sortida. Amb --desktop es regeneren també les còpies de les fonts WOFF2 per a les finestres locals d’Electron i per a la interfície servida pel backend.

Per actualitzar les fonts d’Android, afegeix `--android` a la comanda de generació. El web i l’escriptori comparteixen els WOFF2. Les pàgines aïllades de vinculació inclouen directament els pesos 400 i 700.
