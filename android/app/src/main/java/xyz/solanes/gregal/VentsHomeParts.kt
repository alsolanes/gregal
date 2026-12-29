package xyz.solanes.gregal

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.MenuBook
import androidx.compose.material.icons.automirrored.rounded.ShowChart
import androidx.compose.material.icons.rounded.BugReport
import androidx.compose.material.icons.rounded.CalendarMonth
import androidx.compose.material.icons.rounded.ChevronRight
import androidx.compose.material.icons.rounded.Code
import androidx.compose.material.icons.rounded.FitnessCenter
import androidx.compose.material.icons.rounded.Flight
import androidx.compose.material.icons.rounded.Groups
import androidx.compose.material.icons.rounded.LocalShipping
import androidx.compose.material.icons.rounded.Memory
import androidx.compose.material.icons.rounded.Movie
import androidx.compose.material.icons.rounded.MusicNote
import androidx.compose.material.icons.rounded.Palette
import androidx.compose.material.icons.rounded.Psychology
import androidx.compose.material.icons.rounded.RateReview
import androidx.compose.material.icons.rounded.Restaurant
import androidx.compose.material.icons.rounded.Savings
import androidx.compose.material.icons.rounded.Science
import androidx.compose.material.icons.rounded.Security
import androidx.compose.material.icons.rounded.ShoppingBag
import androidx.compose.material.icons.rounded.SportsSoccer
import androidx.compose.material.icons.rounded.Storage
import androidx.compose.material.icons.rounded.Timeline
import androidx.compose.material.icons.rounded.Verified
import androidx.compose.material.icons.rounded.WbSunny
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.lerp
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.material.icons.rounded.ChatBubbleOutline

// Peces de la portada dels Vents: abans la llista quedava sota el selector
// mòbil/servidor, la seva explicació, la tira de personatges i tres accessos.

/** Hora de la còpia en paraules curtes («avui 14:32»). */
internal fun offlineCopyWhen(lang: String, ms: Long): String =
    if (ms <= 0L) "" else automationWhen(lang, java.time.Instant.ofEpochMilli(ms).atZone(java.time.ZoneId.systemDefault()).toOffsetDateTime().toString())

/** Estat del servidor: si respon, o que veus la còpia del mòbil i què espera a sortir. */
@Composable
internal fun WhereStatus(vm: GregalViewModel, lang: String) {
    val offline by vm.offline.collectAsState()
    val outbox by vm.outbox.collectAsState()
    val copyAt by vm.offlineCopyAt.collectAsState()
    val server = vm.savedServerName().ifBlank { tr(lang, "app.where.server") }
    Column(Modifier.fillMaxWidth().padding(horizontal = 22.dp), verticalArrangement = Arrangement.spacedBy(6.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Box(Modifier.size(9.dp).clip(CircleShape).background(if (offline) Sand else Green))
            Text(server, color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold, maxLines = 1, overflow = TextOverflow.Ellipsis)
            Text(tr(lang, if (offline) "app.offline.state" else "app.offline.online"), color = Muted, fontSize = GregalSize.small)
        }
        if (offline) {
            val whenText = offlineCopyWhen(lang, copyAt)
            Text(if (whenText.isBlank()) tr(lang, "app.offline.copy") else tr(lang, "app.offline.copyAt", whenText),
                color = Muted, fontSize = GregalSize.small, lineHeight = 18.sp)
            if (outbox.isNotEmpty()) Text(tr(lang, "app.offline.queued", outbox.size), color = Ink, fontSize = GregalSize.small)
            TextButton(onClick = { vm.retryServerNow() }, contentPadding = PaddingValues(horizontal = 0.dp)) {
                Text(tr(lang, "app.offline.retry"), color = Sea, fontWeight = FontWeight.SemiBold)
            }
        } else {
            Text(tr(lang, "app.where.serverHint"), color = Muted, fontSize = GregalSize.small, lineHeight = 18.sp)
        }
    }
}

/** El Ventet, fixat a dalt de les converses: l'últim que ha dit i si té novetats. */
@Composable
internal fun VentetRow(lang: String, ui: GregalViewModel.CapUi, summary: ConvoSummary?, onClick: () -> Unit) {
    val st = ui.state
    val last = st.history.lastOrNull { it.text.isNotBlank() }
    val preview = when {
        ui.busy -> tr(lang, "app.cap.thinking")
        ui.pending != null -> ui.pending.decision.reply
        st.briefCount > 0 && st.brief.isNotBlank() -> st.brief
        last != null -> (if (last.from == "user") tr(lang, "app.vents.you") + ": " else "") + last.text
        summary != null && summary.text.isNotBlank() -> summary.text
        else -> tr(lang, "app.cap.role")
    }
    val ts = last?.ts?.let { msgMillis(it) }?.takeIf { it > 0 } ?: summary?.ts ?: 0L
    Box(Modifier.testTag("ventet-row")) {
        ConversationRow(st.name, stripMdInline(preview).replace(Regex("\\s+"), " ").trim(), Color(st.argb), st.faceStyle,
            busy = ui.busy,
            mood = when {
                ui.busy -> WindMood.THINKING
                ui.pending != null || st.briefCount > 0 -> WindMood.NEWS
                else -> null
            },
            timestamp = ts, onClick = onClick, lang = lang)
    }
}

/** Feina en marxa: una sola línia, i només quan n'hi ha. */
@Composable
internal fun RunningWorkLine(lang: String, running: Int, onClick: () -> Unit) {
    Row(
        Modifier.fillMaxWidth().clickable(
            onClick = onClick,
            onClickLabel = tr(lang, "app.vents.openWork"),
        ).padding(horizontal = 20.dp, vertical = 10.dp)
            .semantics {
                role = Role.Button
                contentDescription = tr(lang, "app.feines.runningLine", running)
            }.testTag("running-work"),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        CircularProgressIndicator(Modifier.size(16.dp), color = Sea, strokeWidth = 2.dp)
        Text(tr(lang, "app.feines.runningLine", running), color = Ink, fontSize = GregalSize.body, modifier = Modifier.weight(1f))
        Icon(Icons.Rounded.ChevronRight, contentDescription = null, tint = Muted, modifier = Modifier.size(20.dp))
    }
}

/** Una fila del directori: el vent, el seu ofici i «Parla-hi». */
@Composable
internal fun DirectoryRow(lang: String, w: Wind, onProfile: () -> Unit, onSkills: (() -> Unit)? = null, counts: ShelfCounts? = null, onTalk: () -> Unit) {
    // L'ofici per al lector de pantalla: el rol si n'hi ha, l'especialitat
    // traduida si el vent no en porta.
    val trade = windRoleLabel(lang, w)
    Row(
        Modifier.fillMaxWidth().clickable(
            onClick = onProfile,
            onClickLabel = tr(lang, "app.vents.openProfile"),
        ).padding(horizontal = 16.dp, vertical = 4.dp)
            .semantics {
                role = Role.Button
                contentDescription = w.name + if (trade.isBlank()) "" else ": $trade"
            }.testTag("dir-${w.id}"),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        // Keep a single portrait in the directory. Switching sheets during a fling
        // would invalidate every visible row and evict portraits from the cache.
        CompositionLocalProvider(LocalWindMotion provides false) {
            WindHalo(Color(w.argb), w.faceStyle, size = 52, online = false, showKit = true)
        }
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(3.dp)) {
            Text(w.name, color = Ink, fontSize = 19.sp, fontWeight = FontWeight.Bold, maxLines = 1, overflow = TextOverflow.Ellipsis)
            if (trade.isNotBlank()) WindRolePill(lang, w, plain = true)
            else if (counts == null || counts.skills == 0) Text(if (lang == "en") "Custom wind" else "Vent propi",
                fontSize = GregalSize.small, color = Muted)
            if (counts != null && counts.skills + counts.drafts > 0) {
                val label = listOfNotNull(
                    if (counts.skills > 0) (if (counts.skills == 1) "1 skill" else "${counts.skills} skills") else null,
                    if (counts.drafts > 0) (if (lang == "en") "${counts.drafts} to review" else "${counts.drafts} per revisar") else null
                ).joinToString(" · ")
                Text(label, color = if (counts.drafts > 0) Sea else Muted, fontSize = GregalSize.caption)
            }
        }
        if (onSkills != null) androidx.compose.material3.IconButton(
            onClick = onSkills, modifier = Modifier.testTag("skills-" + w.id)
        ) {
            Icon(Icons.AutoMirrored.Rounded.MenuBook, if (lang == "ca") "Skills de " + w.name else w.name + " skills", tint = Muted)
        }
        androidx.compose.material3.IconButton(onClick = onTalk) {
            Icon(Icons.Rounded.ChatBubbleOutline, tr(lang, "app.vents.talkToNamed", w.name), tint = Muted)
        }
    }
    androidx.compose.material3.HorizontalDivider(Modifier.padding(start = 90.dp, end = 16.dp), color = Ink.copy(alpha = .09f))
}

/** La icona de la pastilla per a cada kit de les mascotes (`windKits`); null si el vent no en duu. */
internal fun windKitIcon(kit: String): ImageVector? = when (kit) {
    "shopping" -> Icons.Rounded.ShoppingBag
    "books" -> Icons.AutoMirrored.Rounded.MenuBook
    "sports" -> Icons.Rounded.SportsSoccer
    "music" -> Icons.Rounded.MusicNote
    "organisation" -> Icons.Rounded.CalendarMonth
    "quality" -> Icons.Rounded.Verified
    "regression" -> Icons.AutoMirrored.Rounded.ShowChart
    "ml" -> Icons.Rounded.Psychology
    "timeseries" -> Icons.Rounded.Timeline
    "research" -> Icons.Rounded.Science
    "tech" -> Icons.Rounded.Memory
    "review" -> Icons.Rounded.RateReview
    "ux" -> Icons.Rounded.Palette
    "frontend" -> Icons.Rounded.Code
    "backend" -> Icons.Rounded.Storage
    "testing" -> Icons.Rounded.BugReport
    "security" -> Icons.Rounded.Security
    "delivery" -> Icons.Rounded.LocalShipping
    "cooking" -> Icons.Rounded.Restaurant
    "weather" -> Icons.Rounded.WbSunny
    "travel" -> Icons.Rounded.Flight
    "fitness" -> Icons.Rounded.FitnessCenter
    "finance" -> Icons.Rounded.Savings
    "movies" -> Icons.Rounded.Movie
    else -> null
}

private val roleIntro = setOf(
    "el", "la", "els", "les", "un", "una", "uns", "unes", "teu", "teva", "teus", "teves",
    "meu", "meva", "meus", "meves", "de", "del", "per", "a", "i", "soc", "sóc",
    "the", "an", "your", "my", "and", "of", "for", "tu", "mi", "los", "las", "soy",
)
private val roleWord = Regex("""[\p{L}\p{N}][\p{L}\p{M}\p{N}·+#-]*""")
private val roleElision = Regex("""(?i)\b[ld]['’]""")

/** Una paraula a la capçalera. El directori i la cerca conserven el rol complet. */
internal fun chatRoleLabel(lang: String, wind: Wind): String {
    val label = windRoleLabel(lang, wind).replace(roleElision, "")
    val word = roleWord.findAll(label).map { it.value.trimEnd('-') }
        .firstOrNull { it.lowercase() !in roleIntro } ?: return ""
    return word.replaceFirstChar { it.titlecase() }
}

/** Etiquetes curtes dels oficis del paquet (claus de `windKits`), en català i anglès. */
private val tradeLabelsCa = mapOf(
    "shopping" to "compres", "books" to "llibres", "sports" to "esports", "music" to "música",
    "organisation" to "organització", "quality" to "qualitat", "regression" to "regressions",
    "ml" to "aprenentatge automàtic", "timeseries" to "sèries temporals", "research" to "recerca",
    "tech" to "tecnologia", "review" to "revisió", "ux" to "UX", "frontend" to "frontend",
    "backend" to "backend", "testing" to "testeig", "security" to "seguretat", "delivery" to "entregues",
    "cooking" to "cuina", "weather" to "el temps", "travel" to "viatges", "fitness" to "forma física",
    "finance" to "finances", "movies" to "pel·lícules",
)

private val tradeLabelsEn = mapOf(
    "shopping" to "shopping", "books" to "books", "sports" to "sports", "music" to "music",
    "organisation" to "organisation", "quality" to "quality", "regression" to "regression",
    "ml" to "machine learning", "timeseries" to "time series", "research" to "research",
    "tech" to "tech", "review" to "review", "ux" to "UX", "frontend" to "frontend",
    "backend" to "backend", "testing" to "testing", "security" to "security", "delivery" to "delivery",
    "cooking" to "cooking", "weather" to "weather", "travel" to "travel", "fitness" to "fitness",
    "finance" to "finance", "movies" to "movies",
)

/**
 * L'ofici d'un vent dit amb paraules, per a la pastilla. Mana el `role` que
 * escriu la gent; si el vent no en té (els del paquet que només porten
 * l'especialitat), es tradueix la clau de l'especialitat o, si no, la del kit.
 */
internal fun windRoleLabel(lang: String, wind: Wind): String {
    val rol = wind.role.trim()
    if (rol.isNotBlank()) return rol
    val key = wind.specialty.trim().ifBlank { wind.kit.trim() }
    if (key.isBlank()) return ""
    return (if (lang.startsWith("en")) tradeLabelsEn else tradeLabelsCa)[key] ?: key
}

/**
 * La pastilla de l'ofici al costat del nom, com `.tag` a la maqueta: el `role`
 * tenyit amb el color del vent i el text mig color mig tinta, perquè es llegeixi
 * en tots dos temes. Es talla amb «…» abans d'empènyer el nom fora de la fila.
 * Si el vent no té `role`, l'ofici surt de l'especialitat o del kit traduïts.
 */
@Composable
internal fun WindRolePill(lang: String, wind: Wind, modifier: Modifier = Modifier, plain: Boolean = false) {
    val label = windRoleLabel(lang, wind)
    if (label.isBlank()) return
    val accent = Color(wind.argb)
    val tint = lerp(accent, Ink, .5f)
    Row(
        modifier.heightIn(min = 20.dp).then(if (plain) Modifier else
            Modifier.clip(RoundedCornerShape(6.dp)).background(accent.copy(alpha = .18f)).padding(horizontal = 7.dp)).testTag("role-pill"),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        windKitIcon(wind.faceStyle.kit)?.let { Icon(it, null, tint = tint, modifier = Modifier.size(12.dp).testTag("role-pill-icon")) }
        Text(label, color = if (plain) Muted else tint, fontSize = if (plain) 15.sp else GregalSize.label, lineHeight = if (plain) 19.sp else 14.sp, fontWeight = if (plain) FontWeight.Normal else FontWeight.Medium,
            maxLines = if (plain) 2 else 1, overflow = TextOverflow.Ellipsis)
    }
}
