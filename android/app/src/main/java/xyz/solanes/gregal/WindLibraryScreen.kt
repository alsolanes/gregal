package xyz.solanes.gregal

import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.itemsIndexed
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.toggleable
import androidx.compose.ui.semantics.Role
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import androidx.compose.material3.*
import androidx.compose.ui.graphics.Color
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.window.DialogProperties
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext

internal fun libraryDate(value: String, lang: String): String = runCatching {
    java.time.Instant.parse(value).atZone(java.time.ZoneId.systemDefault()).format(
        java.time.format.DateTimeFormatter.ofLocalizedDateTime(java.time.format.FormatStyle.MEDIUM, java.time.format.FormatStyle.SHORT)
            .withLocale(java.util.Locale.forLanguageTag(lang)))
}.getOrDefault(value.substringBefore('T'))

/** Authenticated information recovery. No transcript/export/import promises. */
@Composable
internal fun WindLibraryDialog(vm: GregalViewModel, lang: String, onDismiss: () -> Unit) {
    val state by vm.windLibrary.collectAsState()
    val origin by vm.conn.collectAsState()
    val ca = lang != "en"
    // Reset selection, confirmation and private snapshot bodies on EVERY origin generation.
    key(state.generation) {
        var selected by remember { mutableStateOf<GregalApi.WindLibraryItem?>(null) }
        var filter by remember { mutableStateOf("all") }
        var find by remember { mutableStateOf("") }
        var matches by remember { mutableStateOf<Set<String>?>(null) }
        var scan by remember { mutableStateOf<String?>(null) }
        var searchError by remember { mutableStateOf(false) }
        var searchAttempt by remember { mutableIntStateOf(0) }
        val records = state.items.orEmpty()
        LaunchedEffect(origin, scan, records, searchAttempt) {
            matches = null
            searchError = false
            val q = scan ?: return@LaunchedEffect
            try {
                matches = withContext(Dispatchers.IO) { origin.api().libraryMatches(q) }
            } catch (e: CancellationException) {
                throw e
            } catch (_: Exception) {
                if (scan == q) searchError = true
            }
        }
        var assigning by remember { mutableStateOf(false) }
        var target by remember { mutableStateOf<Wind?>(null) }
        var memory by remember { mutableStateOf(false) }
        var knowledge by remember { mutableStateOf(false) }
        var confirm by remember { mutableStateOf(false) }
        var receipt by remember { mutableStateOf<GregalApi.WindLibraryItem?>(null) }
        val list = key(filter, find, matches) { rememberLazyListState() }
        val backToList = {
            selected = null
            assigning = false
            confirm = false
            target = null
            memory = false
            knowledge = false
            if (state.error != null) vm.loadWindLibrary()
        }
        val pending = state.pending != null
        LaunchedEffect(Unit) { vm.loadWindLibrary() }
        val dismiss = { if (!pending) onDismiss() }
        GregalDialog(onDismissRequest = dismiss, properties = DialogProperties(usePlatformDefaultWidth = false)) {
            Surface(color = MaterialTheme.colorScheme.background, shape = MaterialTheme.shapes.large,
                modifier = Modifier.fillMaxWidth().padding(12.dp)) {
                Column(Modifier.fillMaxWidth().fillMaxHeight(.90f).padding(16.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        Text(tr(lang, "app.library.title"), color = Ink, fontWeight = FontWeight.SemiBold,
                            fontSize = GregalSize.large, modifier = Modifier.weight(1f))
                        TextButton(onClick = dismiss, enabled = !pending) { Text(tr(lang, "app.library.close")) }
                    }
                    if (selected == null) {
                        if (records.isNotEmpty()) {
                            OutlinedTextField(find, {
                                if (it.length <= 128) {
                                    find = it
                                    matches = null
                                    scan = null
                                    searchError = false
                                }
                            }, modifier = Modifier.fillMaxWidth(), singleLine = true,
                                placeholder = { Text(if (ca) "Cerca per nom o ofici" else "Search by name or role") })
                            if (find.isNotBlank() && records.any { it.compact }) {
                                when {
                                    searchError -> TextButton(onClick = { searchAttempt++ }) {
                                        Text(tr(lang, "app.library.retry"))
                                    }
                                    scan == null -> TextButton(onClick = { scan = find.trim() }) {
                                        Text(if (ca) "Cerca al contingut" else "Search contents")
                                    }
                                    matches == null -> LinearProgressIndicator(Modifier.fillMaxWidth(), color = Sea)
                                    else -> Text(if (ca) "Inclou memòria i coneixement" else "Includes memory and knowledge", color = Muted, fontSize = GregalSize.small)
                                }
                            }
                        }
                        Row(Modifier.horizontalScroll(rememberScrollState()), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                            val labels = if (ca) listOf("Tot", "Actius", "Arxivats", "Còpies") else listOf("All", "Active", "Archived", "Copies")
                            listOf("all", "active", "archive", "history").forEachIndexed { index, f ->
                                FilterChip(selected = filter == f, onClick = { filter = f }, label = { Text(labels[index]) })
                            }
                        }
                    } else {
                        TextButton(onClick = {
                            if (assigning && !state.requiresReview) { assigning = false; confirm = false }
                            else backToList()
                        }, enabled = !pending) { Text(tr(lang, "app.library.back")) }
                    }
                    if (pending || state.loading) {
                        LinearProgressIndicator(Modifier.fillMaxWidth(), color = Sea)
                        Text(tr(lang, if (pending) "app.library.pending" else "app.library.loading"), color = Muted, fontSize = GregalSize.small)
                    }
                    state.error?.let { error ->
                        Text(error, color = MaterialTheme.colorScheme.error, fontSize = GregalSize.small)
                        if (selected == null) TextButton(onClick = vm::loadWindLibrary, enabled = !pending) {
                            Text(tr(lang, "app.library.retry"))
                        }
                    }
                    if (selected != null && state.requiresReview) {
                        Button(onClick = backToList, enabled = !pending) {
                            Text(if (ca) "Actualitza la llista" else "Refresh list")
                        }
                        return@Column
                    }
                    val item = selected
                    if (item == null) {
                        val rows = remember(records, filter, find, matches) {
                            val term = shelfFold(find)
                            records.filter { record ->
                                val kind = when { record.restorable -> "archive"; record.kind == "active" -> "active"; else -> "history" }
                                (filter == "all" || kind == filter) && (term.isEmpty() || record.id in matches.orEmpty() ||
                                    term in shelfFold(record.wind.name + " " + record.wind.role) ||
                                    !record.compact && term in shelfFold(record.memory + " " + record.knowledge))
                            }
                        }
                        val openRecord: (GregalApi.WindLibraryItem) -> Unit = {
                            receipt = null
                            selected = it
                        }
                        receipt?.let { saved ->
                            LibraryRecord(saved, lang, receipt = true, open = { openRecord(saved) })
                        }
                        LazyColumn(Modifier.weight(1f), state = list, verticalArrangement = Arrangement.spacedBy(8.dp)) {
                            if (find.isBlank()) item {
                                Text(tr(lang, "app.library.about"), color = Muted, fontSize = GregalSize.small)
                            }
                            if (rows.isEmpty() && !state.loading && state.error == null && (scan == null || matches != null)) item {
                                Text(if (find.isBlank()) tr(lang, "app.library.empty") else if (ca) "No hi ha coincidències." else "No matches.",
                                    color = Muted, modifier = Modifier.padding(vertical = 24.dp))
                            }
                            items(rows, key = { it.id }) { record ->
                                LibraryRecord(record, lang, open = { openRecord(record) })
                            }
                        }
                        TextButton(onClick = { receipt = null; vm.loadWindLibrary() }, enabled = !state.loading) { Text(tr(lang, "app.library.refresh")) }
                    } else {
                        if (item.summary) {
                            LibraryDetailLoader(origin, item, lang) { selected = it }
                            return@Column
                        }
                        val identityActive = records.any { it.kind == "active" && it.wind.id == item.wind.id }
                        var skillFilter by remember(item.id) { mutableStateOf("") }
                        val skills = remember(item, skillFilter) {
                            val term = shelfFold(skillFilter)
                            if (term.isEmpty()) item.skills else item.skills.filter {
                                term in shelfFold(it.nom + " " + it.titol + " " + it.descripcio)
                            }
                        }
                        var recipientFilter by remember(item.id) { mutableStateOf("") }
                        val reading = rememberLazyListState()
                        val destinations = rememberLazyListState()
                        LazyColumn(Modifier.weight(1f), state = if (assigning) destinations else reading,
                            verticalArrangement = Arrangement.spacedBy(12.dp)) {
                            item {
                                Text(item.wind.name, color = Ink, fontWeight = FontWeight.SemiBold, fontSize = GregalSize.title)
                                Text(libraryKind(lang, item.kind), color = Muted, fontSize = GregalSize.caption)
                                if (item.wind.role.isNotBlank()) Text(item.wind.role, color = Muted)
                                if (item.kind == "version") Text(tr(lang, "app.library.versionHint"), color = Muted, fontSize = GregalSize.small)
                                else if (item.restorable && identityActive) Text(tr(lang, "app.library.identityActive"), color = Muted, fontSize = GregalSize.small)
                            }
                            if (assigning) {
                                val available = records.filter { it.kind == "active" && it.wind.id != item.wind.id }
                                val targets = available.filter {
                                    shelfFold(recipientFilter) in shelfFold(it.wind.name + " " + it.wind.role)
                                }
                                item {
                                    if (item.memory.isNotBlank()) LibraryOption(tr(lang, "app.library.memoryOption"), memory, pending) {
                                        memory = it; confirm = false
                                    }
                                    if (item.knowledge.isNotBlank() || item.skills.isNotEmpty())
                                        LibraryOption(tr(lang, "app.library.knowledgeOption") + " · " + item.skillCount, knowledge, pending) {
                                            knowledge = it; confirm = false
                                        }
                                }
                                item {
                                    Text(tr(lang, "app.library.target"), color = Ink, fontWeight = FontWeight.SemiBold)
                                    if (available.size > 5) OutlinedTextField(recipientFilter, {
                                        recipientFilter = it.take(128); confirm = false; target = null
                                    }, Modifier.fillMaxWidth(), singleLine = true, enabled = !pending,
                                        placeholder = { Text(if (ca) "Cerca per nom o ofici" else "Search by name or role") })
                                    if (targets.isEmpty()) Text(tr(lang, "app.library.noTargets"), color = Muted)
                                }
                                items(targets, key = { "target-" + it.id }) { t ->
                                    val active = target?.id == t.wind.id
                                    Row(Modifier.fillMaxWidth().heightIn(min = 48.dp)
                                        .selectable(active, !pending, Role.RadioButton) { target = t.wind; confirm = false },
                                        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                                        RadioButton(selected = active, enabled = !pending, onClick = null)
                                        WindFace(size = 32, accent = Color(t.wind.argb), style = t.wind.faceStyle)
                                        Text(t.wind.name, color = Ink)
                                    }
                                }
                            } else {
                                if (item.wind.persona.isNotBlank()) item { LibraryBody(tr(lang, "app.library.persona"), item.wind.persona, lang) }
                                if (item.memory.isNotBlank()) item { LibraryBody(tr(lang, "app.library.memory"), item.memory, lang) }
                                if (item.knowledge.isNotBlank()) item { LibraryBody(tr(lang, "app.library.knowledge"), item.knowledge, lang) }
                                item { Text("Skills · " + item.skills.size, color = Ink, fontWeight = FontWeight.SemiBold) }
                                if (item.skills.size > 5) item {
                                    OutlinedTextField(skillFilter, { skillFilter = it.take(128) }, Modifier.fillMaxWidth(), singleLine = true,
                                        placeholder = { Text(if (ca) "Cerca una skill" else "Find a skill") })
                                }
                                if (skills.isEmpty()) item {
                                    Text(if (skillFilter.isBlank()) tr(lang, "app.library.noContent") else if (ca) "No hi ha coincidències." else "No matches.", color = Muted)
                                }
                                itemsIndexed(skills, key = { index, sk -> "skill-$index-" + sk.nom }) { _, sk ->
                                    LibrarySkill(origin, item, sk, lang)
                                }
                            }
                        }
                        if (confirm) {
                            Text(if (assigning) tr(lang, "app.library.assignConfirm", item.wind.name, target?.name.orEmpty())
                                else tr(lang, "app.library.restoreConfirm", item.wind.name), color = Ink, fontSize = GregalSize.small)
                            Row {
                                TextButton(enabled = !pending, onClick = { confirm = false }) { Text(tr(lang, "app.library.cancel")) }
                                Button(enabled = !pending, onClick = {
                                    val destination = target?.takeIf { assigning }?.id ?: item.wind.id
                                    val done: (Boolean) -> Unit = { ok ->
                                        if (ok) {
                                            receipt = vm.windLibrary.value.items.orEmpty().singleOrNull {
                                                it.kind == "active" && it.wind.id == destination
                                            }
                                            backToList()
                                        }
                                    }
                                    if (assigning) target?.let { vm.assignWindLibrary(item, it, memory, knowledge, done) }
                                    else vm.restoreWindLibrary(item, done)
                                }) { Text(tr(lang, if (state.error == null) "app.library.confirm" else "app.library.retry")) }
                            }
                        } else {
                            if (assigning) {
                                Button(onClick = { confirm = true }, enabled = !pending && target != null && (memory || knowledge)) {
                                    Text(tr(lang, "app.library.confirm"))
                                }
                            } else {
                                if (item.restorable && !identityActive) Button(onClick = { confirm = true }, enabled = !pending) {
                                    Text(tr(lang, "app.library.restore"))
                                }
                                if (item.memory.isNotBlank() || item.knowledge.isNotBlank() || item.skills.isNotEmpty())
                                    OutlinedButton(onClick = { assigning = true; target = null; memory = false; knowledge = false; recipientFilter = "" }, enabled = !pending) {
                                        Text(tr(lang, "app.library.assign"))
                                    }
                            }
                        }
                    }
                }
            }
        }
    }
}

private fun libraryKind(lang: String, kind: String): String = tr(lang,
    "app.library.kind." + kind.takeIf { it in setOf("active", "archived", "recovered", "version") }.orEmpty().ifBlank { "unknown" })

@Composable
private fun LibraryRecord(record: GregalApi.WindLibraryItem, lang: String, receipt: Boolean = false, open: () -> Unit) {
    val wind = record.wind
    val count = record.skillCount
    Surface(onClick = open, color = if (receipt) Sea.copy(alpha = .12f) else SuperficieAlta,
        shape = MaterialTheme.shapes.medium, modifier = Modifier.fillMaxWidth()) {
        Row(Modifier.padding(12.dp), horizontalArrangement = Arrangement.spacedBy(12.dp),
            verticalAlignment = Alignment.CenterVertically) {
            WindFace(size = 40, accent = Color(wind.argb), style = wind.faceStyle)
            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
                if (receipt) Text(tr(lang, "app.library.success"), color = Sea, fontSize = GregalSize.small)
                Text(wind.name, color = Ink, fontWeight = FontWeight.SemiBold)
                val label = when {
                    receipt -> tr(lang, "app.library.inspect")
                    record.kind == "active" && wind.role.isNotBlank() -> wind.role
                    else -> libraryKind(lang, record.kind)
                }
                Text(label + when (count) { 0 -> ""; 1 -> " · 1 skill"; else -> " · $count skills" },
                    color = Muted, fontSize = GregalSize.small, maxLines = 2, overflow = TextOverflow.Ellipsis)
                if (record.created.isNotBlank() && record.kind != "active")
                    Text(libraryDate(record.created, lang), color = Muted, fontSize = GregalSize.caption)
            }
            Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, contentDescription = tr(lang, "app.library.inspect"),
                tint = Muted, modifier = Modifier.size(20.dp))
        }
    }
}

@Composable
private fun LibraryOption(title: String, checked: Boolean, pending: Boolean, change: (Boolean) -> Unit) {
    Row(Modifier.fillMaxWidth().heightIn(min = 48.dp).toggleable(value = checked, enabled = !pending, role = Role.Checkbox, onValueChange = change),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
        Checkbox(checked, enabled = !pending, onCheckedChange = null)
        Text(title, color = Ink)
    }
}

@Composable
private fun LibraryBody(title: String, body: String, lang: String) {
    var expanded by remember(body) { mutableStateOf(false) }
    val short = body.length <= 180 && body.count { it == '\n' } < 6
    val ca = lang != "en"
    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
        Text(title, color = Ink, fontWeight = FontWeight.SemiBold, fontSize = GregalSize.body)
        if (short) SelectionContainer { Text(body, color = Muted, fontSize = GregalSize.small) }
        else {
            Text(body.take(181).dropLastWhile { it.isHighSurrogate() }, color = Muted, fontSize = GregalSize.small,
                maxLines = 3, overflow = TextOverflow.Ellipsis)
            TextButton(onClick = { expanded = true }) { Text(if (ca) "Llegeix-ho tot" else "Read all") }
        }
        if (expanded) ShelfReader(title, body, "", ca) { expanded = false }
    }
}

@Composable
private fun LibraryDetailLoader(origin: Conn, item: GregalApi.WindLibraryItem, lang: String,
                                open: (GregalApi.WindLibraryItem) -> Unit) {
    var failed by remember { mutableStateOf(false) }
    LaunchedEffect(origin, item, failed) {
        if (failed) return@LaunchedEffect
        try {
            open(withContext(Dispatchers.IO) { origin.api().libraryDetail(item) })
        } catch (e: CancellationException) {
            throw e
        } catch (_: Exception) {
            failed = true
        }
    }
    if (failed) {
        Text(tr(lang, "app.library.loadError"), color = MaterialTheme.colorScheme.error)
        TextButton(onClick = { failed = false }) { Text(tr(lang, "app.library.retry")) }
    } else LinearProgressIndicator(Modifier.fillMaxWidth(), color = Sea)
}

@Composable
private fun LibrarySkill(origin: Conn, item: GregalApi.WindLibraryItem, skill: GregalApi.Coneixement, lang: String) {
    var opening by remember(skill) { mutableStateOf(false) }
    var body by remember(skill) { mutableStateOf<String?>(null) }
    var error by remember(skill) { mutableStateOf(false) }
    val title = skill.titol.ifBlank { skill.nom }
    LaunchedEffect(origin, skill, opening) {
        if (!opening) return@LaunchedEffect
        try {
            body = withContext(Dispatchers.IO) { origin.api().librarySkill(item, skill) }
        } catch (e: CancellationException) {
            throw e
        } catch (_: Exception) {
            error = true
        } finally {
            opening = false
        }
    }
    Surface(onClick = { error = false; opening = true }, enabled = !opening, color = SuperficieAlta,
        shape = MaterialTheme.shapes.medium, modifier = Modifier.fillMaxWidth()) {
        Column(Modifier.padding(14.dp), verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text(title, color = Ink, fontWeight = FontWeight.SemiBold)
            if (skill.descripcio.isNotEmpty()) Text(skill.descripcio, color = Muted,
                fontSize = GregalSize.small, maxLines = 2, overflow = TextOverflow.Ellipsis)
            if (opening) LinearProgressIndicator(Modifier.fillMaxWidth(), color = Sea)
            if (error) Text(tr(lang, "app.library.changed"), color = MaterialTheme.colorScheme.error)
        }
    }
    body?.let { ShelfReader(title, it, "", lang != "en") { body = null } }
}
