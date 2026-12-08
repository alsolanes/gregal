package xyz.solanes.gregal

import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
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
import androidx.compose.ui.graphics.TransformOrigin
import androidx.compose.ui.graphics.graphicsLayer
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

// Peces de la portada dels Vents: abans la llista quedava sota el selector
// mòbil/servidor, la seva explicació, la tira de personatges i tres accessos.

/**
 * On treballen els vents, en petit a la capçalera. Amb servidor és un estat,
 * no un selector: el nom del servidor i si respon; sense connexió, «còpia»
 * i quants missatges esperen. Tocar-lo obre el detall (i, a part, el canvi).
 */
@Composable
internal fun WhereChip(vm: GregalViewModel, lang: String, onClick: () -> Unit) {
    val conn by vm.conn.collectAsState()
    val reach by vm.serverReach.collectAsState()
    val switching by vm.switchingWhere.collectAsState()
    val offline by vm.offline.collectAsState()
    val outbox by vm.outbox.collectAsState()
    val onServer = !conn.local
    // La provabilitat del servidor només es mira mentre es veu la portada.
    LifecyclePoll(onServer) { while (true) { vm.checkServerReach(); kotlinx.coroutines.delay(60_000) } }
    val server = vm.savedServerName().ifBlank { tr(lang, "app.where.server") }
    val label = when {
        !onServer -> tr(lang, "app.where.phoneShort")
        offline && outbox.isNotEmpty() -> tr(lang, "app.offline.chipQueued", outbox.size)
        offline -> tr(lang, "app.offline.chip")
        else -> server
    }
    val dot = when {
        !onServer && !switching -> Muted
        offline && !switching -> Sand
        else -> reachDot(reach, switching)
    }
    // 40 dp d'alt (abans 32): és un control, no una etiqueta.
    Row(
        Modifier.padding(end = 2.dp).heightIn(min = 40.dp).clip(GregalShape.pill).background(SuperficieAlta.copy(alpha = .55f))
            .clickable(onClick = onClick).padding(horizontal = 12.dp, vertical = 6.dp).widthIn(max = 150.dp)
            .semantics { contentDescription = tr(lang, "app.where.title") + ": " + label }.testTag("where-chip"),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(6.dp),
    ) {
        Box(Modifier.size(8.dp).clip(CircleShape).background(dot))
        Text(label, color = Ink, fontSize = GregalSize.small, maxLines = 1, overflow = TextOverflow.Ellipsis)
    }
}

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

/**
 * El diàleg de la xapa. Amb servidor, primer l'estat; canviar al mòbil
 * queda a sota, plegat: és rar i no s'hi ha de caure per error.
 */
@Composable
internal fun WhereDialog(vm: GregalViewModel, lang: String, onClose: () -> Unit) {
    val conn by vm.conn.collectAsState()
    var showSwitch by remember { mutableStateOf(conn.local) }
    GregalDialog(onDismissRequest = onClose) {
        Surface(shape = RoundedCornerShape(24.dp), color = Superficie) {
            Column(Modifier.padding(vertical = 18.dp), verticalArrangement = Arrangement.spacedBy(10.dp)) {
                Text(tr(lang, "app.where.title"), color = Ink, fontSize = GregalSize.large, fontWeight = FontWeight.Bold,
                    modifier = Modifier.padding(horizontal = 22.dp))
                if (!conn.local) WhereStatus(vm, lang)
                if (showSwitch) WhereSwitch(vm, lang)
                Row(Modifier.fillMaxWidth().padding(horizontal = 12.dp), horizontalArrangement = Arrangement.SpaceBetween,
                    verticalAlignment = Alignment.CenterVertically) {
                    if (!showSwitch) TextButton(onClick = { showSwitch = true }) {
                        Text(tr(lang, "app.where.change"), color = Muted, fontSize = GregalSize.small)
                    } else Spacer(Modifier.width(1.dp))
                    TextButton(onClick = onClose) { Text(tr(lang, "app.cap.close"), color = Sea) }
                }
            }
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
internal fun DirectoryRow(lang: String, w: Wind, onProfile: () -> Unit, onTalk: () -> Unit) {
    // L'ofici per al lector de pantalla: el rol si n'hi ha, l'especialitat
    // traduida si el vent no en porta.
    val trade = windRoleLabel(lang, w)
    Row(
        Modifier.fillMaxWidth().clickable(
            onClick = onProfile,
            onClickLabel = tr(lang, "app.vents.openProfile"),
        ).padding(horizontal = 16.dp, vertical = 10.dp)
            .semantics {
                role = Role.Button
                contentDescription = w.name + if (trade.isBlank()) "" else ": $trade"
            }.testTag("dir-${w.id}"),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        WindHalo(Color(w.argb), w.faceStyle, size = 44, online = false, showKit = true)
        // El nom es mesura primer: la pastilla es queda amb el que sobra.
        Row(Modifier.weight(1f), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Text(w.name, color = Ink, fontSize = GregalSize.large, fontWeight = FontWeight.SemiBold, maxLines = 1, overflow = TextOverflow.Ellipsis)
            WindRolePill(lang, w)
        }
        OutlinedButton(
            onClick = onTalk,
            contentPadding = PaddingValues(horizontal = 14.dp, vertical = 6.dp),
            modifier = Modifier.semantics { contentDescription = tr(lang, "app.vents.talkToNamed", w.name) },
        ) {
            Text(tr(lang, "app.vents.talk"), color = Ink, fontSize = GregalSize.body)
        }
    }
}

/**
 * Els teus vents, a dalt de la portada: com les apps de companys, la cara és
 * el que reconeixes. Un toc obre la conversa amb aquell vent; qui té novetats
 * ho diu amb la cara i el nom destacat. «Tots» porta al directori.
 */
@Composable
internal fun HomeFacesRow(
    lang: String, winds: List<Wind>, news: Set<String>, busy: Set<String>,
    onTalk: (Wind) -> Unit, onAll: () -> Unit,
) {
    if (winds.isEmpty()) return
    androidx.compose.foundation.lazy.LazyRow(
        Modifier.fillMaxWidth().padding(top = 6.dp).testTag("home-faces"),
        contentPadding = PaddingValues(horizontal = 12.dp),
        horizontalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        items(winds.size, key = { winds[it].id }) { i ->
            val w = winds[i]
            val fresh = w.id in news
            Column(
                Modifier.width(72.dp).clip(RoundedCornerShape(18.dp)).clickable { onTalk(w) }
                    .semantics(mergeDescendants = true) { role = Role.Button; contentDescription = w.name }
                    .padding(vertical = 6.dp).testTag("home-face-${w.id}"),
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.spacedBy(2.dp),
            ) {
                WindHalo(Color(w.argb), w.faceStyle, size = 46,
                    mood = when { w.id in busy -> WindMood.THINKING; fresh -> WindMood.NEWS; else -> WindMood.IDLE },
                    online = false)
                Text(w.name, color = if (fresh) Ink else Muted, fontSize = GregalSize.caption,
                    fontWeight = if (fresh) FontWeight.SemiBold else FontWeight.Medium,
                    maxLines = 1, overflow = TextOverflow.Ellipsis)
            }
        }
        item(key = "all") {
            Column(
                Modifier.width(72.dp).clip(RoundedCornerShape(18.dp)).clickable(onClick = onAll)
                    .semantics(mergeDescendants = true) { role = Role.Button }
                    .padding(vertical = 6.dp).testTag("home-faces-all"),
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.spacedBy(2.dp),
            ) {
                Box(Modifier.size(60.dp), contentAlignment = Alignment.Center) {
                    Box(Modifier.size(46.dp).clip(CircleShape).background(SuperficieAlta), contentAlignment = Alignment.Center) {
                        Icon(Icons.Rounded.Groups, null, tint = Ink, modifier = Modifier.size(22.dp))
                    }
                }
                Text(tr(lang, "app.vents.homeAll"), color = Muted, fontSize = GregalSize.caption, fontWeight = FontWeight.Medium, maxLines = 1)
            }
        }
    }
}

/** El vent escriu: els punts, a l'esquerra com un missatge seu. La cara és la del xat, una de sola (109). */
@Composable
internal fun WindTypingBubble(lang: String, wind: Wind, accent: Color,
                                /** Què està fent ara («Cercant al web…»). Aquí i enlloc més. */
                                label: String? = null,
                                /** El vent a qui pregunta ara (163): la seva cara va al costat de l'etiqueta. */
                                asking: Wind? = null) {
    Row(
        Modifier.padding(vertical = 4.dp)
            .semantics(mergeDescendants = true) { contentDescription = tr(lang, "app.company.windThinking", wind.name) }
            .testTag("wind-typing"),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        // La bombolla respira mentre el vent hi pensa; l'escala va a la capa, no recompon la fila.
        val breath = if (windMotionEnabled()) rememberInfiniteTransition(label = "typing-breath").animateFloat(
            initialValue = 0f, targetValue = 1f, label = "breath",
            animationSpec = infiniteRepeatable(tween(1300, easing = FastOutSlowInEasing), RepeatMode.Reverse)) else null
        Box(
            Modifier.graphicsLayer {
                val b = breath?.value ?: 0f
                transformOrigin = TransformOrigin(0f, .5f)
                scaleX = 1f + .035f * b
                scaleY = scaleX
            }.clip(RoundedCornerShape(18.dp)).background(accent.copy(alpha = .16f))
                .padding(horizontal = 14.dp, vertical = 12.dp),
        ) {
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                TypingDots(accent)
                // L'acció en marxa, al costat dels punts: un sol lloc per
                // «què està fent» (la capçalera i la franja ja no ho diuen).
                if (asking != null) WindFace(size = 18, accent = Color(asking.argb), style = asking.faceStyle,
                    modifier = Modifier.testTag("wind-asking-face"))
                if (!label.isNullOrBlank()) Text(label, color = accent.copy(alpha = .85f), style = GregalType.caption, maxLines = 1)
            }
        }
    }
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
internal fun WindRolePill(lang: String, wind: Wind, modifier: Modifier = Modifier) {
    val label = windRoleLabel(lang, wind)
    if (label.isBlank()) return
    val accent = Color(wind.argb)
    val tint = lerp(accent, Ink, .5f)
    Row(
        modifier.heightIn(min = 20.dp).clip(RoundedCornerShape(6.dp)).background(accent.copy(alpha = .18f))
            .padding(horizontal = 7.dp).testTag("role-pill"),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        windKitIcon(wind.faceStyle.kit)?.let { Icon(it, null, tint = tint, modifier = Modifier.size(12.dp).testTag("role-pill-icon")) }
        Text(label, color = tint, fontSize = GregalSize.label, lineHeight = 14.sp, fontWeight = FontWeight.Medium,
            maxLines = 1, overflow = TextOverflow.Ellipsis)
    }
}
