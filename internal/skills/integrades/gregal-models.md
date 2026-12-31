---
name: gregal-models
description: nom del model|nom dels models|model name|camp name|name field|hy4.1 flash|selector de model|model picker|noms dels models
---
Al selector de model del xat, de Vents i de Configuració, el nom visible surt del camp `name` que el proveïdor retorna a `GET /models` (per exemple `Hy4.1 Flash` per a l’id `hy4-flash`). Si aquell camp no hi és, es fa servir el nom del catàleg models.dev i, si tampoc no hi és, se’n deriva un de l’id. La cerca del selector troba el model tant pel seu nom com per l’id.

El camp `name` mana sobre el catàleg: un model nou que models.dev encara no coneix igualment surt amb el nom que declara el proveïdor. El nom no canvia l’id intern amb què es desa la tria ni demana cap permís; si un proveïdor no respon, els seus models surten com a no disponibles.
