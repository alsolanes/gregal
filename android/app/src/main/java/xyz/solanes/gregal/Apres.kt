package xyz.solanes.gregal

import androidx.compose.animation.animateContentSize
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.BookmarkAdded
import androidx.compose.material.icons.rounded.ExpandLess
import androidx.compose.material.icons.rounded.ExpandMore
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.window.DialogProperties
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.json.JSONArray
import org.json.JSONObject

/**
 * Aprèn les teves preferències (com dots i Duet), i ho diu: «Memòria actualitzada»
 * al fil quan aprèn alguna cosa d'un torn, i «Què sap de tu» amb tot el que
 * saben la memòria personal i la de cada vent, per oblidar-ne cada cosa
 * (internal/web/winds_apres.go). La web fa el mateix a memoryRow i apresView.
 */
data class ApresGroup(val wind: String, val name: String, val notes: List<String>)

private val noFact = setOf("", "none", "null", "nil", "n/a", "no durable facts", "no durable facts about the user",
    "nothing to remember", "cap fet durador", "res a recordar")
private val bareNumbers = Regex("""\[[\d,\s]*\]""")
private val spaceRun = Regex("""\s+""")

/** Previously cached notices, including an old server's "- None", are not facts about someone. */
internal fun visibleWindFacts(lines: List<String>): List<String> = lines.filterNot { line ->
    val marker = line.trim { it.isWhitespace() || it in "-*•_`'\"«»“”‘’.,:;!?…()[]{}<>~" }
    bareNumbers.matches(line.trim()) || marker.lowercase().replace(spaceRun, " ") in noFact
}

fun GregalApi.getApres(): List<ApresGroup> {
    val o = get("/api/winds/apres")
    fun list(a: JSONArray?) = a?.let { arr -> (0 until arr.length()).map { arr.optString(it).trim() }.filter { it.isNotEmpty() } }.orEmpty()
    val out = mutableListOf<ApresGroup>()
    list(o.optJSONArray("personal")).takeIf { it.isNotEmpty() }?.let { out += ApresGroup("", "", it) }
    val winds = o.optJSONArray("winds") ?: JSONArray()
    for (i in 0 until winds.length()) {
        val w = winds.optJSONObject(i) ?: continue
        val notes = visibleWindFacts(list(w.optJSONArray("notes")))
        if (notes.isNotEmpty()) out += ApresGroup(w.optString("id"), w.optString("name"), notes)
    }
    return out
}

internal suspend fun Conn.forgetWindFacts(wind: String, facts: List<String>): Boolean =
    withContext(Dispatchers.IO) {
        try { api().forgetApres(wind, facts) }
        catch (e: kotlinx.coroutines.CancellationException) { throw e }
        catch (_: Exception) { false }
    }

fun GregalApi.forgetApres(wind: String, facts: List<String>): Boolean =
    post("/api/winds/apres", JSONObject().put("wind", wind).put("all", JSONArray(facts))).optBoolean("ok", false)

internal fun apresCopy(lang: String, key: String, name: String = ""): String {
    val en = lang == "en"
    return when (key) {
        "title" -> if (en) "What it knows about you" else "Què sap de tu"
        "help" -> if (en) "What Gregal and the team have learned about you over time. They use it to get things right; forget anything here."
            else "El que Gregal i l'equip han après de tu amb el temps. Ho fan servir per encertar-la; aquí pots oblidar el que vulguis."
        "personal" -> if (en) "About you" else "Sobre tu"
        "personalSub" -> if (en) "All the winds use this." else "Ho fan servir tots els vents."
        "windSub" -> if (en) "What $name knows." else "El que en sap $name."
        "empty" -> if (en) "It has not learned anything about you yet. The more you talk, the better it gets."
            else "Encara no ha après res de tu. Com més hi parlis, més t'encertarà."
        "remember" -> if (en) "Memory updated" else "Memòria actualitzada"
        "forget" -> if (en) "Forget it" else "Oblida-ho"
        "forgotten" -> if (en) "Forgotten." else "Oblidat."
        "forgetFailed" -> if (en) "Could not confirm removal. Check the memory and try again."
            else "No s’ha pogut confirmar que s’hagi esborrat. Revisa la memòria i torna-ho a provar."
        "error" -> if (en) "Could not load it." else "No s'ha pogut carregar."
        else -> key
    }
}

/**
 * L'avís al fil quan aprèn alguna cosa: una sola línia discreta
 * («Memòria actualitzada · …») que no interromp la conversa. Un toc la
 * desplega amb cada cosa apresa i «Oblida-ho». Abans era una targeta sencera
 * amb la llista i el botó sempre a la vista.
 */
@Composable
internal fun MemoryNotice(lang: String, raw: List<String>, onForget: suspend (List<String>) -> Boolean) {
    val facts = remember(raw) { visibleWindFacts(raw) }
    if (facts.isEmpty()) return
    val scope = rememberCoroutineScope()
    var saving by remember(facts) { mutableStateOf(false) }
    var failed by remember(facts) { mutableStateOf(false) }
    var forgot by remember(facts) { mutableStateOf(false) }
    var open by remember(facts) { mutableStateOf(false) }
    val shape = GregalShape.small
    Column(
        // Alineada amb el text de la resposta (que ja no porta bombolla ni sagnat).
        Modifier.padding(top = 2.dp, bottom = 6.dp).widthIn(max = GregalChat.readingMax).clip(shape)
            .background(if (open) Superficie else androidx.compose.ui.graphics.Color.Transparent)
            .then(if (open) Modifier.border(1.dp, Line, shape) else Modifier)
            .animateContentSize().testTag("memory-notice"),
    ) {
        Row(
            Modifier.heightIn(min = 32.dp).clickable(enabled = !forgot && !saving, role = Role.Button,
                onClickLabel = if (open) (if (lang == "en") "Hide" else "Amaga") else (if (lang == "en") "Show" else "Mostra")) { open = !open }
                .padding(horizontal = 10.dp, vertical = 4.dp).testTag("memory-toggle"),
            verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp),
        ) {
            Icon(Icons.Rounded.BookmarkAdded, null, tint = Sea, modifier = Modifier.size(14.dp))
            Text(apresCopy(lang, "remember"), color = Muted, fontWeight = FontWeight.Medium, style = GregalType.caption)
            if (!open) Text(
                if (forgot) apresCopy(lang, "forgotten") else facts.joinToString(" · "),
                color = Faint, style = GregalType.caption, maxLines = 1, overflow = TextOverflow.Ellipsis,
                modifier = Modifier.weight(1f, fill = false),
            )
            if (!forgot) Icon(if (open) Icons.Rounded.ExpandLess else Icons.Rounded.ExpandMore, null, tint = Faint, modifier = Modifier.size(16.dp))
        }
        if (open) Column(Modifier.padding(start = 30.dp, end = 4.dp, bottom = 2.dp)) {
            if (forgot) Text(apresCopy(lang, "forgotten"), color = Muted, style = GregalType.bodySmall, modifier = Modifier.padding(bottom = 10.dp))
            else {
                facts.forEach { Text(it, color = Tinta, style = GregalType.bodySmall, modifier = Modifier.padding(vertical = 2.dp)) }
                if (failed) Text(apresCopy(lang, "forgetFailed"), color = MaterialTheme.colorScheme.error, style = GregalType.bodySmall)
                TextButton(enabled = !saving, onClick = {
                    saving = true
                    failed = false
                    scope.launch {
                        forgot = onForget(facts)
                        failed = !forgot
                        open = !forgot
                        saving = false
                    }
                }, modifier = Modifier.testTag("memory-forget"),
                    contentPadding = PaddingValues(horizontal = 0.dp)) {
                    Text(apresCopy(lang, "forget"), color = Sea, fontSize = GregalSize.small)
                }
            }
        }
    }
}

@Composable
internal fun ApresDialog(conn: Conn, lang: String, onDismiss: () -> Unit) {
    var groups by remember(conn) { mutableStateOf<List<ApresGroup>?>(null) }
    var pending by remember(conn) { mutableStateOf(false) }
    var failed by remember(conn) { mutableStateOf(false) }
    var error by remember { mutableStateOf(false) }
    val scope = rememberCoroutineScope()
    LaunchedEffect(conn) {
        groups = try { withContext(Dispatchers.IO) { conn.api().getApres() } } catch (e: Exception) {
            if (e is kotlinx.coroutines.CancellationException) throw e
            error = true; null
        }
    }
    GregalDialog(onDismissRequest = onDismiss, properties = DialogProperties(usePlatformDefaultWidth = false)) {
        Surface(shape = MaterialTheme.shapes.large, color = MaterialTheme.colorScheme.background) {
            Column(Modifier.fillMaxWidth().fillMaxHeight(0.9f).padding(top = 16.dp).testTag("apres-dialog")) {
                Row(Modifier.fillMaxWidth().padding(horizontal = 20.dp), verticalAlignment = Alignment.CenterVertically) {
                    Text(apresCopy(lang, "title"), color = Ink, fontWeight = FontWeight.Bold, fontSize = GregalSize.large, modifier = Modifier.weight(1f))
                    IconButton(onClick = onDismiss, modifier = Modifier.semantics { contentDescription = if (lang == "en") "Close" else "Tanca" }) { Text("✕", color = Muted, fontSize = GregalSize.large) }
                }
                Column(Modifier.verticalScroll(rememberScrollState()).padding(horizontal = 16.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(12.dp)) {
                    Text(apresCopy(lang, "help"), color = Muted, fontSize = GregalSize.small, lineHeight = 18.sp, modifier = Modifier.padding(horizontal = 4.dp))
                    if (failed) Text(apresCopy(lang, "forgetFailed"), color = MaterialTheme.colorScheme.error, style = GregalType.bodySmall)
                    val g = groups
                    when {
                        g != null -> ApresContent(lang, g, enabled = !pending) { wind, fact ->
                            if (!pending) {
                                pending = true
                                failed = false
                                scope.launch {
                                    if (conn.forgetWindFacts(wind, listOf(fact))) {
                                        groups = g.map { if (it.wind == wind) it.copy(notes = it.notes - fact) else it }.filter { it.notes.isNotEmpty() }
                                    } else failed = true
                                    pending = false
                                }
                            }
                        }
                        error -> Text(apresCopy(lang, "error"), color = Muted, fontSize = GregalSize.body)
                        else -> CircularProgressIndicator(Modifier.size(24.dp))
                    }
                }
            }
        }
    }
}

/** Els grups (personal i per vent), amb ✕ per oblidar. Pura (ApresTest). */
@Composable
internal fun ApresContent(lang: String, groups: List<ApresGroup>, enabled: Boolean = true, onForget: (wind: String, fact: String) -> Unit) {
    if (groups.isEmpty()) { Text(apresCopy(lang, "empty"), color = Muted, fontSize = GregalSize.body); return }
    for (g in groups) {
        Column(
            Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(SuperficieAlta).border(1.dp, Line, RoundedCornerShape(14.dp)).padding(14.dp),
            verticalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            Text(if (g.wind.isEmpty()) apresCopy(lang, "personal") else g.name, color = Ink, fontWeight = FontWeight.SemiBold, fontSize = GregalSize.body)
            Text(if (g.wind.isEmpty()) apresCopy(lang, "personalSub") else apresCopy(lang, "windSub", g.name), color = Muted, fontSize = GregalSize.caption)
            g.notes.forEachIndexed { i, n ->
                Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(10.dp)).background(Ink.copy(alpha = 0.05f)).padding(start = 12.dp),
                    verticalAlignment = Alignment.CenterVertically) {
                    Text(n, color = Ink, fontSize = GregalSize.body, modifier = Modifier.weight(1f).padding(vertical = 8.dp))
                    Box(Modifier.size(48.dp).semantics { role = Role.Button; contentDescription = apresCopy(lang, "forget") + ": " + n }
                        .clickable(enabled = enabled) { onForget(g.wind, n) }.testTag("apres-x-${g.wind}-$i"), contentAlignment = Alignment.Center) {
                        Text("✕", color = Muted, fontSize = GregalSize.body)
                    }
                }
            }
        }
    }
}
