# Peluixos dels Vents a Android

Des de l’arrel, amb Blender 5.3 i FFmpeg al PATH, genera vuit fotogrames
per personatge i empaqueta els recursos locals de Compose.

```powershell
blender -b --python-exit-code 1 -P tools/characters/studio.py -- --out output/cast --frames 8 --samples 12 --size 256
./tools/characters/studio_pack.ps1
```

Per revisar un sol personatge afegeix `--only marinada` al final de la
primera ordre. El segon pas necessita els vuit personatges complets.

Cada Vent té un WebP estàtic de 256 px i un full de 4 × 2 fotogrames.
La mida de fotograma es calcula a partir de l’amplada del full.
StudioWind.kt només carrega el full quan hi ha moviment habilitat i
l’avatar mesura almenys 64 dp. Les fotos personals tenen prioritat.
El tema pelut conserva els avatars anteriors per als noms personalitzats.
