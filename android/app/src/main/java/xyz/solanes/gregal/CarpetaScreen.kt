package xyz.solanes.gregal

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.ArrowUpward
import androidx.compose.material.icons.rounded.CheckCircle
import androidx.compose.material.icons.rounded.ChevronRight
import androidx.compose.material.icons.rounded.ErrorOutline
import androidx.compose.material.icons.rounded.Folder
import androidx.compose.material.icons.rounded.FolderOpen
import androidx.compose.material.icons.rounded.Home
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.rememberTextMeasurer
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.TextUnit
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/**
 * Carpeta de treball: on llegeixen, escriuen i executen ordres els vents.
 *
 * Fins ara la carpeta era la que tenia el servidor en arrencar i des del mòbil
 * no es podia canviar: qui volia treballar en un altre projecte havia d'anar a
 * l'ordinador. Aquí es tria entre els projectes recordats o navegant pel disc,
 * i el servidor valida sempre que la carpeta existeixi i sigui teva.
 *
 * El servidor no deixa canviar-la amb una feina en curs (els camins, els diffs
 * i els permisos pengen d'ella), i això es diu tal com és, sense un error cru.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun CarpetaScreen(vm: GregalViewModel, onMenu: () -> Unit) {
    val idioma by vm.idioma.collectAsState()
    val ws by vm.workspaces.collectAsState()
    val conn by vm.conn.collectAsState()
    var projectQuery by remember(conn) { mutableStateOf("") }
    val en = idioma == "en"
    var parent by remember(conn) { mutableStateOf<String?>(null) }
    val winds by vm.winds.collectAsState()
    val projects = ws?.list.orEmpty()
    val matching = remember(projects, projectQuery) {
        projects.filter { matchesProjectQuery(projectQuery, it.name, it.path) }
    }
    val dirs by vm.carpeta.collectAsState()
    val busy by vm.carpetaBusy.collectAsState()
    val error by vm.carpetaError.collectAsState()
    fun t(k: String, vararg args: Any?) = tr(idioma, k, *args)

    // En entrar s'actualitza: la carpeta pot haver canviat des de la web o
    // des d'un altre mòbil, i ensenyar-la vella seria pitjor que no ensenyar-la.
    LaunchedEffect(Unit) {
        vm.loadWorkspaces()
        vm.obrirCarpeta(null)
    }

    parent?.let { base ->
        var name by remember(base) { mutableStateOf("") }
        var errorText by remember(base) { mutableStateOf<String?>(null) }
        var expanded by remember { mutableStateOf(false) }
        var chosen by remember(base) { mutableStateOf(winds.firstOrNull { it.id == "gregal" }?.id ?: winds.firstOrNull()?.id) }
        val wind = winds.firstOrNull { it.id == chosen }
        val valid = validProjectFolder(name.trim())
        AlertDialog(
            onDismissRequest = { if (!busy) parent = null },
            title = { Text(if (en) "New project" else "Nou projecte") },
            text = {
                Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                    Text(base, color = Muted, fontSize = 13.sp)
                    OutlinedTextField(name, { name = it; errorText = null }, enabled = !busy, singleLine = true,
                        label = { Text(if (en) "Folder name" else "Nom de la carpeta") },
                        placeholder = { Text("webs/refugi") }, modifier = Modifier.fillMaxWidth().testTag("new-folder-name"),
                        isError = name.isNotBlank() && !valid)
                    Text(if (en) "Use / to create subfolders, for example websites/lodge."
                        else "Fes servir / per crear subcarpetes, per exemple webs/refugi.", fontSize = 13.sp)
                    if (winds.isNotEmpty()) Box {
                        OutlinedButton(onClick = { expanded = true }, enabled = !busy) {
                            Text(wind?.let { (if (en) "New chat with " else "Nou xat amb ") + it.name }
                                ?: if (en) "Folder only" else "Només la carpeta")
                        }
                        DropdownMenu(expanded, { expanded = false }) {
                            DropdownMenuItem(text = { Text(if (en) "Folder only" else "Només la carpeta") },
                                onClick = { chosen = null; expanded = false })
                            winds.forEach { w ->
                                DropdownMenuItem(text = { Text(w.name) }, onClick = { chosen = w.id; expanded = false })
                            }
                        }
                    }
                    errorText?.let { Text(it, color = MaterialTheme.colorScheme.error) }
                }
            },
            confirmButton = {
                Button(enabled = valid && !busy, onClick = {
                    vm.createProjectFolder(base, name.trim(), wind?.id) { message ->
                        if (message == null) parent = null
                        else errorText = when {
                            message.startsWith("HTTP 409") -> if (en) "Already exists. Choose another name." else "Ja existeix. Tria un altre nom."
                            message.startsWith("HTTP 404") -> if (en) "Update the server to create folders." else "Actualitza el servidor per crear carpetes."
                            message.startsWith("HTTP 403") -> if (en) "Cannot create a folder here." else "No pots crear carpetes aquí."
                            else -> message
                        }
                    }
                }) { Text(if (en) "Create and open" else "Crea i obre") }
            },
            dismissButton = { TextButton(enabled = !busy, onClick = { parent = null }) { Text(if (en) "Cancel" else "Cancel·la") } },
        )
    }

    GregalBg {
        Scaffold(
            containerColor = Color.Transparent,
            topBar = { GregalTopBar(t("app.carpeta.title"), idioma, onMenu = onMenu) },
            snackbarHost = { NoticeHost(vm) },
        ) { pad ->
            LazyColumn(
                Modifier.fillMaxSize().padding(pad),
                contentPadding = PaddingValues(start = 16.dp, end = 16.dp, top = 8.dp, bottom = 110.dp),
                verticalArrangement = Arrangement.spacedBy(14.dp),
            ) {
                if (busy) {
                    item { LinearProgressIndicator(Modifier.fillMaxWidth(), color = Sea, trackColor = Line) }
                }

                // --- on es treballa ara ---
                item {
                    val actual = ws?.current.orEmpty()
                    val projecte = ws?.project?.ifBlank { actual.trimEnd('/').substringAfterLast('/') }.orEmpty()
                    GCard(Modifier.fillMaxWidth()) {
                        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(14.dp)) {
                            Box(
                                Modifier.size(44.dp).background(SeaSoft(0.14f), CircleShape),
                                contentAlignment = Alignment.Center,
                            ) { Icon(Icons.Rounded.Folder, null, tint = Sea, modifier = Modifier.size(22.dp).testTag("carpeta-icona")) }
                            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(3.dp)) {
                                Text(
                                    projecte.ifBlank { t("app.carpeta.none") },
                                    color = Ink, fontSize = GregalSize.large, fontWeight = FontWeight.SemiBold,
                                    maxLines = 1, overflow = TextOverflow.Ellipsis,
                                )
                                CamiEnUnaLinia(actual, 12.5.sp)
                            }
                            val branca = ws?.branch.orEmpty()
                            if (branca.isNotBlank()) Etiqueta(branca, Sea)
                        }
                        Spacer(Modifier.height(10.dp))
                        Text(t("app.carpeta.help"), color = Muted, fontSize = GregalSize.caption, lineHeight = 17.sp)
                    }
                }

                // --- error amb reintent ---
                if (!error.isNullOrBlank()) {
                    item {
                        GCard(Modifier.fillMaxWidth()) {
                            Row(verticalAlignment = Alignment.Top, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                                Icon(Icons.Rounded.ErrorOutline, null, tint = Red, modifier = Modifier.size(20.dp))
                                Column(Modifier.weight(1f)) {
                                    Text(missatgeCarpeta(error.orEmpty(), idioma), color = Ink, fontSize = GregalSize.body, lineHeight = 19.sp)
                                    TextButton(onClick = { vm.reintentarCarpeta() }) { Text(t("app.carpeta.retry"), color = Sea) }
                                }
                            }
                        }
                    }
                }

                // --- projectes recordats ---
                item { TitolSeccio(t("app.carpeta.projects")) }
                if (projects.size >= 4 || projectQuery.isNotEmpty()) item {
                    OutlinedTextField(projectQuery, { projectQuery = it }, singleLine = true,
                        placeholder = { Text(if (idioma == "en") "Find a project or folder" else "Cerca un projecte o una carpeta") },
                        shape = RoundedCornerShape(16.dp), modifier = Modifier.fillMaxWidth().testTag("project-search"))
                }
                item {
                    val llista = matching
                    GCard(Modifier.fillMaxWidth(), padding = PaddingValues(vertical = 4.dp)) {
                        if (llista.isEmpty()) {
                            Text(
                                if (projectQuery.isBlank()) t("app.carpeta.noProjects")
                                else if (idioma == "en") "No matching projects" else "Cap projecte coincideix", color = Muted, fontSize = GregalSize.small,
                                modifier = Modifier.padding(horizontal = 16.dp, vertical = 12.dp),
                            )
                        }
                        llista.forEach { p ->
                            val triada = p.path == ws?.current
                            FilaCarpeta(
                                nom = p.name.ifBlank { p.path.trimEnd('/').substringAfterLast('/') },
                                cami = p.path,
                                detall = when {
                                    triada -> t("app.carpeta.inUse")
                                    p.missing -> t("app.carpeta.missing")
                                    else -> null
                                },
                                detallColor = if (p.missing && !triada) Red else Sea,
                                icona = if (triada) Icons.Rounded.CheckCircle else Icons.Rounded.FolderOpen,
                                activa = triada,
                                enabled = !p.missing && !busy,
                            ) { vm.triarCarpeta(p.path) }
                        }
                    }
                }

                // --- navegador ---
                item { TitolSeccio(t("app.carpeta.browse")) }
                item {
                    val d = dirs
                    GCard(Modifier.fillMaxWidth(), padding = PaddingValues(vertical = 4.dp)) {
                        Row(
                            Modifier.fillMaxWidth().padding(start = 16.dp, end = 8.dp, top = 8.dp, bottom = 4.dp),
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Column(Modifier.weight(1f)) {
                                Text(
                                    d?.name?.ifBlank { d.path.substringAfterLast('/') } ?: "…",
                                    color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold,
                                    maxLines = 1, overflow = TextOverflow.Ellipsis,
                                )
                                CamiEnUnaLinia(d?.path.orEmpty(), 11.5.sp)
                            }
                            if (d != null && d.git) Etiqueta(t("app.carpeta.repo"), Onada)
                            IconButton(onClick = { vm.obrirCarpeta(d?.parent) }, enabled = !(d?.parent.isNullOrBlank()) && !busy) {
                                Icon(Icons.Rounded.ArrowUpward, t("app.carpeta.up"), tint = if (d?.parent.isNullOrBlank()) Line else Sea)
                            }
                            if (!d?.home.isNullOrBlank() && d?.home != d?.path) {
                                IconButton(onClick = { vm.obrirCarpeta(d?.home) }, enabled = !busy) {
                                    Icon(Icons.Rounded.Home, t("app.carpeta.home"), tint = Sea)
                                }
                            }
                        }
                        HorizontalDivider(Modifier.padding(horizontal = 16.dp), color = Line)
                        if (d != null && d.path.isNotBlank()) TextButton(
                            onClick = { parent = d.path }, enabled = !busy,
                            modifier = Modifier.padding(horizontal = 8.dp).testTag("new-folder"),
                        ) { Text(if (en) "+ New folder" else "+ Nova carpeta", color = Sea) }
                        d?.dirs.orEmpty().forEach { sub ->
                            FilaCarpeta(
                                nom = sub.name,
                                cami = null,
                                detall = if (sub.git) t("app.carpeta.repo") else null,
                                detallColor = Onada,
                                icona = Icons.Rounded.FolderOpen,
                                activa = false,
                                enabled = !busy,
                            ) { vm.obrirCarpeta(sub.path) }
                        }
                        if (!d?.hidden.isNullOrZero()) {
                            Text(
                                t("app.carpeta.hidden", d?.hidden ?: 0),
                                color = Muted, fontSize = GregalSize.label,
                                modifier = Modifier.padding(horizontal = 16.dp, vertical = 8.dp),
                            )
                        }
                        if (d?.truncated == true) {
                            Text(
                                t("app.carpeta.truncated"), color = Muted, fontSize = GregalSize.label,
                                modifier = Modifier.padding(horizontal = 16.dp, vertical = 8.dp),
                            )
                        }
                    }
                }

                // --- previsualitzar la feina: les webs de la carpeta ---
                item { TitolSeccio(t("app.preview.webs")) }
                item {
                    val prev by vm.webInfo.collectAsState()
                    val prevErr by vm.webError.collectAsState()
                    LaunchedEffect(Unit) { vm.loadPreview() }
                    GCard(Modifier.fillMaxWidth()) {
                        Column(verticalArrangement = Arrangement.spacedBy(10.dp)) {
                            if (prev.webs.isEmpty()) {
                                Text(
                                    if (prevErr.isBlank()) t("app.preview.none") else prevErr,
                                    color = Muted, fontSize = GregalSize.caption, lineHeight = 17.sp,
                                )
                            } else {
                                prev.webs.forEach { w ->
                                    Row(
                                        Modifier.fillMaxWidth(),
                                        verticalAlignment = Alignment.CenterVertically,
                                        horizontalArrangement = Arrangement.spacedBy(10.dp),
                                    ) {
                                        Column(Modifier.weight(1f)) {
                                            Text(webTitle(w.name, w.path), color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.Medium)
                                            Text("${w.path} · ${w.size / 1024} kB", color = Muted, fontSize = GregalSize.label)
                                        }
                                        TextButton(onClick = { vm.openPreview(w.path, w.name) }) {
                                            Text(t("app.preview.open"), color = Sea, fontWeight = FontWeight.SemiBold)
                                        }
                                    }
                                }
                            }
                            // L'índex de la carpeta: útil per veure què hi ha i
                            // obrir fitxers sense tenir-los a la llista.
                            if (prev.base.isNotBlank()) {
                                TextButton(onClick = { vm.openPreview("", t("app.preview.webs")) }) {
                                    Text(t("app.preview.title") + " →", color = Sea, fontSize = GregalSize.small)
                                }
                            }
                        }
                    }
                }

                // --- triar la carpeta que s'està mirant ---
                item {
                    val triada = dirs?.path.orEmpty()
                    val actual = ws?.current.orEmpty()
                    val potTriar = triada.isNotBlank() && triada != actual && !busy
                    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                        Button(
                            onClick = { vm.triarCarpeta(triada) },
                            enabled = potTriar,
                            modifier = Modifier.fillMaxWidth().heightIn(min = 50.dp),
                            shape = RoundedCornerShape(16.dp),
                            colors = ButtonDefaults.buttonColors(containerColor = Sea, contentColor = OnSea),
                        ) {
                            Text(
                                if (triada == actual) t("app.carpeta.alreadyHere") else t("app.carpeta.use"),
                                fontWeight = FontWeight.SemiBold,
                            )
                        }
                        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                            var manual by remember { mutableStateOf("") }
                            OutlinedTextField(
                                value = manual,
                                onValueChange = { manual = it },
                                singleLine = true,
                                label = { Text(t("app.carpeta.typePath"), fontSize = GregalSize.caption) },
                                textStyle = LocalTextStyle.current.copy(fontFamily = FontFamily.Monospace, fontSize = GregalSize.small),
                                modifier = Modifier.weight(1f),
                                shape = RoundedCornerShape(14.dp),
                            )
                            TextButton(
                                onClick = { vm.obrirCarpeta(manual.trim()) },
                                enabled = manual.isNotBlank() && !busy,
                            ) { Text(t("app.carpeta.go"), color = Sea) }
                        }
                    }
                }
            }
        }
    }
}

/** Una fila de carpeta: icona, nom, camí o detall, i fletxa si es pot obrir. */
@Composable
private fun FilaCarpeta(
    nom: String,
    cami: String?,
    detall: String?,
    detallColor: Color,
    icona: androidx.compose.ui.graphics.vector.ImageVector,
    activa: Boolean,
    enabled: Boolean,
    onClick: () -> Unit,
) {
    Row(
        Modifier
            .fillMaxWidth()
            .clickable(enabled = enabled, onClick = onClick)
            .padding(horizontal = 16.dp, vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Icon(icona, null, tint = if (activa) Sea else Muted, modifier = Modifier.size(20.dp))
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Text(
                nom, color = if (enabled) Ink else Muted, fontSize = GregalSize.body,
                fontWeight = if (activa) FontWeight.SemiBold else FontWeight.Normal,
                maxLines = 1, overflow = TextOverflow.Ellipsis,
            )
            if (!cami.isNullOrBlank()) CamiEnUnaLinia(cami, 11.5.sp)
        }
        if (!detall.isNullOrBlank()) Etiqueta(detall, detallColor)
        Icon(Icons.Rounded.ChevronRight, null, tint = Line, modifier = Modifier.size(18.dp))
    }
}

/**
 * Un camí en una sola línia, mossegat pel principi i per un separador: és la cua
 * el que distingeix un projecte d'un altre. En monoespai tots els caràcters fan
 * el mateix, així que l'amplada diu quants n'hi caben.
 */
@Composable
private fun CamiEnUnaLinia(cami: String, mida: TextUnit) {
    val estil = LocalTextStyle.current.merge(TextStyle(fontSize = mida, fontFamily = FontFamily.Monospace))
    val deu = rememberTextMeasurer().measure("0000000000", estil).size.width
    BoxWithConstraints {
        val caben = constraints.maxWidth * 10 / deu.coerceAtLeast(1)
        Text(
            camiCurt(cami, maxim = caben.coerceAtLeast(8)),
            color = Muted, fontSize = mida, fontFamily = FontFamily.Monospace,
            maxLines = 1, softWrap = false, overflow = TextOverflow.StartEllipsis,
        )
    }
}

/** Pastilla petita per a «En ús», «Ja no hi és», la branca o «repo». */
@Composable
private fun Etiqueta(text: String, color: Color) {
    Text(
        text,
        color = color,
        fontSize = GregalSize.label,
        fontWeight = FontWeight.SemiBold,
        maxLines = 1,
        modifier = Modifier
            .background(color.copy(alpha = 0.14f), RoundedCornerShape(8.dp))
            .padding(horizontal = 8.dp, vertical = 3.dp),
    )
}

@Composable
private fun TitolSeccio(text: String) {
    Text(text, color = Muted, fontSize = GregalSize.label, fontWeight = FontWeight.SemiBold)
}

private fun Int?.isNullOrZero(): Boolean = this == null || this == 0

/**
 * El servidor contesta en anglès quan hi ha una feina en curs (el text surt del
 * nucli de l'agent); aquí es diu què cal fer en lloc de deixar-lo cru.
 */
internal fun missatgeCarpeta(error: String, idioma: String): String {
    val cru = error.removePrefix("HTTP 400: ").trim()
    return when {
        cru.contains("stop the current run", ignoreCase = true) -> tr(idioma, "app.carpeta.stopRun")
        cru.contains("no existeix", ignoreCase = true) -> tr(idioma, "app.carpeta.noExists")
        cru.isBlank() -> tr(idioma, "app.carpeta.generic")
        else -> cru
    }
}

internal fun validProjectFolder(path: String): Boolean = path.split('/').all { part ->
    part.isNotBlank() && part == part.trim() && !part.startsWith('.') && !part.startsWith('$') &&
        !part.endsWith('.') && part != "node_modules" && part != "__pycache__" &&
        part.none { it.isISOControl() || it in "\\:*?\"<>|" }
}

/** Un «index.html» es diu com la seva carpeta: tres files iguals no diuen res. */
internal fun webTitle(name: String, path: String): String =
    if (!name.startsWith("index.")) name else path.replace('\\', '/').substringBeforeLast('/', "").substringAfterLast('/').ifBlank { name }
