package xyz.solanes.gregal

import androidx.activity.compose.BackHandler
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.text.selection.SelectionContainer
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.Check
import androidx.compose.material.icons.rounded.ContentCopy
import androidx.compose.material.icons.rounded.ExpandLess
import androidx.compose.material.icons.rounded.ExpandMore
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalClipboardManager
import androidx.compose.ui.text.AnnotatedString
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.json.JSONObject

internal fun persistentLabel(key: String, en: Boolean): String = when (key) {
    "draft" -> if (en) "Writing" else "Redacció"
    "inspect" -> if (en) "Inspect" else "Inspecció"
    "code" -> if (en) "Code" else "Codi"
    "queued" -> if (en) "Queued" else "A la cua"
    "approval" -> if (en) "Needs approval" else "Cal permís"
    "review" -> if (en) "Reviewing" else "En revisió"
    "summarize" -> if (en) "Shortening the answer" else "Resumint la resposta"
    "running", "work" -> if (en) "In progress" else "En marxa"
    "stopping" -> if (en) "Stopping…" else "Aturant…"
    "stopped" -> if (en) "Stopped" else "Aturada"
    "done" -> if (en) "Ready" else "A punt"
    "paused" -> if (en) "Paused" else "En pausa"
    "limit" -> if (en) "Limit reached" else "Límit assolit"
    "stalled" -> if (en) "No further progress" else "Sense avenços"
    "blocked", "BLOCKED" -> if (en) "Needs attention" else "Cal intervenir"
    "error" -> if (en) "Interrupted" else "Interrompuda"
    "MET" -> if (en) "Met" else "Assolit"
    "OPEN", "CONTINUE" -> if (en) "Pending" else "Pendent"
    else -> key
}

internal fun persistentStatus(status: String, phase: String, en: Boolean) =
    persistentLabel(if (status == "running" && phase.isNotBlank()) phase else status, en)

internal fun persistentSteps(steps: Int, en: Boolean): String =
    if (en) (if (steps == 1) "1 step" else "$steps steps") else if (steps == 1) "1 pas" else "$steps passos"

// step restarts in each round. result.steps is the cumulative count saved
// at the last checkpoint, which may be from before a pause or reconnect.
internal fun persistentProgress(active: Boolean, step: Int, total: Int, en: Boolean): String? = when {
    active && step > 0 -> if (en) "Step $step" else "Pas $step"
    !active && total > 0 -> persistentSteps(total, en)
    else -> null
}

/** Keep the same line occupied while the worker starts, reads or reviews.
 * A phase change shouldn't move the pause button out from under a finger. */
internal fun persistentActivityLabel(lang: String, phase: String, scope: String, last: PersistentAction?): String {
    val en = lang == "en"
    return when {
        last?.kind == "retry" -> (if (en) "Retry " else "Nou intent ") + "${last.attempt} / ${last.total}"
        phase == "review" || last?.kind == "review" ->
            if (en) "Checking the result against the criteria" else "Contrasta el resultat amb els criteris"
        phase == "summarize" || last?.kind == "summarize" ->
            if (en) "Using this round’s evidence" else "Amb les proves d’aquesta ronda"
        last == null || last.kind == "work" || last.kind.isBlank() ->
            when (scope) {
                "inspect" -> if (en) "Read-only inspection" else "Inspecció de només lectura"
                "draft" -> if (en) "Writing without access to files" else "Redacció sense accés a fitxers"
                else -> if (en) "Changes require approval" else "Els canvis requereixen permís"
            }
        else -> {
            val file = visiblePersistentText(last.file).substringAfterLast('/').substringAfterLast('\\')
            if (last.state == "failed") {
                val outcome = if (en) "Failed" else "Ha fallat"
                listOf(outcome, summarizeTool(last.kind, "{}", lang).label, file).filter(String::isNotBlank).joinToString(" · ")
            } else if (file.isEmpty()) {
                // Search terms and shell commands never leave the worker.
                // Avoid combining a verb with a second generic tool label.
                val done = last.state == "ok"
                when (last.kind) {
                    "glob" -> if (en) (if (done) "Searched for files" else "Finding files")
                        else (if (done) "Ha cercat fitxers" else "Cercant fitxers")
                    "grep" -> if (en) (if (done) "Searched the project" else "Searching the project")
                        else (if (done) "Ha cercat text al projecte" else "Cercant text al projecte")
                    "symbols" -> if (en) (if (done) "Checked symbols" else "Checking symbols")
                        else (if (done) "Ha consultat els símbols" else "Consultant els símbols")
                    "bash" -> if (en) (if (done) "Ran the check" else "Running the check")
                        else (if (done) "Ha executat la comprovació" else "Executant la comprovació")
                    else -> TurnTraceLogic.toolLine(lang, last.kind, "{}", !done)
                }
            } else {
                val args = JSONObject().put("path", file).toString()
                TurnTraceLogic.toolLine(lang, last.kind, args, last.state != "ok")
            }
        }
    }
}

internal fun persistentModelLabel(m: PersistentModel): String {
    val raw = visiblePersistentText(m.name).trim()
    val provider = raw.substringBefore(" / ", "").trim()
    val model = raw.substringAfter(" / ").trim()
    if (provider.isEmpty() || model.isEmpty()) return raw
    val prefix = "$provider-"
    val place = if (m.local && !provider.equals("local", ignoreCase = true)) "Local · " else ""
    val repeats = model.startsWith(prefix, ignoreCase = true) && model.length > prefix.length
    if (repeats && modelFamily(provider).isNotBlank()) return place + prettyModelName(model)
    val id = if (repeats) model.drop(prefix.length) else model
    return place + prettyModelName(provider) + " · " + prettyModelName(id)
}

internal fun persistentReason(reason: String, en: Boolean): String? = when (reason) {
    "wind_changed" -> if (en) "The original wind is no longer available. Start a new task with another wind."
        else "El vent original ja no està disponible. Comença una feina nova amb un altre vent."
    "restart" -> if (en) "The server restarted. The last checkpoint was restored." else "El servidor s’ha reiniciat. S’ha recuperat l’últim punt desat."
    "unchanged" -> if (en) "The last two rounds found the same evidence. Add a hint to continue." else "Les dues últimes rondes han trobat les mateixes proves. Afegeix una pista per continuar."
    "invalid_review" -> if (en) "The review did not supply a valid verdict with evidence." else "La revisió no ha aportat un veredicte vàlid amb proves."
    "guidance" -> if (en) "New instructions are waiting." else "Queden indicacions per aplicar."
    "evidence" -> if (en) "The result needs evidence from the project." else "Cal consultar el projecte per justificar el resultat."
    "readback" -> if (en) "The changed files must be read back." else "Cal rellegir els fitxers modificats."
    "checks" -> if (en) "Some checks are still failing." else "Encara hi ha comprovacions fallides."
    "context", "oversize" -> if (en) "The task is too long for this model. Split it up or choose a larger context." else "La tasca és massa llarga per a aquest model. Divideix-la o tria un model amb més context."
    "minutes" -> if (en) "Time allowance used up." else "S’ha esgotat el temps."
    "rounds" -> if (en) "Round allowance used up." else "S’han esgotat les rondes."
    "steps" -> if (en) "Step allowance used up." else "S’ha arribat al límit de passos."
    "cost" -> if (en) "Cost limit reached or price unknown." else "S’ha assolit el límit de cost o es desconeix el preu."
    "storage" -> if (en) "Could not save progress. Check disk space." else "No s’ha pogut desar el progrés. Comprova l’espai disponible."
    "denied" -> if (en) "An action was denied. Suggest another way to proceed." else "Has denegat una acció. Pots indicar una alternativa abans de reprendre la tasca."
    "timeout" -> if (en) "The approval request expired." else "Ha caducat la petició de permís."
    else -> null
}

private fun deliveryUnconfirmed(en: Boolean) = if (en)
    "Delivery unconfirmed. Check the task list before trying again."
else "Sense confirmació. Comprova la llista de tasques abans de repetir l’acció."

internal fun persistentUnconfirmed(e: Exception): Boolean {
    val status = (e as? ApiException)?.message?.substringBefore(':')?.removePrefix("HTTP ")?.toIntOrNull()
    return status !in setOf(400, 401, 403, 404, 405, 409)
}

internal fun persistentFailure(e: Exception, en: Boolean, sending: Boolean): String {
    if (e is ApiException && e.message?.trim() == "HTTP 409: wind_changed") return persistentReason("wind_changed", en)!!
    val code = (e as? ApiException)?.message.orEmpty().substringBefore(':')
    return when (code) {
        "HTTP 404", "HTTP 405" -> if (en) "Task or service unavailable. Check your server version." else "No trobo la tasca o el servei. Comprova la versió del servidor."
        "HTTP 409" -> if (en) "The task, model or project changed. Refresh before continuing." else "La tasca, el model o el projecte han canviat. Actualitza abans de continuar."
        "HTTP 401", "HTTP 403" -> if (en) "Check your connection and permissions." else "Revisa la connexió i els permisos."
        "HTTP 400" -> if (en) "Check the task and limits." else "Revisa la tasca i els límits."
        else -> if (sending) {
            deliveryUnconfirmed(en)
        } else if (en) "Unable to update. The task may still be running." else "No s’ha pogut actualitzar. La tasca pot continuar en marxa."
    }
}

// Scoped to the current connection by FeinaScreen. Only observe while the
// tab is visible. A new fetch or a command invalidates the previous reader.
@Composable
internal fun PersistentScreen(conn: Conn, lang: String, seed: String? = null, taskId: String = "", onBack: () -> Unit) {
    val en = lang == "en"
    val scope = rememberCoroutineScope()
    var index by remember { mutableStateOf<PersistentIndex?>(null) }
    var selected by rememberSaveable(taskId) { mutableStateOf(taskId.takeIf(persistentId::matches).orEmpty()) }
    var detail by remember { mutableStateOf<PersistentDetail?>(null) }
    var form by rememberSaveable(seed) { mutableStateOf(seed != null) }
    var sending by remember { mutableStateOf(false) }
    // If the screen goes away during a POST the server can still be working.
    // Restore only the warning, never the command, approval token or result.
    var pending by rememberSaveable { mutableStateOf(false) }
    var commandError by remember { mutableStateOf("") }
    var error by remember { mutableStateOf("") }
    var refresh by remember { mutableIntStateOf(0) }
    fun open(id: String) {
        detail = null
        selected = id
        form = false
        pending = false
        commandError = ""
        error = ""
        refresh++
    }
    fun back() {
        when {
            sending -> return
            pending -> open("")
            form -> { form = false; error = ""; commandError = ""; refresh++ }
            selected.isNotBlank() -> open("")
            else -> onBack()
        }
    }
    BackHandler { back() }
    LifecyclePoll(conn, selected, refresh, form, sending) {
        if (sending) return@LifecyclePoll
        val id = selected
        var tag = ""
        while (true) {
            try {
                if (index == null || id.isEmpty() && !form) {
                    index = withContext(Dispatchers.IO) { conn.api().persistentIndex() }
                }
                if (id.isNotBlank() && (!form || detail == null)) {
                    withContext(Dispatchers.IO) { conn.api().persistentTask(id, tag) }?.let {
                        detail = it.first
                        tag = it.second
                    }
                }
                error = ""
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                error = persistentFailure(e, en, false)
                return@LifecyclePoll
            }
            if (form) return@LifecyclePoll
            val active = if (id.isEmpty()) index?.tasks.orEmpty().any { persistentActive(it.status) }
                else persistentActive(detail?.result?.status.orEmpty())
            if (!active && id.isNotEmpty()) return@LifecyclePoll
            delay(if (active) 2500L else 20000L)
        }
    }
    val submit: (JSONObject) -> Unit = submit@{ body ->
        if (sending || pending) return@submit
        sending = true
        pending = true
        commandError = ""
        error = ""
        scope.launch {
            try {
                val d = withContext(Dispatchers.IO) { conn.api().persistentSubmit(body) }
                selected = d.id
                detail = d
                form = false
                pending = false
                refresh++
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                pending = persistentUnconfirmed(e)
                if (!pending) commandError = persistentFailure(e, en, true)
            } finally { sending = false }
        }
    }
    val d = detail
    val current = index
    Column(Modifier.fillMaxSize().imePadding().testTag("persistent-page")) {
        Row(Modifier.fillMaxWidth().padding(horizontal = 8.dp), verticalAlignment = Alignment.CenterVertically) {
            if (form || selected.isNotEmpty()) IconButton(onClick = ::back, enabled = !sending) {
                Icon(Icons.AutoMirrored.Rounded.ArrowBack, if (en) "Back" else "Enrere", tint = Ink)
            }
            val title = when {
                form && d != null -> if (en) "Resume task" else "Reprèn la tasca"
                form -> if (en) "New task" else "Nova tasca"
                selected.isNotEmpty() -> if (en) "Progress" else "Seguiment"
                else -> if (en) "Long tasks" else "Tasques llargues"
            }
            Text(title, color = Ink, style = GregalType.heading, modifier = Modifier.weight(1f).padding(start = 8.dp))
            if (!form || error.isNotEmpty()) IconButton(onClick = { error = ""; commandError = ""; refresh++ }, enabled = !sending) {
                Icon(Icons.Rounded.Refresh, if (en) "Refresh" else "Actualitza", tint = Muted)
            }
            if (!form && selected.isEmpty() && current != null) {
                FilledTonalButton(onClick = { form = true }, enabled = !current.gated && error.isEmpty() && !pending,
                    modifier = Modifier.testTag("persistent-new")) {
                    Icon(Icons.Rounded.Add, null, Modifier.size(19.dp))
                    Text(if (en) "New" else "Nova")
                }
            }
        }
        if (sending || error.isBlank() && (current == null || selected.isNotEmpty() && d == null))
            LinearProgressIndicator(Modifier.fillMaxWidth(), color = Sea)
        if (error.isNotBlank()) Text(error, style = GregalType.bodySmall, color = WaitAmber,
            modifier = Modifier.padding(horizontal = 16.dp, vertical = 6.dp))
        if (pending && !sending) {
            Text(deliveryUnconfirmed(en), style = GregalType.bodySmall, color = WaitAmber,
                modifier = Modifier.padding(horizontal = 16.dp, vertical = 6.dp))
            TextButton(onClick = { index = null; open("") }, modifier = Modifier.padding(horizontal = 8.dp).testTag("persistent-reconcile")) {
                Text(if (en) "Check task list" else "Comprova la llista")
            }
        } else if (commandError.isNotBlank()) {
            Text(commandError, style = GregalType.bodySmall, color = WaitAmber,
                modifier = Modifier.padding(horizontal = 16.dp, vertical = 6.dp))
        }
        when {
            current == null || selected.isNotBlank() && d == null -> Unit
            form -> key(selected) { PersistentForm(conn, lang, current, d, sending || pending || error.isNotEmpty(), submit, seed.orEmpty()) }
            d != null -> PersistentProgress(lang, d, sending || pending || error.isNotEmpty() || commandError.isNotEmpty(), { form = true }, submit)
            selected.isEmpty() -> PersistentList(current, lang, ::open)
        }
    }
}

@Composable
private fun PersistentList(index: PersistentIndex, lang: String, open: (String) -> Unit) {
    val en = lang == "en"
    LazyColumn(Modifier.fillMaxSize(), contentPadding = PaddingValues(16.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
        item {
            Column(Modifier.fillMaxWidth().background(Sea.copy(alpha = .085f), RoundedCornerShape(22.dp)).padding(18.dp),
                verticalArrangement = Arrangement.spacedBy(7.dp)) {
                Text(when {
                    index.gated -> if (en) "Finish setting up the server to start a task." else "Acaba de configurar el servidor per començar una tasca."
                    else -> if (en) "Say what you want and how long it can take. Gregal does it, checks it and keeps improving it while the changes are worth it."
                        else "Digues què vols i quanta estona hi pot treballar. Gregal ho fa, ho revisa i ho continua millorant mentre els canvis es notin."
                }, color = Ink, style = GregalType.bodySmall)
            }
        }
        items(index.tasks, key = { it.id }) { task ->
            Surface(onClick = { open(task.id) }, shape = RoundedCornerShape(18.dp), color = Superficie, border = BorderStroke(1.dp, Line),
                modifier = Modifier.fillMaxWidth().testTag("persistent-item")) {
                Column(Modifier.padding(16.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                        if (task.status == "done") Icon(Icons.Rounded.Check, null, tint = Sea, modifier = Modifier.size(17.dp))
                        Text(persistentStatus(task.status, task.phase, en), color = if (task.approval) WaitAmber else Sea,
                            fontWeight = FontWeight.SemiBold, style = GregalType.caption)
                        Text("· " + persistentLabel(task.scope, en), color = Muted, style = GregalType.caption)
                        Spacer(Modifier.weight(1f))
                        val at = remember(task.updated) { runCatching { java.time.Instant.parse(task.updated).toEpochMilli() }.getOrNull() }
                        if (at != null) Text(inboxWhen(at, lang), color = Muted, style = GregalType.caption)
                    }
                    Text(task.task, color = Ink, style = GregalType.bodySmall, maxLines = 3, overflow = TextOverflow.Ellipsis)
                }
            }
        }
    }
}

@Composable
private fun PersistentForm(
    conn: Conn, lang: String, index: PersistentIndex, previous: PersistentDetail?,
    sending: Boolean, submit: (JSONObject) -> Unit, seed: String = "",
) {
    val en = lang == "en"
    val spec = previous?.spec
    var scope by rememberSaveable { mutableStateOf(spec?.scope ?: "draft") }
    var task by rememberSaveable { mutableStateOf(spec?.task ?: seed) }
    var criteria by rememberSaveable { mutableStateOf(spec?.criteria?.joinToString("\n").orEmpty()) }
    var minutes by rememberSaveable { mutableStateOf(minOf(index.maxMinutes, spec?.minutes ?: 120).toString()) }
    var rounds by rememberSaveable { mutableStateOf(minOf(index.maxRounds, spec?.rounds ?: index.maxRounds).toString()) }
    var check by rememberSaveable(scope) { mutableStateOf(spec?.check.orEmpty()) }
    var separate by rememberSaveable { mutableStateOf(spec?.reviewer == true) }
    var picked by rememberSaveable(scope) { mutableStateOf(previous?.worker) }
    var review by rememberSaveable { mutableStateOf(previous?.reviewer) }
    var more by rememberSaveable { mutableStateOf(false) }
    var catalog by remember { mutableStateOf<PersistentCatalog?>(null) }
    var looking by remember { mutableStateOf(false) }
    val coroutine = rememberCoroutineScope()
    val workers = index.models[scope] ?: PersistentModel()
    val reviewers = index.models["reviewer"] ?: PersistentModel()
    val worker = picked ?: workers
    val reviewer = if (separate) review ?: reviewers else worker
    val req = persistentRun(index, PersistentSpec(task.trim(), scope, minutes.toIntOrNull() ?: 0, rounds.toIntOrNull() ?: 0,
        spec?.criteria ?: criteria.lines().map { it.trim() }.filter { it.isNotBlank() }, separate, check, spec?.verifyOnly == true),
        worker, reviewer, previous)
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(start = 16.dp, end = 16.dp, bottom = 22.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp)) {
        if (previous == null) {
            PairTabs(listOf("draft" to (if (en) "A text" else "Un text"), "code" to (if (en) "The project" else "El projecte")),
                if (scope == "draft") "draft" else "code") { if (!sending) scope = it }
        }
        Text(when {
            spec?.verifyOnly == true -> if (en) "Only run the selected check." else "Només executa la comprovació triada."
            scope == "draft" -> if (en) "Makes it, reviews it with fresh eyes and improves it, version after version." else "Ho fa, ho revisa amb ulls nous i ho millora, una versió darrere l’altra."
            scope == "inspect" -> if (en) "Read the project and check the evidence. No changes." else "Llegeix el projecte i contrasta les proves sense fer canvis."
            else -> if (en) "Works on this project with the permission level you chose." else "Treballa en aquest projecte amb el nivell de permís que tens triat."
        }, color = Muted, style = GregalType.bodySmall)
        if (scope != "draft") Text(visiblePersistentText(index.workspace), color = Ink, fontFamily = FontFamily.Monospace, fontSize = 13.sp)
        if (previous == null) {
            OutlinedTextField(task, { task = it }, Modifier.fillMaxWidth().testTag("persistent-task"),
                enabled = !sending, minLines = 3, maxLines = 10, shape = RoundedCornerShape(16.dp),
                label = { Text(if (en) "What should I make or improve?" else "Què vols que faci o millori?") })
        } else {
            Text(previous.spec.task, color = Ink, fontWeight = FontWeight.SemiBold)
            if (criteria.isNotBlank()) Text(criteria, color = Muted, style = GregalType.bodySmall)
            Text(if (en) "Set fresh limits for the next run." else "Estableix els límits per a les rondes següents.", color = Muted)
        }
        PairTabs(listOf(30, 120, 480).filter { it <= index.maxMinutes }.map { it to when (it) {
            30 -> "30 min"; 120 -> "2 h"; else -> if (en) "Overnight" else "Tota la nit"
        } }, minutes.toIntOrNull() ?: 0) { if (!sending) minutes = it.toString() }
        TextButton(onClick = { more = !more }, contentPadding = PaddingValues(0.dp), modifier = Modifier.testTag("persistent-more")) {
            Text(if (en) "More options" else "Més opcions")
            Icon(if (more) Icons.Rounded.ExpandLess else Icons.Rounded.ExpandMore, null)
        }
        if (more) {
            if (previous == null) {
                OutlinedTextField(criteria, { criteria = it }, Modifier.fillMaxWidth().testTag("persistent-criteria"),
                    enabled = !sending, minLines = 2, maxLines = 8, shape = RoundedCornerShape(16.dp),
                    label = { Text(if (en) "Must have" else "Què no pot faltar") },
                    supportingText = { Text(if (en) "One requirement per line, up to 6." else "Un criteri per línia, fins a 6.") })
                if (scope != "draft") Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                    Text(if (en) "Only look, change nothing" else "Només mirar, sense canviar res", color = Ink, style = GregalType.bodySmall, modifier = Modifier.weight(1f))
                    Switch(scope == "inspect", { scope = if (it) "inspect" else "code" }, enabled = !sending)
                }
            }
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                OutlinedTextField(minutes, { if (it.length <= 4 && it.all(Char::isDigit)) minutes = it },
                    Modifier.weight(1f).testTag("persistent-minutes"), singleLine = true, enabled = !sending, shape = RoundedCornerShape(16.dp),
                    label = { Text(if (en) "Minutes" else "Minuts") },
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number),
                    isError = (minutes.toIntOrNull() ?: 0) !in 1..index.maxMinutes)
                OutlinedTextField(rounds, { if (it.length <= 3 && it.all(Char::isDigit)) rounds = it },
                    Modifier.weight(1f).testTag("persistent-rounds"), singleLine = true, enabled = !sending, shape = RoundedCornerShape(16.dp),
                    label = { Text(if (en) "Rounds" else "Rondes") },
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Number),
                    isError = (rounds.toIntOrNull() ?: 0) !in 1..index.maxRounds)
            }
            val limits = listOfNotNull(
                index.maxSteps.takeIf { it > 0 }?.let { persistentSteps(it, en) },
                index.maxCost.takeIf { it > 0 }?.let { "$it USD" },
            )
            if (limits.isNotEmpty()) Text((if (en) "Up to " else "Fins a ") + limits.joinToString(" · "),
                style = GregalType.caption, color = Muted)
            if (scope == "code") {
                val none = if (en) "No shell" else "Sense terminal"
                val legacy = if (en) "Whatever it needs" else "Les que calguin"
                if (previous == null) PersistentPicker(if (en) "Checks" else "Proves",
                    when (check) { "" -> legacy; "none" -> none; else -> check }, listOf("" to legacy, "none" to none) + index.checks.map { it to it }) { check = it }
                else Text(when (check) { "" -> legacy; "none" -> none; else -> check }, color = Ink)
            }
            if (index.hasLocal) {
                TextButton(onClick = {
                    looking = true
                    coroutine.launch {
                        try {
                            catalog = withContext(Dispatchers.IO) { conn.api().persistentCatalog() }
                        } catch (e: CancellationException) { throw e }
                        catch (_: Exception) { catalog = PersistentCatalog(offline = 1) }
                        finally { looking = false }
                    }
                }, enabled = !looking && !sending, contentPadding = PaddingValues(0.dp)) {
                    Text(if (looking) (if (en) "Loading…" else "Carregant…") else (if (en) "Find local models" else "Cerca models locals"))
                }
                if ((catalog?.offline ?: 0) > 0) Text(if (en) "Some local models could not be loaded." else "No s’han pogut carregar tots els models locals.", color = WaitAmber, style = GregalType.caption)
            }
            val choices = catalog?.models.orEmpty()
            PersistentModelPicker(en, false, workers, worker, choices) { picked = it }
            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                Text(if (en) "Use a different reviewer" else "Tria un altre revisor", color = Ink, style = GregalType.bodySmall, modifier = Modifier.weight(1f))
                Switch(separate, { separate = it }, enabled = !sending)
            }
            if (separate) PersistentModelPicker(en, true, reviewers, reviewer, choices) { review = it }
            else Text(if (en) "A separate review uses the same model." else "El mateix model revisarà la feina en una crida separada.",
                color = Muted, style = GregalType.caption)
        }
        if (req == null && task.isNotBlank()) Text(when {
            previous != null && previous.workspace.isNotEmpty() && previous.workspace != index.workspace ->
                if (en) "Open the original project to resume." else "Obre el projecte original per reprendre la tasca."
            task.length > 6000 || criteria.lines().count { it.isNotBlank() } > 6 || criteria.lines().any { it.length > 500 } ->
                if (en) "Use up to 6000 characters and 6 criteria of 500 characters each." else "Màxim de 6.000 caràcters i 6 criteris de 500 caràcters."
            else -> if (en) "Check the model, project and limits (${index.maxMinutes} min, ${index.maxRounds} rounds)."
                else "Revisa el model, el projecte i els límits (${index.maxMinutes} min, ${index.maxRounds} rondes)."
        }, color = WaitAmber, style = GregalType.bodySmall)
        Button(onClick = { req?.let(submit) }, enabled = req != null && !sending && !looking,
            modifier = Modifier.fillMaxWidth().heightIn(min = 50.dp).testTag("persistent-start")) {
            Text(if (previous == null) (if (en) "Start task" else "Comença la tasca") else (if (en) "Resume" else "Reprèn"))
        }
    }
}

@Composable
private fun PersistentModelPicker(
    en: Boolean, review: Boolean, configured: PersistentModel, selected: PersistentModel,
    local: List<PersistentModel>, choose: (PersistentModel) -> Unit,
) {
    val choices = (listOf(configured) + if (configured.selectable) local else emptyList()).distinctBy { it.target }
    val label = if (review) (if (en) "Reviewer" else "Revisor") else (if (en) "Model" else "Model de treball")
    val labels = choices.groupingBy { persistentModelLabel(it) }.eachCount()
    fun name(m: PersistentModel): String {
        val name = persistentModelLabel(m)
        return if ((labels[name] ?: 0) > 1) visiblePersistentText(m.name) else name
    }
    PersistentPicker(label, name(selected), choices.map { it to name(it) }, choose)
}

@Composable
private fun <T> PersistentPicker(label: String, current: String, choices: List<Pair<T, String>>, choose: (T) -> Unit) {
    var open by remember { mutableStateOf(false) }
    Box {
        Surface(onClick = { open = true }, modifier = Modifier.fillMaxWidth(), color = SuperficieAlta, shape = RoundedCornerShape(14.dp)) {
            Row(Modifier.padding(14.dp), verticalAlignment = Alignment.CenterVertically) {
                Column(Modifier.weight(1f)) {
                    Text(label, color = Muted, style = GregalType.caption)
                    Text(current, color = Ink, style = GregalType.bodySmall, fontWeight = FontWeight.SemiBold)
                }
                Icon(Icons.Rounded.ExpandMore, null, tint = Muted)
            }
        }
        GregalMenu(open, { open = false }) {
            for ((value, text) in choices) GregalMenuItem(text, { open = false; choose(value) }, checked = text == current)
        }
    }
}

@Composable
internal fun PersistentProgress(
    lang: String, d: PersistentDetail, busy: Boolean, resume: () -> Unit, submit: (JSONObject) -> Unit,
) {
    val en = lang == "en"
    val result = d.result
    val phase = persistentStatus(result.status, d.phase, en)
    val active = persistentActive(result.status)
    val editable = result.status !in listOf("done", "stopped", "stopping")
    var note by rememberSaveable(d.id, d.notes.size) { mutableStateOf("") }
    var stop by remember(d.id) { mutableStateOf(false) }
    fun action(value: String) = JSONObject().put("action", value).put("id", d.id)
    Column(Modifier.fillMaxSize().verticalScroll(rememberScrollState()).padding(start = 16.dp, end = 16.dp, bottom = 22.dp),
        verticalArrangement = Arrangement.spacedBy(14.dp)) {
        Column(Modifier.fillMaxWidth().background(Sea.copy(alpha = .085f), RoundedCornerShape(20.dp)).padding(16.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                if (active && d.approval == null) CircularProgressIndicator(modifier = Modifier.size(16.dp), color = Sea, strokeWidth = 2.dp)
                if (result.status == "done") Icon(Icons.Rounded.Check, null, tint = Sea, modifier = Modifier.size(22.dp))
                Text(phase, color = if (d.approval == null) Sea else WaitAmber,
                    style = GregalType.heading, modifier = Modifier.testTag("persistent-status"))
            }
            Text(d.spec.task, color = Ink, fontWeight = FontWeight.Medium)
            if (d.windName.isNotBlank()) Text(visiblePersistentText(d.windName), color = Sea, style = GregalType.bodySmall)
            if (result.skills.isNotEmpty()) Text((if (en) "Read " else "Ha consultat ") +
                visiblePersistentText(result.skills.joinToString(" · ")), color = Muted, style = GregalType.bodySmall)
            val round = maxOf(d.round, result.rounds)
            val limit = d.first.coerceAtLeast(1) + d.spec.rounds - 1
            val elapsed = if (active) {
                val started = remember(d.started) { runCatching { java.time.Instant.parse(d.started).toEpochMilli() }.getOrNull() }
                if (started == null || started <= 0L) "" else " · " + shortDuration((quietNow(true) - started).coerceAtLeast(0))
            } else ""
            val counters = listOfNotNull(
                if (round <= 0) null else if (en) "Round $round of $limit" else "Ronda $round de $limit",
                persistentProgress(active, d.step, result.steps, en),
                if (!active && result.calls > 0) {
                    if (en) (if (result.calls == 1) "1 call" else "${result.calls} calls")
                    else (if (result.calls == 1) "1 crida" else "${result.calls} crides")
                } else null,
            )
            if (active || counters.isNotEmpty()) {
                val count = counters.joinToString(" · ").ifBlank { if (en) "Waiting to start" else "Pendent d’inici" }
                Text(count + elapsed, color = Muted, style = GregalType.caption)
            }
            if (active && d.approval == null) {
                val last = d.activity.lastOrNull { it.round == round }
                Text(persistentActivityLabel(lang, d.phase, d.spec.scope, last),
                    color = if (last?.state == "failed") WaitAmber else Ink, style = GregalType.bodySmall,
                    maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.testTag("persistent-activity"))
            }
        }
        if (d.approval != null) key(d.approval.token) {
            PersistentPermission(en, d, d.approval, busy) { yes ->
                submit(action("answer").put("token", d.approval.token).put("approve", yes))
            }
        }
        if (editable) Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            if (active) OutlinedButton(onClick = { submit(action("pause")) }, enabled = !busy, modifier = Modifier.weight(1f).testTag("persistent-pause")) {
                Text(if (en) "Pause" else "Pausa")
            } else Button(onClick = resume, enabled = !busy, modifier = Modifier.weight(1f)) { Text(if (en) "Resume" else "Reprèn") }
            if (active) TextButton(onClick = { stop = true }, enabled = !busy) {
                Text(if (en) "Stop" else "Atura", color = Red)
            }
        }
        if (!active && result.status != "done") {
            listOf(result.reason, result.history.lastOrNull()?.reason.orEmpty()).distinct().forEach { reason ->
                persistentReason(reason, en)?.let { Text(it, color = Ink, style = GregalType.bodySmall) }
            }
        }
        if (result.improved.isNotEmpty()) {
            Text(if (en) "Improvements" else "Millores", color = Sea, style = GregalType.heading)
            result.improved.forEach { Text("• $it", color = Ink) }
        }
        if (result.next.isNotBlank() && result.status != "done") {
            Text(if (en) "Next step" else "Pas següent", style = GregalType.heading, color = Ink)
            Text(result.next, color = Ink)
        }
        if (result.unverified.isNotEmpty())
            Text((if (en) "Still to check · " else "Pendent de comprovar · ") + result.unverified.joinToString(", "), color = WaitAmber)
        if (result.answer.isNotBlank()) {
            val clipboard = LocalClipboardManager.current
            Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                Text(if (result.status == "done") (if (en) "Result" else "Resultat") else (if (en) "Latest draft" else "Última proposta"),
                    style = GregalType.heading, color = Ink, modifier = Modifier.weight(1f))
                IconButton(onClick = { clipboard.setText(AnnotatedString(result.answer)) }, modifier = Modifier.testTag("persistent-copy")) {
                    Icon(Icons.Rounded.ContentCopy, if (en) "Copy text" else "Copia el text", tint = Muted)
                }
            }
            SelectionContainer { AssistantResponse(result.answer, lang) }
        }
        if (d.notes.isNotEmpty()) {
            Text(if (en) "Instructions" else "Indicacions", color = Ink, fontWeight = FontWeight.SemiBold)
            for (n in d.notes) Text(n, color = Muted, style = GregalType.bodySmall)
        }
        if (editable && d.notes.size < 12) {
            OutlinedTextField(note, { note = it }, Modifier.fillMaxWidth().testTag("persistent-note"),
                enabled = !busy, minLines = 2, maxLines = 6, isError = note.length > 1000, shape = RoundedCornerShape(16.dp),
                label = { Text(if (en) "For the next round" else "Per a la ronda següent") })
            OutlinedButton(onClick = { submit(action("note").put("note", note.trim())) },
                enabled = !busy && note.isNotBlank() && note.length <= 1000) {
                Text(if (en) "Add instruction" else "Afegeix la indicació")
            }
        }
        for (r in result.history.asReversed()) key(r.n) {
            PersistentRoundView(en, r, d.spec)
        }
        HorizontalDivider(color = Line)
        val same = d.worker.target == d.reviewer.target && d.worker.name == d.reviewer.name
        val workLabel = if (same) (if (en) "Work and review" else "Treball i revisió") else (if (en) "Work" else "Treball")
        Text(workLabel + " · " + persistentModelLabel(d.worker), color = Muted, style = GregalType.caption)
        if (!same) Text((if (en) "Review · " else "Revisió · ") + persistentModelLabel(d.reviewer),
            color = Muted, style = GregalType.caption)
        val usage = listOfNotNull(
            result.tokens.takeIf { it > 0 }?.let {
                val locale = if (en) java.util.Locale.ENGLISH else java.util.Locale.forLanguageTag("ca-ES")
                java.text.NumberFormat.getIntegerInstance(locale).format(it) + " tokens"
            },
            result.costUSD.takeIf { it > 0 }?.let { "%.3f USD".format(it) },
        )
        if (usage.isNotEmpty()) Text(usage.joinToString(" · "), style = GregalType.caption, color = Muted)
        var showTechnical by rememberSaveable(d.id) { mutableStateOf(false) }
        TextButton(onClick = { showTechnical = !showTechnical }, contentPadding = PaddingValues(horizontal = 4.dp)) {
            Text(if (en) "Technical details" else "Detalls tècnics")
            Icon(if (showTechnical) Icons.Rounded.ExpandLess else Icons.Rounded.ExpandMore, null)
        }
        if (showTechnical) SelectionContainer {
            Text(listOf(d.worker.name, d.reviewer.name, d.workspace).filter(String::isNotBlank).distinct()
                .joinToString("\n") { visiblePersistentText(it) }, style = GregalType.caption, fontFamily = FontFamily.Monospace, color = Muted)
        }
    }
    if (stop && active) AlertDialog(onDismissRequest = { stop = false },
        title = { Text(if (en) "Stop for good?" else "Atura la tasca definitivament?") },
        text = { Text(if (en) "Use Pause if you want to resume later." else "Fes servir Pausa per poder-la reprendre més endavant.") },
        confirmButton = { TextButton(onClick = { stop = false; submit(action("stop")) }, enabled = !busy) {
            Text(if (en) "Stop" else "Atura", color = Red)
        } },
        dismissButton = { TextButton(onClick = { stop = false }) { Text(if (en) "Cancel" else "Cancel·la") } })
}

@Composable
private fun PersistentRoundView(en: Boolean, r: PersistentRound, spec: PersistentSpec) {
    var open by rememberSaveable { mutableStateOf(false) }
    val state = if (open) (if (en) "Expanded" else "Desplegada") else (if (en) "Collapsed" else "Plegada")
    Surface(modifier = Modifier.fillMaxWidth(), shape = RoundedCornerShape(16.dp), color = SuperficieAlta) {
        Column {
            Row(
                Modifier.fillMaxWidth().clickable { open = !open }.semantics { stateDescription = state }.padding(14.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                val verdict = r.review?.verdict?.let { " · " + persistentLabel(it, en) }.orEmpty()
                Text((if (en) "Round " else "Ronda ") + r.n + verdict, color = Ink,
                    fontWeight = FontWeight.SemiBold, modifier = Modifier.weight(1f))
                Text("${r.seconds} s", style = GregalType.caption, color = Muted)
                Icon(if (open) Icons.Rounded.ExpandLess else Icons.Rounded.ExpandMore, null, tint = Muted)
            }
            if (open) Column(Modifier.padding(start = 14.dp, end = 14.dp, bottom = 14.dp),
                verticalArrangement = Arrangement.spacedBy(9.dp)) {
                persistentReason(r.reason, en)?.let { Text(it, color = Muted, style = GregalType.bodySmall) }
                if (r.check.isNotEmpty()) Text(r.check, style = GregalType.caption, color = Muted)
                val requirements = listOf(spec.task) + spec.criteria
                for (c in r.review?.criteria.orEmpty()) key(c.id) {
                    HorizontalDivider(color = Line)
                    PersistentCriterionView(en, r, c, requirements.getOrNull(c.id - 1).orEmpty())
                }
            }
        }
    }
}

@Composable
private fun PersistentCriterionView(en: Boolean, r: PersistentRound, c: PersistentReview.Criterion, requirement: String) {
    val met = c.status == "MET"
    val proved = met && c.quote.isNotBlank()
    val source = if (proved) r.sources.getOrNull(c.id - 1)?.takeIf(String::isNotBlank) else null
    val label = if (c.id == 1) (if (en) "Goal" else "Objectiu")
        else (if (en) "Criterion " else "Criteri ") + (c.id - 1)
    Text(label + " · " + persistentLabel(c.status, en), color = if (met) Sea else Ink,
        style = GregalType.caption, fontWeight = FontWeight.SemiBold)
    Text(visiblePersistentText(requirement), color = Ink, style = GregalType.bodySmall)
    if (proved) {
        // Literal evidence is separate from the model's commentary. Do not interpret it as Markdown.
        SelectionContainer {
            Column(Modifier.fillMaxWidth().background(Superficie, RoundedCornerShape(10.dp)).padding(11.dp),
                verticalArrangement = Arrangement.spacedBy(6.dp)) {
                if (source != null) {
                    Text(visiblePersistentText(source), style = GregalType.caption, color = Sea,
                        fontFamily = FontFamily.Monospace, modifier = Modifier.testTag("persistent-source-${r.n}-${c.id}"))
                }
                Text("«${visiblePersistentText(c.quote)}»", color = Ink, style = GregalType.bodySmall,
                    fontFamily = if (source != null) FontFamily.Monospace else null)
            }
        }
    }
    if (c.detail.isBlank()) return
    // Keep issues visible. Long explanations of a successful check are optional.
    val fold = proved && c.detail.length > 160
    var more by rememberSaveable { mutableStateOf(false) }
    if (fold) {
        TextButton(onClick = { more = !more }, contentPadding = PaddingValues(0.dp), modifier = Modifier.testTag("persistent-explain-${r.n}-${c.id}")) {
            Text(if (more) (if (en) "Hide explanation" else "Amaga l’explicació")
                else (if (en) "Why it passed" else "Per què s’ha validat"), color = Ink)
            Icon(if (more) Icons.Rounded.ExpandLess else Icons.Rounded.ExpandMore, null, tint = Muted)
        }
    }
    if (!fold || more) {
        val bg = Superficie
        val detail = remember(c.detail, bg) { renderSegs(parseInline(visiblePersistentText(c.detail)), bg) }
        Text(detail, color = Muted, style = GregalType.bodySmall)
    }
}

@Composable
private fun PersistentPermission(
    en: Boolean, d: PersistentDetail, request: PersistentApproval, busy: Boolean, answer: (Boolean) -> Unit,
) {
    var opened by remember(request, d.workspace) { mutableStateOf(false) }
    val raw = remember(request.args) { visiblePersistentText(request.args) }
    val edit = remember(request) { request.editPreview() }
    Column(Modifier.fillMaxWidth().background(WaitAmber.copy(alpha = .08f), RoundedCornerShape(16.dp)).padding(14.dp),
        verticalArrangement = Arrangement.spacedBy(8.dp)) {
        val title = when (request.tool) {
            "edit", "patch" -> if (en) "Proposed edit" else "Canvi proposat"
            "write" -> if (en) "Write a file" else "Escriptura d’un fitxer"
            "bash" -> if (en) "Run a command" else "Execució d’una ordre"
            else -> visiblePersistentText(request.tool)
        }
        Text(title, color = Ink, fontWeight = FontWeight.SemiBold)
        if (request.reason.isNotBlank()) Text(visiblePersistentText(request.reason), color = Ink, style = GregalType.bodySmall)
        if (edit != null) {
            Text(edit.path, color = Ink, fontFamily = FontFamily.Monospace, style = GregalType.caption)
            if (edit.all) Text(if (en) "Replace all occurrences" else "Substitueix totes les coincidències",
                color = WaitAmber, style = GregalType.bodySmall, fontWeight = FontWeight.SemiBold)
            PersistentChangeBlock(if (en) "Before" else "Abans", edit.before, added = false)
            PersistentChangeBlock(if (en) "After" else "Després", edit.after, added = true)
        }
        if (edit == null || opened) {
            Text(visiblePersistentText(d.workspace), color = Muted, style = GregalType.caption, fontFamily = FontFamily.Monospace)
        }
        if (opened) {
            HorizontalDivider(color = Line)
            Text(visiblePersistentText(request.tool), color = Ink, fontWeight = FontWeight.SemiBold)
            SelectionContainer { Text(raw, color = Ink, style = GregalType.caption, fontFamily = FontFamily.Monospace) }
        } else TextButton(onClick = { opened = true }) { Text(if (en) "Review full action" else "Revisa l’acció sencera") }
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            OutlinedButton(onClick = { answer(false) }, enabled = !busy) { Text(if (en) "Deny" else "Denega") }
            if (opened) Button(onClick = { answer(true) }, enabled = !busy && request.token.isNotBlank() && raw.isNotBlank()) {
                Text(if (en) "Allow once" else "Permet un cop")
            }
        }
    }
}

@Composable
private fun PersistentChangeBlock(label: String, value: String, added: Boolean) {
    val pal = LocalPal.current
    val ink = if (added) pal.diffAddInk else pal.diffDelInk
    val bg = if (added) pal.diffAdd else pal.diffDel
    Column(Modifier.fillMaxWidth().background(bg, RoundedCornerShape(10.dp)).padding(10.dp),
        verticalArrangement = Arrangement.spacedBy(3.dp)) {
        Text(label, color = ink, style = GregalType.caption, fontWeight = FontWeight.SemiBold)
        Text(if (value.isBlank()) JSONObject.quote(value) else value, color = Ink,
            fontFamily = FontFamily.Monospace, fontSize = 13.sp, lineHeight = 19.sp)
    }
}
