package xyz.solanes.gregal

import android.annotation.SuppressLint
import android.webkit.WebSettings
import android.webkit.WebView
import android.webkit.WebViewClient
import androidx.compose.animation.animateContentSize
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.material.icons.rounded.ExpandMore
import androidx.compose.runtime.remember
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.platform.testTag
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Construction
import androidx.compose.material.icons.rounded.ChevronRight
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.viewinterop.AndroidView
import androidx.compose.ui.window.DialogProperties
import androidx.compose.material.icons.rounded.History
import androidx.compose.material.icons.rounded.Schedule

/**
 * Feines: el que els vents fan al servidor (o al mòbil) en una tasca llarga
 * —una web, una anàlisi, la feina d'un equip—, amb l'estat, qui hi treballa i
 * els fitxers que en surten. Abans només es veia dins del fil del grup i, si
 * tancaves l'app, en tornar ja no se'n veia el progrés.
 */
data class WindTask(
    val id: String,
    val task: String,
    val workspace: String,
    val thread: String,
    val created: Long,
    val updated: Long,
    val status: String, // running | done | failed | cancelled | interrupted
    val agents: List<String>,
    val files: List<String>,
    val result: String,
    val error: String,
    val session: String = "",
    val state: String = "",
    val messageId: String = "",
) {
    val running get() = status == "running" || status == "started" || status == "working"

    // The compatibility status is "failed" for a blocked, resumable task.
    // Older servers only sent the reason. Keep genuine failures separate.
    val displayStatus get() = when {
        state == "waiting" && running -> "waiting"
        state == "blocked" -> if (error == "stuck" || error == "budget") error else "blocked"
        state.isBlank() && status == "failed" && id.startsWith("enc-") && (error == "stuck" || error == "budget") -> error
        else -> status
    }

    val paused get() = when (displayStatus) {
        "blocked", "budget", "stuck", "waiting" -> true
        else -> false
    }

    val detail get() = if (displayStatus == "stuck" || displayStatus == "budget") result else error.ifBlank { result }

    /** Ruta per a /api/file: el fitxer dins de la carpeta de la feina. */
    fun pathOf(file: String): String =
        if (file.startsWith("/") || (file.length > 1 && file[1] == ':')) file
        else workspace.trimEnd('/', '\\') + "/" + file
}

internal fun GregalViewModel.openTaskResult(task: WindTask) {
    val target = TaskWatchLogic.targetOf(task)
    MessageFocus.open(target, task.messageId)
    openNoticeTarget(target, task.session)
}

internal fun List<WindTask>.latestWork(): List<WindTask> =
    groupBy { it.id }.values.flatMap { versions ->
        if (versions.first().id.isBlank()) versions
        else listOf(versions.maxWith(compareBy<WindTask> { it.updated }.thenBy { !it.running }))
    }

/** La insígnia de Feina a la barra: el que t'espera més el que corre (pura). */
internal fun feinaBadge(asks: Int, tasks: List<WindTask>?): Int = asks + tasks.orEmpty().latestWork().count { it.running }

/** Canvis d'estat entre dues lectures: les feines que han acabat. */
internal fun feinesAcabades(abans: List<WindTask>, ara: List<WindTask>): List<WindTask> {
    val enMarxa = abans.latestWork().filter { it.running }.map { it.id }.toSet()
    return ara.latestWork().filter { it.id in enMarxa && !it.running }
}

/**
 * Feina, una destinació de la barra de baix: tot el que Gregal fa per tu.
 * T'espera (permisos i preguntes, les mateixes targetes del fil), Ara (el que
 * corre), Programat (vigilàncies, recordatoris i rutines amb la propera hora) i
 * Fet (feines acabades amb els fitxers). Abans era un diàleg amagat a Explora
 * o darrere la franja «en marxa»; ara es mira en directe, com qualsevol part.
 */
@Composable
internal fun FeinaScreen(vm: GregalViewModel, onMenu: () -> Unit) {
    val lang by vm.idioma.collectAsState()
    val origin by vm.conn.collectAsState()
    var persistent by rememberSaveable(origin) { mutableStateOf(false) }
    // «Tasca persistent» des d'un xat: s'obre la pestanya amb el formulari i el text ja posat.
    val seed by vm.persistentSeed.collectAsState()
    var seedTask by rememberSaveable(origin) { mutableStateOf<String?>(null) }
    LaunchedEffect(seed) { seed?.let { seedTask = it; persistent = true; vm.persistentSeedUsed() } }
    val tabs = androidx.compose.runtime.key(origin) { androidx.compose.runtime.saveable.rememberSaveableStateHolder() }
    val tasks by vm.windTasks.collectAsState()
    val tasksError by vm.windTasksError.collectAsState()
    val asks by vm.windAsks.collectAsState()
    val autos by vm.automations.collectAsState()
    val winds by vm.winds.collectAsState()
    var file by remember { mutableStateOf<Pair<WindTask, String>?>(null) }
    var removing by remember { mutableStateOf<WindTask?>(null) }
    LaunchedEffect(Unit) { vm.loadAutomations("") }
    // En directe mentre la mires: amb feina en marxa cada 4 s, si no cada 20 s.
    LifecyclePoll(origin, persistent) {
        if (persistent) return@LifecyclePoll
        while (true) {
            vm.loadWindTasks(); vm.loadWindAsks()
            kotlinx.coroutines.delay(if (vm.windTasks.value.orEmpty().any { it.running }) 4_000 else 20_000)
        }
    }
    fun openThread(task: WindTask) = vm.openTaskResult(task)
    val typing = rememberKeyboardOpen()
    Scaffold(containerColor = Pagina, snackbarHost = { NoticeHost(vm) },
        modifier = Modifier.sectionNavigation(NavDest.Chats, bottomBarShown(typing), vm::openTab),
        topBar = {
            GregalTopBar(tr(lang, "app.feines.title"), lang, onMenu = onMenu, actions = {
                // El que es repeteix (rutines, feines programades i grafs) i el que han fet els vents.
                IconButton(onClick = { vm.go(Screen.Automatitzacions) }) { Icon(Icons.Rounded.Schedule, tr(lang, "nav.automations"), tint = Ink) }
                IconButton(onClick = { vm.openWindActivity("") }) { Icon(Icons.Rounded.History, tr(lang, "winds.activity.title"), tint = Ink) }
            })
        },
        bottomBar = { if (bottomBarShown(typing)) GregalBottomBar(lang, NavDest.Chats, onSelect = { vm.openTab(it) }, work = feinaBadge(asks.size, tasks)) },
    ) { pad ->
        Box(Modifier.fillMaxSize().padding(pad)) {
            Column(Modifier.fillMaxSize().testTag("feina-screen")) {
                val deferred by vm.deferredNotices.collectAsState()
                deferred.firstOrNull()?.let { d ->
                    Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp), verticalAlignment = Alignment.CenterVertically) {
                        Text((if (lang == "en") "Alerts" else "Avisos") + " (${deferred.size}) · " + d.target.substringAfter(':'),
                            color = Ink, modifier = Modifier.weight(1f), maxLines = 2)
                        androidx.compose.material3.TextButton(onClick = {
                            vm.openConversationFromNotification(d.originId, d.target, d.session, d.messageId)
                        }) { Text(if (lang == "en") "Retry" else "Reintenta") }
                        androidx.compose.material3.TextButton(onClick = { vm.dismissNotice(d) }) {
                            Text(if (lang == "en") "Dismiss" else "Descarta")
                        }
                    }
                }
                Box(Modifier.padding(horizontal = 16.dp, vertical = 6.dp)) {
                    PairTabs(listOf(false to if (lang == "en") "Activity" else "Activitat", true to "Persistent"), persistent) {
                        persistent = it
                    }
                }
                if (persistent) {
                    tabs.SaveableStateProvider("persistent") {
                        key(origin) { PersistentScreen(origin, lang, onBack = { persistent = false; seedTask = null }, seed = seedTask) }
                    }
                    return@Column
                }
                val list = remember(tasks) { tasks?.latestWork() }
                val programat = autos[""]?.items.orEmpty()
                val (paused, rest) = list.orEmpty().partition { it.paused }
                val (running, done) = rest.partition { it.running }
                when {
                    list == null && asks.isEmpty() && programat.isEmpty() -> Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) {
                        CircularProgressIndicator(color = Sea)
                    }
                    list.orEmpty().isEmpty() && tasksError.isNotEmpty() && asks.isEmpty() && programat.isEmpty() ->
                        Column(Modifier.fillMaxSize().padding(28.dp), verticalArrangement = Arrangement.Center) {
                            Text(tr(lang, "app.feines.loadFailed"), color = Ink, fontWeight = FontWeight.SemiBold)
                            Spacer(Modifier.height(6.dp))
                            Text(if (rawNetworkError(tasksError)) tr(lang, "app.status.unreachable") else tasksError,
                                color = Muted, fontSize = GregalSize.small)
                            Spacer(Modifier.height(12.dp))
                            androidx.compose.material3.OutlinedButton(onClick = { vm.loadWindTasks() }) { Text(tr(lang, "app.chat.retry")) }
                        }
                    list.orEmpty().isEmpty() && asks.isEmpty() && programat.isEmpty() ->
                        Column(Modifier.fillMaxSize().padding(28.dp), verticalArrangement = Arrangement.Center) {
                            Text(tr(lang, "app.feines.empty"), color = Ink, fontWeight = FontWeight.SemiBold)
                            Spacer(Modifier.height(6.dp))
                            Text(tr(lang, "app.feines.emptyHelp"), color = Muted, fontSize = GregalSize.body)
                        }
                    else -> LazyColumn(Modifier.fillMaxSize().testTag("feines-list"), contentPadding = PaddingValues(bottom = 20.dp)) {
                        if (asks.isNotEmpty()) {
                            item(key = "h-asks") { FeinesSection(tr(lang, "app.feines.sec.waiting"), asks.size) }
                            item(key = "asks") { WindAskCards(vm, lang, Sea, busy = false) }
                        }
                        if (paused.isNotEmpty()) {
                            item(key = "h-paused") { FeinesSection(tr(lang, "app.feines.sec.paused"), paused.size) }
                            items(paused, key = { "p-" + it.id }) { t ->
                                FeinaRow(lang, t, onFile = { f -> file = t to f }, onThread = { openThread(t) }, onRemove = { removing = t })
                            }
                        }
                        if (running.isNotEmpty()) {
                            item(key = "h-now") { FeinesSection(tr(lang, "app.feines.sec.now"), running.size) }
                            items(running, key = { "r-" + it.id }) { t ->
                                FeinaCard(lang, t, winds.firstOrNull { it.name == t.agents.firstOrNull() },
                                    onFile = { f -> file = t to f }, onThread = { openThread(t) })
                            }
                        }
                        if (programat.isNotEmpty()) {
                            item(key = "h-sched") { FeinesSection(tr(lang, "app.feines.sec.scheduled"), programat.size) }
                            items(programat, key = { "a-" + it.id }) { a ->
                                Box(Modifier.padding(horizontal = 16.dp, vertical = 4.dp)) {
                                    WindAutomationRow(lang, a, showWind = true, winds = winds, onAction = { item, action -> vm.automationAction(item, action, "") })
                                }
                            }
                        }
                        item(key = "h-done") { FeinesSection(tr(lang, "app.feines.sec.done"), done.size) }
                        if (done.isEmpty()) item(key = "done-empty") {
                            Text(tr(lang, "app.feines.doneEmpty"), color = Muted, fontSize = GregalSize.small, lineHeight = 18.sp,
                                modifier = Modifier.padding(horizontal = 20.dp, vertical = 4.dp))
                        }
                        items(done, key = { "d-" + it.id }) { t ->
                            FeinaRow(lang, t, onFile = { f -> file = t to f }, onThread = { openThread(t) }, onRemove = { removing = t })
                        }
                    }
                }
            }
        }
    }
    file?.let { (t, f) -> FeinaFileDialog(vm, lang, t, f) { file = null } }
    removing?.let { t ->
        AlertDialog(
            onDismissRequest = { removing = null },
            title = { Text(tr(lang, "app.feines.removeTitle")) },
            text = { Text(tr(lang, "app.feines.removeAsk", oneLine(t.task, 80)), color = Muted) },
            confirmButton = {
                TextButton(onClick = { vm.removeWindTask(t); removing = null }, modifier = Modifier.testTag("feina-remove-confirm")) {
                    Text(tr(lang, "app.feines.remove"), color = Red)
                }
            },
            dismissButton = { TextButton(onClick = { removing = null }) { Text(tr(lang, "act.cancel"), color = Muted) } },
        )
    }
}

@Composable
internal fun FeinesSection(title: String, count: Int) {
    Row(Modifier.fillMaxWidth().padding(start = 20.dp, end = 20.dp, top = 18.dp, bottom = 6.dp), verticalAlignment = Alignment.CenterVertically) {
        Text(title, color = Muted, fontSize = GregalSize.small, fontWeight = FontWeight.SemiBold)
        if (count > 0) {
            Spacer(Modifier.width(8.dp))
            Box(Modifier.clip(RoundedCornerShape(50)).background(Sea).padding(horizontal = 7.dp, vertical = 1.dp)) {
                Text(count.toString(), color = OnSea, fontSize = GregalSize.label, fontWeight = FontWeight.Bold)
            }
        }
    }
}

/**
 * Una feina en marxa, com al web (136): una targeta del color de qui la porta, amb la seva cara, el títol i
 * «En marxa»; en tocar-la s'obre al lloc amb els fitxers que n'han sortit i el fil.
 */
@Composable
internal fun FeinaCard(lang: String, t: WindTask, owner: Wind?, onFile: (String) -> Unit, onThread: () -> Unit) {
    var open by rememberSaveable(t.id) { mutableStateOf(false) }
    val color = owner?.let { Color(it.argb) } ?: Sea
    val shape = RoundedCornerShape(18.dp)
    val motion = windMotionEnabled()
    val participants = t.agents.distinct().filter(String::isNotBlank)
    val detail = t.detail.trim()
    val files = t.files.distinct()
    val expandable = files.isNotEmpty() || t.thread.isNotBlank() || detail.isNotEmpty() || participants.size > 1
    val expanded = expandable && open
    val angle by androidx.compose.animation.core.animateFloatAsState(
        if (expanded) 180f else 0f, androidx.compose.animation.core.tween(if (motion) 180 else 0), label = "task-expand")
    Column(Modifier.padding(horizontal = 16.dp, vertical = 4.dp).fillMaxWidth().clip(shape).background(color.copy(alpha = .09f))
        .border(1.dp, color.copy(alpha = .28f), shape)
        .then(if (motion) Modifier.animateContentSize() else Modifier).testTag("feina-card")) {
        val action = if (lang == "en") {
            if (expanded) "Hide details" else "Show details"
        } else if (expanded) "Amaga els detalls" else "Mostra els detalls"
        Row(Modifier.fillMaxWidth().then(if (expandable) Modifier.clickable(
            role = androidx.compose.ui.semantics.Role.Button, onClickLabel = action) { open = !open } else Modifier)
            .padding(14.dp).testTag("feina-card-head"),
            verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            WindFace(size = 36, mood = WindMood.WORKING, accent = color, style = owner?.faceStyle ?: WindStyle())
            Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                    Box(Modifier.size(7.dp).background(Sea, RoundedCornerShape(50)))
                    Text(tr(lang, "app.feines.st.running"), color = Sea, fontSize = GregalSize.caption, fontWeight = FontWeight.SemiBold)
                }
                Text(t.task, color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold,
                    maxLines = if (expanded || !expandable) Int.MAX_VALUE else 3, overflow = TextOverflow.Ellipsis)
                val updated = if (t.updated > 0) programatHora(java.time.Instant.ofEpochMilli(t.updated).toString(), lang = lang) else null
                val who = if (expanded) participants.joinToString(" · ") else owner?.name ?: participants.firstOrNull()
                val meta = listOfNotNull(who?.takeIf(String::isNotBlank), updated).joinToString(" · ")
                if (meta.isNotBlank()) Text(meta, color = Muted, fontSize = GregalSize.caption,
                    maxLines = if (expanded) Int.MAX_VALUE else 1, overflow = TextOverflow.Ellipsis)
            }
            if (expandable) Icon(Icons.Rounded.ExpandMore, null, tint = Muted, modifier = Modifier.rotate(angle))
        }
        if (expanded) {
            if (detail.isNotEmpty()) Text(stripMdInline(detail), color = Ink, style = GregalType.chatBody,
                modifier = Modifier.padding(start = 16.dp, end = 16.dp, bottom = 12.dp))
            if (files.isNotEmpty() || t.thread.isNotBlank()) Row(Modifier.padding(horizontal = 12.dp)
                .padding(bottom = 10.dp).horizontalScroll(rememberScrollState()),
                horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                if (t.thread.isNotBlank()) AssistChip(onClick = onThread, label = { Text(tr(lang, "app.feines.thread"), fontSize = GregalSize.caption) })
                files.forEach { f ->
                    AssistChip(onClick = { onFile(f) }, label = { Text(f.substringAfterLast('/'), fontSize = GregalSize.caption, maxLines = 1) })
                }
            }
        }
    }
}

@Composable
private fun FeinaRow(lang: String, t: WindTask, onFile: (String) -> Unit, onThread: () -> Unit, onRemove: () -> Unit = {}) {
    val (label, color) = when (val state = t.displayStatus) {
        "running" -> tr(lang, "app.feines.st.running") to Sea
        "blocked", "budget", "stuck", "waiting" -> tr(lang, "app.feines.st.$state") to Sand
        // Verd i vermell de la paleta: els fixos d'abans no es llegien sobre el tema clar.
        "done" -> tr(lang, "app.feines.st.done") to Green
        "interrupted" -> tr(lang, "app.feines.st.interrupted") to Sand
        "cancelled" -> tr(lang, "app.feines.st.cancelled") to Muted
        else -> tr(lang, "app.feines.st.failed") to Red
    }
    Column(Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 10.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            if (t.running && !t.paused) {
                CircularProgressIndicator(Modifier.size(12.dp), color = color, strokeWidth = 2.dp)
                Spacer(Modifier.width(6.dp))
            }
            Text(label, color = color, fontSize = GregalSize.caption, fontWeight = FontWeight.SemiBold)
            Spacer(Modifier.width(8.dp))
            Text(programatHora(java.time.Instant.ofEpochMilli(t.updated).toString(), lang = lang),
                color = Muted, fontSize = GregalSize.caption, maxLines = 1, modifier = Modifier.weight(1f))
            // Una feina que ja no treballa es pot treure del tauler (sobretot les fallades).
            if (!t.running) IconButton(onClick = onRemove, modifier = Modifier.size(32.dp).testTag("feina-remove")) {
                Icon(Icons.Rounded.Close, tr(lang, "app.feines.remove") + ": " + t.task, tint = Muted, modifier = Modifier.size(18.dp))
            }
        }
        Spacer(Modifier.height(3.dp))
        Text(t.task, color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold, maxLines = 3, overflow = TextOverflow.Ellipsis)
        if (t.agents.isNotEmpty()) {
            Text(t.agents.joinToString(" · "), color = Muted, fontSize = GregalSize.caption, maxLines = 1)
        }
        val text = t.detail
        if (text.isNotBlank()) {
            Spacer(Modifier.height(4.dp))
            Text(stripMdInline(text).replace(Regex("\\s+"), " ").trim(), color = Muted, fontSize = GregalSize.small,
                maxLines = 3, overflow = TextOverflow.Ellipsis, lineHeight = 18.sp)
        }
        if (t.files.isNotEmpty() || t.thread.isNotBlank()) {
            Spacer(Modifier.height(6.dp))
            Row(Modifier.horizontalScroll(rememberScrollState()), horizontalArrangement = Arrangement.spacedBy(6.dp)) {
                t.files.take(8).forEach { f ->
                    AssistChip(onClick = { onFile(f) }, label = { Text(f.substringAfterLast('/'), fontSize = GregalSize.caption, maxLines = 1) })
                }
                if (t.thread.isNotBlank()) {
                    AssistChip(onClick = onThread, label = { Text(tr(lang, "app.feines.thread"), fontSize = GregalSize.caption) })
                }
            }
        }
        HorizontalDivider(Modifier.padding(top = 10.dp), color = Line.copy(alpha = .5f))
    }
}

/**
 * Obre un fitxer de la feina: una web es mostra com a web (el que ha fet el
 * vent, sense accés a l'app ni als fitxers del mòbil); la resta, en text.
 */
@SuppressLint("SetJavaScriptEnabled")
@Composable
private fun FeinaFileDialog(vm: GregalViewModel, lang: String, t: WindTask, file: String, onDismiss: () -> Unit) {
    var content by remember { mutableStateOf<String?>(null) }
    var err by remember { mutableStateOf<String?>(null) }
    LaunchedEffect(t.id, file) {
        vm.readTaskFile(t.pathOf(file)) { text, error -> content = text; err = error }
    }
    val html = file.endsWith(".html", true) || file.endsWith(".htm", true)
    GregalDialog(onDismissRequest = onDismiss, properties = DialogProperties(usePlatformDefaultWidth = false)) {
        Surface(shape = MaterialTheme.shapes.large, color = MaterialTheme.colorScheme.background) {
            Column(Modifier.fillMaxWidth().fillMaxHeight(0.92f).padding(top = 12.dp)) {
                Row(Modifier.fillMaxWidth().padding(horizontal = 16.dp), verticalAlignment = Alignment.CenterVertically) {
                    Text(file.substringAfterLast('/'), color = Ink, fontWeight = FontWeight.Bold, fontSize = GregalSize.large,
                        maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f))
                    IconButton(onClick = onDismiss, modifier = Modifier.semantics { contentDescription = tr(lang, "btn.close") }) { Text("✕", color = Muted, fontSize = GregalSize.large) }
                }
                val c = content
                when {
                    err != null -> Text(err.orEmpty(), color = Muted, modifier = Modifier.padding(20.dp))
                    c == null -> Box(Modifier.fillMaxSize(), contentAlignment = Alignment.Center) { CircularProgressIndicator(color = Sea) }
                    html -> AndroidView(
                        modifier = Modifier.fillMaxSize(),
                        factory = { ctx ->
                            WebView(ctx).apply {
                                settings.javaScriptEnabled = true
                                settings.allowFileAccess = false
                                settings.allowContentAccess = false
                                settings.mixedContentMode = WebSettings.MIXED_CONTENT_NEVER_ALLOW
                                webViewClient = WebViewClient()
                                // Mentre es pinta, blanc com una pàgina (no negre).
                                setBackgroundColor(android.graphics.Color.WHITE)
                                loadDataWithBaseURL("about:blank", c, "text/html", "utf-8", null)
                            }
                        },
                    )
                    else -> Text(c, color = Ink, fontFamily = FontFamily.Monospace, fontSize = GregalSize.caption,
                        modifier = Modifier.fillMaxSize().verticalScroll(rememberScrollState())
                            .horizontalScroll(rememberScrollState()).padding(16.dp))
                }
            }
        }
    }
}
