package xyz.solanes.gregal

import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.EnterTransition
import androidx.compose.animation.ExitTransition
import androidx.compose.animation.SizeTransform
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.scaleIn
import androidx.compose.animation.scaleOut
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutVertically
import androidx.compose.animation.togetherWith
import androidx.compose.animation.core.LinearOutSlowInEasing
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.snap
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.animation.core.LinearEasing
import androidx.compose.runtime.withFrameMillis
import kotlinx.coroutines.delay
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.isSpecified
import androidx.compose.ui.graphics.TransformOrigin
import kotlin.math.PI
import kotlin.math.sin
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.material3.IconButton
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.AllInclusive
import androidx.compose.material.icons.rounded.ExpandMore
import androidx.compose.material.icons.rounded.AltRoute
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.ui.layout.onSizeChanged
import androidx.compose.material.icons.rounded.OpenInFull
import androidx.compose.material.icons.rounded.CloseFullscreen
import androidx.compose.material.icons.rounded.GraphicEq
import androidx.compose.material.icons.rounded.History
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.automirrored.rounded.KeyboardArrowRight
import androidx.compose.material.icons.rounded.Build
import androidx.compose.material.icons.rounded.Computer
import androidx.compose.material.icons.rounded.Code
import androidx.compose.material.icons.rounded.CloudUpload
import androidx.compose.material.icons.rounded.Menu
import androidx.compose.material.icons.rounded.AutoAwesome
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.Edit
import androidx.compose.material.icons.rounded.ArrowUpward
import androidx.compose.material.icons.rounded.Mic
import androidx.compose.material.icons.rounded.AutoStories
import androidx.compose.material.icons.rounded.Description
import androidx.compose.material.icons.rounded.Image
import androidx.compose.material.icons.rounded.FolderOpen
import androidx.compose.material.icons.rounded.Lock
import androidx.compose.material.icons.rounded.LockOpen
import androidx.compose.material.icons.rounded.MoreHoriz
import androidx.compose.material.icons.rounded.Stop
import androidx.compose.material.icons.rounded.Forum
import androidx.compose.material.icons.rounded.Person
import androidx.compose.material.icons.rounded.Bolt
import androidx.compose.material.icons.rounded.Wallpaper
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.layout.positionInRoot
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawWithContent
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.CompositingStrategy
import androidx.compose.ui.graphics.BlendMode
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.graphics.compositeOver
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/** Same compact chrome for direct and group conversations. No invented online status. */
@Composable
internal fun VentsChatHeader(
    lang: String, title: String, subtitle: String, accent: Color, style: WindStyle,
    mood: WindMood, faces: List<Wind> = emptyList(), onBack: () -> Unit, onProfile: () -> Unit,
    onWiki: (() -> Unit)? = null,
    /** Sessions (fils) d'aquest vent: «…» → llista de converses. */
    onSessions: (() -> Unit)? = null,
    /** Quan hi ha on continuar (mòbil + servidor desat), el «…» obre menú en comptes d'anar directe al perfil. */
    onTransfer: (() -> Unit)? = null,
    /** Capçalera del fil personal: avatar de 38 dp centrat amb el nom a sota i
     *  botons rodons de 36 dp (target de 44) a banda i banda. */
    centered: Boolean = false,
    /** L'ordinador de l'assistent (dreta), quan n'hi ha. */
    onComputer: (() -> Unit)? = null,
    /** A la portada el botó de l'esquerra obre el menú (no torna enrere). */
    menu: Boolean = false,
    /** Portada de Gregal: només la cara, petita i flotant, sense nom ni fons (B14). */
    compact: Boolean = false,
    /** El vent del xat (l'ofici ja no hi va en pastilla: el nom i l'estat, com als assistents de referència). */
    wind: Wind? = null,
    /** Xat d'un vent: la cara no és aquí sinó un forat on hi vola la del xat (109), que és una de sola. */
    faceSlot: Modifier? = null,
    recovering: Boolean = false,
    /** «Fons del xat» al «…» (WindChatLook.kt). */
    onWallpaper: (() -> Unit)? = null,
    /** «Tasca persistent» al «…»: obre Feina → Persistent amb el que hi ha escrit. */
    onPersistent: (() -> Unit)? = null,
    /** «Treballa sol» al «…» (WindAutonomy.kt); [autonomous] diu si ja hi és. */
    autonomous: Boolean = false,
    onAutonomy: (() -> Unit)? = null,
    /** El permís d'Actua (el mateix per a tots els xats), al «…»: edicions, només
     *  lectura… Abans era una fila del «+» del compositor, que hi anava ple. */
    access: String? = null,
    onPerm: (() -> Unit)? = null,
    onTasks: (() -> Unit)? = null,
    onCode: (() -> Unit)? = null,
    onMaintenance: (() -> Unit)? = null,
    modifier: Modifier = Modifier,
) {
    if (centered) {
        CenteredChatHeader(lang, title, subtitle, accent, style, mood, faces, onBack, onProfile, onComputer,
            onWiki, onSessions, onTransfer, menu, compact)
        return
    }
    val primary = if (LocalPal.current.dark) ChatMint else Sea
    Box(modifier.fillMaxWidth().padding(horizontal = 6.dp, vertical = 4.dp).testTag("chat-header")) {
        IconButton(onClick = onBack, modifier = Modifier.align(Alignment.CenterStart)) {
            Icon(Icons.AutoMirrored.Rounded.ArrowBack, tr(lang, "app.vents.back"), tint = Ink)
        }
        Column(Modifier.align(Alignment.Center).padding(horizontal = if (onTasks != null) 96.dp else 48.dp)
            .clip(GregalShape.card).clickable(onClick = onProfile, role = Role.Button)
            .padding(horizontal = 4.dp).testTag("chat-header-pill"),
            horizontalAlignment = Alignment.CenterHorizontally) {
            if (faceSlot != null) Box(faceSlot.height(44.dp).testTag("chat-header-face"))
            else if (wind != null) WindFace(size = 42, accent = accent, style = style, mood = mood, clay = true, plain = true)
            else HeaderPortraits(accent, style, 38, mood, faces)
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(title, color = Ink, fontSize = 17.sp, lineHeight = 20.sp, fontWeight = FontWeight.SemiBold,
                    maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f, fill = false))
                if (autonomous) Icon(Icons.Rounded.Bolt, tr(lang, "app.autonomous.menu"), tint = Sand,
                    modifier = Modifier.size(16.dp).testTag("chat-header-autonomous"))
            }
            val role = wind?.let { windRoleLabel(lang, it).substringBefore(' ').trimEnd(',', ':') }.orEmpty()
            if (recovering || wind == null) {
                if (subtitle.isNotBlank()) Text(subtitle, color = Muted, fontSize = 12.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
            } else if (role.isNotBlank()) {
                Text(role, color = primary, fontSize = 11.sp, lineHeight = 14.sp, fontWeight = FontWeight.Medium,
                    maxLines = 1, overflow = TextOverflow.Ellipsis,
                    modifier = Modifier.padding(top = 3.dp).background(primary.copy(alpha = .14f), CircleShape)
                        .padding(horizontal = 8.dp, vertical = 2.dp).testTag("role-pill"))
            }
        }
        Row(Modifier.align(Alignment.CenterEnd)) {
            if (onTasks != null) {
                IconButton(onClick = onTasks, modifier = Modifier.testTag("chat-activity")) {
                    Icon(Icons.Rounded.History, if (lang == "en") "Activity and long tasks" else "Activitat i tasques llargues",
                        tint = Ink, modifier = Modifier.size(22.dp))
                }
            }
            if (onCode != null || onWiki != null || onSessions != null || onTransfer != null || onComputer != null || onWallpaper != null || onAutonomy != null || onPerm != null) {
                var more by remember { mutableStateOf(false) }
                Box {
                    IconButton(onClick = { more = true }, modifier = Modifier.testTag("chat-more")) {
                        Icon(Icons.Rounded.MoreHoriz, tr(lang, "app.vents.more"), tint = Ink)
                    }
                    ChatActionsMenu(lang, more, { more = false }, onProfile, title, accent, style,
                        onSessions = onSessions, onWiki = onWiki, onComputer = onComputer, onWallpaper = onWallpaper,
                        autonomous = autonomous, onAutonomy = onAutonomy, access = access, onPerm = onPerm,
                        onTransfer = onTransfer, onCode = onCode, onPersistent = onPersistent, onMaintenance = onMaintenance)
                }
            }
        }
    }
}

/**
 * El «…» d'un xat, per a tots els vents (i la portada): qui és, les converses i
 * com treballa. El que es fa servir de tant en tant queda a «Més opcions».
 */
@Composable
internal fun ChatActionsMenu(
    lang: String, expanded: Boolean, onDismiss: () -> Unit,
    onProfile: () -> Unit,
    name: String = "", accent: Color = Sea, style: WindStyle = WindStyle(),
    onSessions: (() -> Unit)? = null,
    onWiki: (() -> Unit)? = null,
    onComputer: (() -> Unit)? = null,
    onWallpaper: (() -> Unit)? = null,
    autonomous: Boolean = false,
    onAutonomy: (() -> Unit)? = null,
    access: String? = null,
    onPerm: (() -> Unit)? = null,
    onPersistent: (() -> Unit)? = null,
    onTransfer: (() -> Unit)? = null,
    onCode: (() -> Unit)? = null,
    onMaintenance: (() -> Unit)? = null,
) = GregalMenu(expanded, onDismiss) {
    if (onCode != null) ModeSwitcher(lang, AppArea.Vents, ventsDot = false, onSelect = { area ->
        onDismiss()
        if (area == AppArea.Code) onCode()
    }, modifier = Modifier.fillMaxWidth().padding(horizontal = 22.dp, vertical = 4.dp).testTag("chat-mode-switch"))
    // Les files tanquen el menú elles mateixes.
    ChatActionsItems(lang, onDismiss, onProfile, name, accent, style, onSessions, onWiki, onComputer, onWallpaper,
        autonomous, onAutonomy, access, onPerm, onPersistent, onTransfer, onMaintenance)
}

/** Les files del «…» (a part del full, per poder-les provar i retratar). */
@Composable
internal fun ChatActionsItems(
    lang: String, close: () -> Unit,
    onProfile: () -> Unit,
    name: String = "", accent: Color = Sea, style: WindStyle = WindStyle(),
    onSessions: (() -> Unit)? = null,
    onWiki: (() -> Unit)? = null,
    onComputer: (() -> Unit)? = null,
    onWallpaper: (() -> Unit)? = null,
    autonomous: Boolean = false,
    onAutonomy: (() -> Unit)? = null,
    access: String? = null,
    onPerm: (() -> Unit)? = null,
    onPersistent: (() -> Unit)? = null,
    onTransfer: (() -> Unit)? = null,
    onMaintenance: (() -> Unit)? = null,
) {
    val en = lang == "en"
    GregalMenuItem(name.ifBlank { tr(lang, "app.vents.menu.profile") }, { close(); onProfile() },
        help = if (name.isBlank()) null else if (en) "Profile, memory and tasks" else "Perfil, memòria i tasques",
        icon = Icons.Rounded.Person,
        leading = if (name.isBlank()) null else ({ WindFace(size = 40, accent = accent, style = style) }))
    if (onSessions != null) GregalMenuItem(tr(lang, "app.vents.menu.threads"), { close(); onSessions() }, icon = Icons.Rounded.Forum)
    // Una feina gran que corre al servidor fins que passa la revisió (com el «Persistent» del compositor web).
    if (onPersistent != null) GregalMenuItem(tr(lang, "app.persistent.menu"), { close(); onPersistent() }, icon = Icons.Rounded.AllInclusive,
        modifier = Modifier.testTag("chat-menu-persistent"))
    val perm = onPerm != null && access != null
    if (onAutonomy != null || perm) MenuDivider()
    if (onPerm != null && access != null) GregalMenuItem(tr(lang, "app.perm.menu"), { close(); onPerm() },
        icon = if (access == "full") Icons.Rounded.LockOpen else Icons.Rounded.Lock,
        value = tr(lang, "app.perm." + access + "Short"),
        modifier = Modifier.testTag("chat-menu-perm"))
    if (onAutonomy != null) GregalMenuItem(tr(lang, "app.autonomous.menu"), { close(); onAutonomy() }, icon = Icons.Rounded.Bolt,
        help = if (en) "In all chats with this Wind" else "A tots els xats amb aquest vent",
        toggle = autonomous, tone = if (autonomous) MenuTone.Warning else MenuTone.Normal,
        modifier = Modifier.testTag("chat-menu-autonomous"))
    if (onWiki == null && onComputer == null && onWallpaper == null && onTransfer == null && onMaintenance == null) return
    MenuDivider()
    var more by remember { mutableStateOf(false) }
    if (!more) {
        GregalMenuItem(if (en) "More options" else "Més opcions", { more = true }, icon = Icons.Rounded.MoreHoriz,
            modifier = Modifier.testTag("chat-menu-more"))
        return
    }
    if (onWallpaper != null) GregalMenuItem(tr(lang, "app.look.wallpaperMenu"), { close(); onWallpaper() },
        icon = Icons.Rounded.Wallpaper, modifier = Modifier.testTag("chat-menu-wallpaper"))
    if (onWiki != null) GregalMenuItem(tr(lang, "app.vents.menu.wiki"), { close(); onWiki() }, icon = Icons.Rounded.AutoStories)
    if (onComputer != null) GregalMenuItem(tr(lang, "app.computer.name"), { close(); onComputer() }, icon = Icons.Rounded.Computer)
    if (onMaintenance != null) GregalMenuItem(if (en) "PC maintenance" else "Manteniment del PC",
        { close(); onMaintenance() }, icon = Icons.Rounded.Build,
        help = if (en) "Only for this task" else "Només per a aquesta feina",
        modifier = Modifier.testTag("chat-maintenance"))
    if (onTransfer != null) GregalMenuItem(tr(lang, "app.vents.transferToServer"), { close(); onTransfer() }, icon = Icons.Rounded.CloudUpload)
}

/** Alçada de la capçalera flotant del xat: el fil hi deixa aquest marge a dalt. */
internal val ChatHeaderInset = 62.dp

/** Measure only the portion covering the messages. With an IME or large type, the whole
 * stack can scroll, including the first line of a long approval and its decision buttons. */
@Composable
internal fun BoxScope.WindChatDock(
    header: androidx.compose.ui.unit.Dp, onHeight: (Int) -> Unit, content: @Composable ColumnScope.() -> Unit,
) {
    val scroll = rememberScrollState()
    Column(Modifier.align(Alignment.BottomCenter).fillMaxWidth()
        .padding(top = maxOf(header, ChatHeaderInset)).onSizeChanged { onHeight(it.height) }
        .verticalScroll(scroll, reverseScrolling = true).testTag("wind-chat-dock"), content = content)
}

internal val ChatMint = Color(0xFF9AE8CE)
internal val ChatPetrol = Color(0xFF04191C)

internal fun Modifier.chatEdges(header: androidx.compose.ui.unit.Dp, footer: androidx.compose.ui.unit.Dp): Modifier =
    graphicsLayer { compositingStrategy = CompositingStrategy.Offscreen }.drawWithContent {
        drawContent()
        val top = header.toPx()
        val bottom = footer.toPx()
        val feather = minOf(16.dp.toPx(), ((size.height - top - bottom) / 4).coerceAtLeast(0f))
        val end = top + feather
        drawRect(Brush.verticalGradient(0f to Color.Transparent, .64f to Color.Transparent,
            .80f to Color.Black.copy(alpha = .10f), 1f to Color.Black, endY = end),
            size = Size(size.width, end), blendMode = BlendMode.DstIn)
        if (bottom > 0) {
            val start = size.height - bottom - feather
            drawRect(Brush.verticalGradient(0f to Color.Black, .35f to Color.Black.copy(alpha = .25f),
                .68f to Color.Black.copy(alpha = .07f), 1f to Color.Transparent, startY = start, endY = size.height),
                topLeft = Offset(0f, start), size = Size(size.width, bottom + feather), blendMode = BlendMode.DstIn)
        }
    }

/** El fons de la conversa d'un vent: la superfície amb un vel suau del seu color. */
internal fun windWash(accent: Color, surface: Color): Color = accent.copy(alpha = 0.06f).compositeOver(surface)

/** La teva bombolla, als Vents i a Codi: un vel de tinta (10 % en fosc, 6 % en clar);
 *  la superfície alta en fosc gairebé no es distingia del fons del xat. */
internal fun userBubbleColor(pal: GregalPalette): Color = pal.ink.copy(alpha = if (pal.dark) .10f else .06f)

/** Les bombolles del vent, tenyides del seu color com els punts d'escriure (16 %). */
internal fun windBubbleColor(accent: Color, background: Color): Color = accent.copy(alpha = 0.16f).compositeOver(background)

/** El nom del vent sobre les seves respostes: el seu color barrejat (40 %) amb la tinta, perquè es llegeixi en tots els temes. */
internal fun windNameColor(accent: Color, ink: Color): Color = androidx.compose.ui.graphics.lerp(ink, accent, 0.4f)

/**
 * Qui parla, al principi d'una ratxa de respostes: el nom petit amb el color del
 * vent i, en una conversa en grup ([face]), la seva cara al costat. Les respostes
 * són text corrent, sense bombolla; el color del vent és aquí i als accents.
 */
@Composable
internal fun WindByline(name: String, accent: Color, face: Wind? = null, onClick: (() -> Unit)? = null, modifier: Modifier = Modifier) {
    Row(modifier.padding(top = 2.dp)
        .then(if (onClick != null) Modifier.heightIn(min = 32.dp).clickable(onClick = onClick) else Modifier)
        .testTag("wind-byline"),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        if (face != null) WindFace(size = 24, accent = Color(face.argb), style = face.faceStyle, modifier = Modifier.testTag("speaker-" + face.id))
        Text(name, color = windNameColor(accent, Ink), style = GregalType.bodySmall, fontWeight = FontWeight.SemiBold, maxLines = 1,
            overflow = TextOverflow.Ellipsis)
    }
}

/**
 * L'estat del vent a la capçalera, la mateixa regla que el web: t'espera (té
 * una pregunta per a tu, encara que el torn segueixi), treballant, fet (el torn
 * ha acabat i encara no has escrit ni has sortit) o res. Torna la clau del text.
 */
internal fun windChatState(windId: String, busy: Set<String>, asks: List<GregalApi.WindAsk>, done: Boolean, failed: Boolean = false,
    background: Boolean = false): String? = when {
    asks.any { it.wind == windId } -> "winds.state.waiting"
    windId in busy -> "winds.state.working"
    // Un encàrrec seu corre en segon pla: no és «Fet» encara que el torn en directe hagi acabat.
    background -> "winds.state.background"
    // Un torn que ha acabat amb «Torn interromput» no està fet.
    done && !failed -> "winds.state.done"
    else -> null
}

/** Mida (dp) a què es dibuixa el vent del xat; a la capçalera s'escala a [WindHeaderFace] (l'aura de feina hi cap sencera). */
internal const val WindPresenceSize = 72

/**
 * L'humor del vent de la cantonada segons [windChatState]: treballant sempre és
 * un humor de feina (el que diu el flux en directe, si ho és) perquè hi surti l'aura.
 */
internal fun windPresenceMood(state: String?, live: WindMood?): WindMood = when (state) {
    "winds.state.working" -> live?.takeIf { it in windWorkMoods } ?: WindMood.WORKING
    "winds.state.background" -> WindMood.WORKING
    "winds.state.waiting" -> WindMood.WAITING
    "winds.state.done" -> WindMood.DONE
    else -> WindMood.IDLE
}

/** L'humor del vent del xat mentre llegeix en veu alta: parla, si no és enmig d'una feina o esperant-te. */
internal fun windSpeakingMood(mood: WindMood, reading: Boolean): WindMood =
    if (reading && mood !in windWorkMoods && mood != WindMood.WAITING) WindMood.TALKING else mood

/** Quant (ms) es manté com a mínim un humor de feina: canviar d'eina cada pocs segons no reinicia la cara. */
internal const val WindMoodHoldMs = 1200L

/** L'humor que es veu: un de feina es queda [WindMoodHoldMs] abans de deixar pas al següent. El rellotge és qui el crida. */
internal class WindMoodHold(private var shown: WindMood, private var since: Long) {
    private var wanted = shown

    fun at(now: Long, want: WindMood): WindMood {
        wanted = want
        if (want != shown && (shown !in windWorkMoods || now - since >= WindMoodHoldMs)) { shown = want; since = now }
        return shown
    }

    /** Quant falta perquè surti l'humor que espera; 0 si no n'espera cap. */
    fun waitFor(now: Long): Long = if (wanted == shown) 0L else (since + WindMoodHoldMs - now).coerceAtLeast(0L)
}

@Composable
private fun rememberHeldMood(mood: WindMood): WindMood {
    val hold = remember { WindMoodHold(mood, 0L) }
    var shown by remember { mutableStateOf(mood) }
    LaunchedEffect(mood) {
        // El temps dels fotogrames: a les proves és el rellotge virtual.
        var now = withFrameMillis { it }
        shown = hold.at(now, mood)
        while (hold.waitFor(now) > 0L) {
            delay(hold.waitFor(now))
            now = withFrameMillis { it }
            shown = hold.at(now, mood)
        }
    }
    return shown
}

/** El que passa al xat i el vent nota amb el cos (128 al web). */
internal enum class WindEvent { SENT, APPROVED, DECLINED, REPLY, FAILED }

/** Com hi reacciona el vent: assenteix, s'hi acosta o fa que no. */
internal enum class WindReaction { NOD, LEAN, SHAKE }

internal fun windReaction(event: WindEvent): WindReaction = when (event) {
    WindEvent.SENT, WindEvent.APPROVED -> WindReaction.NOD
    WindEvent.REPLY -> WindReaction.LEAN
    WindEvent.FAILED, WindEvent.DECLINED -> WindReaction.SHAKE
}

/** Com ha acabat un torn, pel seu últim missatge; null si l'has aturat abans que respongués. */
internal fun windTurnEvent(msgs: List<GregalViewModel.PetMsg>): WindEvent? {
    val last = msgs.lastOrNull { it.kind != "memory" } ?: return null
    return when {
        last.kind == "error" -> WindEvent.FAILED
        last.from == "user" || last.streaming || last.parcial -> null
        else -> WindEvent.REPLY
    }
}

/** On seu el vent al seu xat (a l'arrel): la conversa i el forat de la capçalera, al costat del nom. */
internal class WindPerch {
    var root by mutableStateOf(Offset.Unspecified)
    var header by mutableStateOf(Offset.Unspecified)
    /** La reacció en marxa, de 0 a 1 en 0,9 s; a 1 el vent és quiet. */
    val act = Animatable(1f)
    var reaction by mutableStateOf(WindReaction.NOD)
        private set

    suspend fun react(kind: WindReaction) {
        reaction = kind
        act.snapTo(0f)
        act.animateTo(1f, tween(900, easing = LinearEasing))
    }
}

/**
 * El vent del xat, un de sol (109), assegut a la capçalera al costat del nom.
 * Abans vivia a la cantonada de baix i volava amunt en pujar pel fil: tapava
 * l'última resposta i els botons de resposta ràpida, i reservava una franja
 * buida sobre el camp. Ara és sempre al mateix lloc, on la mirada ja hi va,
 * i hi fa el que fa el vent: l'humor del torn (pensa, treballa, acaba) i les
 * reaccions (assenteix, s'hi acosta, fa que no). Una sola cara moguda a la
 * capa: cap fotograma recompon la cara ni el xat.
 */
@Composable
internal fun BoxScope.WindPresence(perch: WindPerch, mood: WindMood, accent: Color, style: WindStyle,
    label: String, hidden: Boolean, onClick: () -> Unit) {
    val motion = windMotionEnabled()
    // Vida: mentre et llegeix una resposta en veu alta, parla (la boca es mou amb les paraules).
    val reading by VentsSpeaker.speaking.collectAsState()
    val held = rememberHeldMood(mood)
    WindFace(size = WindPresenceSize, mood = windSpeakingMood(held, reading != null), accent = accent, style = style, plain = true, tappable = true,
        onClick = onClick, clay = true, shrugs = false,
        modifier = Modifier.align(Alignment.TopStart).graphicsLayer {
            val root = perch.root
            val header = perch.header
            if (hidden || !root.isSpecified || !header.isSpecified) { alpha = 0f; return@graphicsLayer }
            // La cara de la capçalera fa 38 dp al mig del forat de 44.
            transformOrigin = TransformOrigin(0f, 0f)
            translationX = header.x + 3.dp.toPx() - root.x
            translationY = header.y + 3.dp.toPx() - root.y
            scaleX = WindHeaderFace.toFloat() / WindPresenceSize
            scaleY = scaleX
        }.graphicsLayer {
            // La reacció, a una capa pròpia que gira des dels peus; l'esclat de la resposta el fa la cara en passar a DONE.
            val n = perch.act.value
            if (!motion || n >= 1f) return@graphicsLayer
            transformOrigin = TransformOrigin(.5f, 1f)
            // Tres cops que s'apaguen: amunt i avall per assentir, de costat per fer que no (103).
            val swing = sin(n * 6f * PI.toFloat()) * (1f - n) * 7.dp.toPx()
            when (perch.reaction) {
                WindReaction.NOD -> translationY = swing
                // Un saltet cap al fil, una mica més gran, i torna: la resposta acaba d'arribar.
                WindReaction.LEAN -> {
                    val lean = sin(PI.toFloat() * n)
                    translationY = -8.dp.toPx() * lean
                    rotationZ = -6f * sin(2f * PI.toFloat() * n) * (1f - n)
                    scaleX = 1f + .12f * lean
                    scaleY = 1f + .12f * lean
                }
                WindReaction.SHAKE -> translationX = swing
            }
        }.semantics { contentDescription = label }.testTag("wind-presence"))
}

/** Els retrats comparteixen una fila, sense cercles ni comptadors al damunt. */
@Composable
private fun HeaderPortraits(accent: Color, style: WindStyle, size: Int, mood: WindMood, faces: List<Wind>) {
    val side = if (faces.size > 1) 24 else size
    Row(verticalAlignment = Alignment.CenterVertically) {
        WindFace(size = side, accent = accent, style = style, mood = mood, plain = true)
        faces.drop(1).take(2).forEach {
            WindFace(size = side, accent = Color(it.argb), style = it.faceStyle, plain = true)
        }
    }
}

/** Mida (dp) de la cara a la capçalera del xat. */
internal const val WindHeaderFace = 38

@Composable
internal fun ChatCircleButton(icon: androidx.compose.ui.graphics.vector.ImageVector, label: String,
    modifier: Modifier = Modifier, onClick: () -> Unit) {
    // Target tàctil sencer (44 dp) però un cercle visible de 36 amb un fons suau, sense vora:
    // els de 44 amb contorn semblaven botons d'una app genèrica.
    Box(
        modifier.minimumInteractiveComponentSize().size(GregalChat.control).clip(CircleShape)
            .clickable(onClickLabel = label, role = Role.Button, onClick = onClick)
            .semantics { contentDescription = label },
        contentAlignment = Alignment.Center,
    ) {
        Box(Modifier.size(ChatControlVisual).floatingPill(), contentAlignment = Alignment.Center) {
            Icon(icon, null, tint = Ink, modifier = Modifier.size(18.dp))
        }
    }
}

/**
 * La capçalera del fil personal: tornar a l'esquerra, l'avatar centrat amb el
 * nom (15 sp) a sota i, a la dreta, l'ordinador o el «…» si n'hi ha. Les dues
 * bandes fan el mateix ample perquè la cara quedi centrada de debò. El
 * subtítol només surt amb feina real («Preparant l'itinerari»).
 */
@Composable
private fun CenteredChatHeader(
    lang: String, title: String, subtitle: String, accent: Color, style: WindStyle, mood: WindMood,
    faces: List<Wind>, onBack: () -> Unit, onProfile: () -> Unit, onComputer: (() -> Unit)?,
    onWiki: (() -> Unit)?, onSessions: (() -> Unit)?, onTransfer: (() -> Unit)?,
    menu: Boolean = false,
    compact: Boolean = false,
) {
    Row(
        Modifier.fillMaxWidth()
            .padding(horizontal = 8.dp, vertical = if (compact) 2.dp else 4.dp).testTag("chat-header-centered"),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(Modifier.width(52.dp), contentAlignment = Alignment.CenterStart) {
            if (menu) ChatCircleButton(Icons.Rounded.Menu, tr(lang, "app.nav.menu"), Modifier.testTag("home-menu"), onClick = onBack)
            else ChatCircleButton(Icons.AutoMirrored.Rounded.ArrowBack, tr(lang, "app.vents.back"), onClick = onBack)
        }
        Column(
            Modifier.weight(1f).clip(GregalShape.card).clickable(onClick = onProfile, role = Role.Button)
                .padding(vertical = 2.dp),
            horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.spacedBy(2.dp),
        ) {
            HeaderPortraits(accent, style, if (compact) 42 else GregalChat.headerAvatar + 8, mood, faces)
            if (!compact) Text(title, color = Ink, fontSize = GregalSize.small, lineHeight = 17.sp, fontWeight = FontWeight.SemiBold,
                maxLines = 1, overflow = TextOverflow.Ellipsis)
            if (subtitle.isNotBlank()) Text(subtitle, color = Muted, style = GregalType.chatMeta,
                maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.testTag("chat-header-status"))
        }
        Box(Modifier.width(52.dp), contentAlignment = Alignment.CenterEnd) {
            when {
                onComputer != null -> ChatCircleButton(Icons.Rounded.Computer, threadCopy(lang, "computer"), onClick = onComputer)
                onWiki != null || onSessions != null || onTransfer != null -> {
                    var more by remember { mutableStateOf(false) }
                    Box {
                        ChatCircleButton(Icons.Rounded.MoreHoriz, tr(lang, "app.vents.more"), Modifier.testTag("chat-more")) { more = true }
                        ChatActionsMenu(lang, more, { more = false }, onProfile, title, accent, style,
                            onSessions = onSessions, onWiki = onWiki, onTransfer = onTransfer)
                    }
                }
            }
        }
    }
}

/**
 * La franja «2 feines en marxa» just a sobre del compositor: 32 dp, discreta i
 * tocable (obre la feina). No bloqueja res: es pot continuar escrivint.
 */
@Composable
internal fun WorkStrip(lang: String, count: Int, onClick: () -> Unit) {
    val label = if (count == 1) threadCopy(lang, "workingOne") else tr(lang, "app.feines.runningLine", count)
    Row(
        Modifier.fillMaxWidth().padding(horizontal = 12.dp)
            .clip(GregalShape.pill).background(Sea.copy(alpha = .09f)).clickable(onClickLabel = tr(lang, "app.vents.openWork"), role = Role.Button, onClick = onClick)
            .heightIn(min = 48.dp).padding(horizontal = 14.dp).testTag("work-strip"),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        if (windMotionEnabled()) CircularProgressIndicator(Modifier.size(16.dp), color = Sea, strokeWidth = 2.dp)
        else Box(Modifier.size(8.dp).background(Sea, CircleShape))
        Text(label, color = Ink, style = GregalType.chatMeta, fontWeight = FontWeight.Medium, modifier = Modifier.weight(1f))
        Icon(Icons.AutoMirrored.Rounded.KeyboardArrowRight, null, tint = Muted, modifier = Modifier.size(18.dp))
    }
}

/**
 * Shared text composer (estil Grok), amb dictat pel micròfon; @mention routing stays
 * in the owning conversation. Quan es passen les accions d'eines ([onAttachDoc],
 * [onWorkspace], [onVoiceTalk]), apareix el botó «+» amb funcionalitats (el
 * projecte i la branca, a «Carpeta»). Sense mode: els vents treballen sempre en
 * Actua i el que demanen permís ho decideix el nivell d'accés, que viu al «…»
 * de la capçalera.
 *
 * A la barra només hi ha el «+», el camp i el botó de la dreta (enviar, dictar
 * o aturar): el mateix dibuix que el compositor de la portada. «A fons» i la
 * resta d'accions són al «+»; el mode encès, en un xip a sobre de la barra.
 */
@Composable
internal fun VentsComposer(
    lang: String, field: TextFieldValue, onChange: (TextFieldValue) -> Unit,
    hint: String, canSend: Boolean,
    /** El vent (o la colla) està treballant: el camp s'envolta de llum.
     *  Va abans de `onSend` perquè la lambda final segueixi funcionant. */
    busy: Boolean = false,
    accent: Color = Color.Unspecified,
    st: ServerState? = null,
    onAttachDoc: (() -> Unit)? = null,
    onAttachImage: (() -> Unit)? = null,
    onWorkspace: (() -> Unit)? = null,
    /** Amb un torn en marxa, el botó d'enviar es converteix en «atura». */
    onStop: (() -> Unit)? = null,
    /** Feines en marxa: la franja de 32 dp sobre el camp, que les obre. */
    workCount: Int = 0,
    onWork: (() -> Unit)? = null,
    /** Conversa per veu (parla i et respon en veu alta), al «+». */
    onVoiceTalk: (() -> Unit)? = null,
    /** «A fons» (Tempesta, winds_tempesta.go): diversos vents alhora i una sola resposta. */
    tempesta: Boolean = false,
    onTempesta: (() -> Unit)? = null,
    /** El model que respondrà (nom curt) i el selector a la fila d'accions sota el text
     *  mentre escrius; sempre a la vista si n'has triat un que no és el per defecte ([modelPicked]). */
    modelLabel: String = "",
    modelPicked: Boolean = false,
    onModel: (() -> Unit)? = null,
    thinkOptions: List<String> = emptyList(),
    think: String = "default",
    onThink: ((String) -> Unit)? = null,
    onEditThinking: (() -> Unit)? = null,
    editorFocus: FocusRequester? = null,
    sendLabel: String? = null,
    onRedirect: (() -> Unit)? = null,
    frost: Frost? = null,
    onSend: () -> Unit,
) {
    val sendSurface = if (LocalPal.current.dark) ChatMint else SendBg
    val sendInk = if (LocalPal.current.dark) ChatPetrol else SendFg
    val hasTools = onAttachDoc != null || onAttachImage != null || onWorkspace != null || onVoiceTalk != null || onTempesta != null
    var showPlus by remember { mutableStateOf(false) }
    var focused by remember { mutableStateOf(false) }
    val focusManager = androidx.compose.ui.platform.LocalFocusManager.current
    val keyboard = androidx.compose.ui.platform.LocalSoftwareKeyboardController.current
    // El «+» sempre a la vista, com a Grok, als dots o a iMessage: adjuntar, la
    // carpeta o parlar no s'han de descobrir tocant el camp.
    val ringColor = if (accent != Color.Unspecified) accent else Sea
    var expandedDraft by remember { mutableStateOf(false) }
    var multiline by remember { mutableStateOf(false) }
    val tallScreen = androidx.compose.ui.platform.LocalConfiguration.current.screenHeightDp >= 620
    LaunchedEffect(field.text.isEmpty()) { if (field.text.isEmpty()) expandedDraft = false }
    // Fotos adjuntes: miniatures a sobre i el camp només amb el que escrius (ImageRefs.kt).
    // Només cal mirar-ho quan el text comença amb una foto: a cada tecla, res.
    LaunchedEffect(field.text) {
        if (field.text.startsWith("![")) ImageRefs.normalize(field).let { if (it !== field) onChange(it) }
    }
    // Vida: mentre escrius, el vent de la capçalera mira el camp; deixa de mirar-lo
    // una estona després de l'última tecla, en enviar o en sortir del camp.
    val bar = remember { object { var centre = Offset.Unspecified } }
    LaunchedEffect(field.text, focused) {
        val at = bar.centre
        if (!focused || field.text.isBlank() || !at.isSpecified) {
            if (windAttention.value == at) windAttention.value = null
            return@LaunchedEffect
        }
        windAttention.value = at
        delay(WindAttentionMs)
        if (windAttention.value == at) windAttention.value = null
    }
    DisposableEffect(Unit) { onDispose { windAttention.value = null } }
    // Sense fons propi: el del xat (el vel del vent o el paper) segueix fins a
    // baix. Amb Pagina quedava una franja negra o blanca al voltant del camp.
    Column(Modifier.fillMaxWidth()) {
        if (workCount > 0 && onWork != null) WorkStrip(lang, workCount, onWork)
        ImageRefStrip(field.text, { t -> onChange(TextFieldValue(t, androidx.compose.ui.text.TextRange(t.length))) })
        // El mode encès, a la vista i es treu d'un toc: al «+» no es veuria.
        val redirect = onRedirect?.takeIf { busy && canSend && field.text.isNotBlank() }
        val showModel = redirect == null && onModel != null
        val scale = androidx.compose.ui.platform.LocalDensity.current.fontScale
        val availableWidth = androidx.compose.ui.platform.LocalConfiguration.current.screenWidthDp
        val stackedModel = showModel && (modelPicked || focused || scale > 1.15f || availableWidth < 355)
        val compactModel = showModel && !stackedModel && ImageRefs.visibleEmpty(field.text)
        val editing = !ImageRefs.visibleEmpty(field.text) || stackedModel || redirect != null
        if (tempesta && onTempesta != null) Row(Modifier.padding(start = 16.dp, end = 16.dp, bottom = 4.dp),
            verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Box(Modifier.testTag("tempesta-chip")) {
                ComposerChip(tr(lang, "app.tempesta.title"), ringColor,
                    { Icon(Icons.Rounded.AutoAwesome, null, tint = ringColor, modifier = Modifier.size(15.dp)) },
                    onClick = onTempesta, onClose = onTempesta)
            }
        }
        // La carpeta i la branca ja no fan una fila fixa sobre el camp (ocupava
        // pantalla a cada xat amb projecte): són al «+» → Carpeta, amb el nom a sota.
        // Quan s'escriu un encàrrec, el selector i l'enviament van a sota.
        val dictate = rememberDictation(lang) { said ->
            val t = appendDictated(field.text, said)
            onChange(TextFieldValue(t, androidx.compose.ui.text.TextRange(t.length)))
        }
        val bulb = thinkOptions.isNotEmpty() && onThink != null
        val quickVoice = onVoiceTalk != null && !busy && field.text.isBlank() && !editing && !focused &&
            androidx.compose.ui.platform.LocalConfiguration.current.screenWidthDp >= (if (bulb) 388 else 340) + (if (compactModel) 68 else 0)
        val frame = RoundedCornerShape(if (editing) 24.dp else 28.dp)
        Box(
            Modifier.fillMaxWidth().padding(start = 12.dp, end = 12.dp, top = 6.dp, bottom = 8.dp)
                .clip(frame).chatGlass(frost)
                .background((if (LocalPal.current.dark) Color(0xFF202C2E) else SuperficieOpaca).copy(alpha = if (LocalPal.current.dark) .89f else .96f))
                .border(1.dp, if (focused) ringColor.copy(alpha = .65f) else Ink.copy(alpha = .15f), frame)
                .padding(start = if (hasTools) 4.dp else 18.dp, end = 4.dp, top = 4.dp, bottom = 4.dp)
                .onGloballyPositioned { bar.centre = it.positionInRoot() + Offset(it.size.width / 2f, it.size.height / 2f) }
                .testTag("vents-composer-bar"),
        ) {
            // Mantén el mateix camp quan canvia el focus i deixa les accions sota l'esborrany.
            val left = (if (hasTools) 52.dp else 0.dp) + (if (compactModel) 72.dp else 0.dp)
            Box(Modifier.fillMaxWidth()
                    .padding(start = if (editing && hasTools) 12.dp else left,
                        end = if (editing) 12.dp else (if (quickVoice) 100.dp else 52.dp) + (if (bulb) 52.dp else 0.dp), top = if (editing) 8.dp else 0.dp,
                        bottom = if (editing) 48.dp else 0.dp)
                    .heightIn(min = if (editing) 34.dp else 48.dp), contentAlignment = Alignment.CenterStart) {
                // La pista va dins del camp (decorationBox): així el camp i la pista són un sol node.
                BasicTextField(
                    value = field, onValueChange = { onChange(ImageRefs.guard(field, it)) },
                    maxLines = if (!tallScreen) 3 else if (expandedDraft) 10 else 4,
                    onTextLayout = { multiline = it.lineCount >= 4 },
                    visualTransformation = ImageRefs.hide,
                    textStyle = GregalType.chatBody.copy(color = Ink),
                    cursorBrush = SolidColor(ringColor),
                    keyboardOptions = KeyboardOptions(capitalization = KeyboardCapitalization.Sentences, autoCorrectEnabled = true, keyboardType = KeyboardType.Text),
                    modifier = Modifier.fillMaxWidth().testTag("vents-composer-field")
                        .then(if (editorFocus != null) Modifier.focusRequester(editorFocus) else Modifier)
                        .onFocusChanged { focused = it.isFocused },
                    decorationBox = { inner ->
                        Box(Modifier.fillMaxWidth().heightIn(min = if (editing) 34.dp else 48.dp), contentAlignment = Alignment.CenterStart) {
                            if (ImageRefs.visibleEmpty(field.text)) Text(hint, color = Muted, style = GregalType.chatBody, maxLines = 1, overflow = TextOverflow.Ellipsis)
                            inner()
                        }
                    },
                )
            }
            Row(Modifier.fillMaxWidth().align(Alignment.BottomCenter),
                verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(4.dp)) {
                if (hasTools) {
                    Box {
                        IconButton(
                            onClick = { showPlus = true },
                            modifier = Modifier.size(48.dp).clip(CircleShape),
                        ) {
                            Box(Modifier.size(36.dp), contentAlignment = Alignment.Center) {
                                Icon(Icons.Rounded.Add, tr(lang, "app.mode.more"), tint = Ink, modifier = Modifier.size(22.dp))
                            }
                        }
                        GregalMenu(expanded = showPlus, onDismissRequest = { showPlus = false }) {
                            // El que va dins d'un missatge, i després on treballa i com.
                            if (onAttachImage != null) GregalMenuItem(tr(lang, "app.composer.attachImage"), { showPlus = false; onAttachImage() },
                                icon = Icons.Rounded.Image)
                            if (onAttachDoc != null) GregalMenuItem(tr(lang, "app.composer.attachDoc"), { showPlus = false; onAttachDoc() },
                                icon = Icons.Rounded.Description)
                            if (onWorkspace != null || onVoiceTalk != null || onTempesta != null) MenuDivider()
                            if (redirect != null && onModel != null && modelLabel.isNotBlank())
                                GregalMenuItem(modelLabel, { showPlus = false; onModel() }, icon = Icons.Rounded.ExpandMore)
                            if (onWorkspace != null) GregalMenuItem(tr(lang, "app.carpeta.title"), { showPlus = false; onWorkspace() },
                                icon = Icons.Rounded.FolderOpen,
                                // El projecte i la branca on treballarà, com a segona línia.
                                help = st?.takeIf { it.project.isNotBlank() }?.let { s ->
                                    s.project + if (s.branch.isNotBlank()) " · " + s.branch else ""
                                })
                            if (onVoiceTalk != null && !quickVoice) GregalMenuItem(voiceTalkCopy(lang, "talk"), { showPlus = false; onVoiceTalk() },
                                icon = Icons.Rounded.GraphicEq, modifier = Modifier.testTag("voice-talk"))
                            if (onTempesta != null) GregalMenuItem(tr(lang, "app.tempesta.title"), { showPlus = false; onTempesta() },
                                icon = Icons.Rounded.AutoAwesome, help = tr(lang, "app.tempesta.composerHelp"),
                                toggle = tempesta, tone = if (tempesta) MenuTone.Accent else MenuTone.Normal,
                                modifier = Modifier.testTag("tempesta-toggle"))
                        }
                    }
                }
                if (redirect != null) {
                    BoxWithConstraints(Modifier.weight(1f).height(48.dp), contentAlignment = Alignment.CenterStart) {
                        val label = if (lang == "en") "Redirect now" else "Redirigeix ara"
                        val width = maxWidth.value / androidx.compose.ui.platform.LocalDensity.current.fontScale
                        val tint = windNameColor(ringColor, Ink)
                        TextButton(onClick = {
                            redirect()
                            keyboard?.hide()
                            focusManager.clearFocus()
                        }, colors = ButtonDefaults.textButtonColors(contentColor = tint,
                            containerColor = androidx.compose.ui.graphics.lerp(SuperficieAlta, ringColor, .10f)),
                            contentPadding = PaddingValues(horizontal = 10.dp),
                            modifier = Modifier.heightIn(min = 40.dp).testTag("wind-redirect")
                                .semantics { contentDescription = label }) {
                            if (width < 108) Icon(Icons.Rounded.AltRoute, null, modifier = Modifier.size(20.dp))
                            else Text(if (width > 128) label else if (lang == "en") "Redirect" else "Redirigeix",
                                fontSize = 14.sp, lineHeight = 18.sp, maxLines = 1, overflow = TextOverflow.Ellipsis)
                        }
                    }
                } else if (!showModel) Spacer(Modifier.weight(1f))
                if (showModel && onModel != null) {
                    val tint = if (LocalPal.current.dark) ChatMint else Sea
                    Box((if (compactModel) Modifier.width(68.dp) else Modifier.weight(1f)).heightIn(min = 48.dp), contentAlignment = Alignment.CenterStart) {
                        Row(Modifier.clip(RoundedCornerShape(50))
                            .background(tint.copy(alpha = .14f))
                            .clickable(onClick = onModel).padding(horizontal = 7.dp, vertical = 5.dp).testTag("vents-model-chip")
                            .semantics { contentDescription = tr(lang, if (modelPicked) "app.vents.chatModelPicked" else "app.vents.chatModelDefault", modelLabel) },
                            verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(4.dp)) {
                            Text(if (modelPicked) composerModelLabel(modelLabel) else "Auto", color = tint, fontSize = 13.sp, lineHeight = 20.sp, fontWeight = if (modelPicked) FontWeight.SemiBold else FontWeight.Normal,
                                maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f, fill = false))
                            Icon(Icons.Rounded.ExpandMore, null, tint = tint, modifier = Modifier.size(16.dp))
                        }
                    }
                }
                if (compactModel) Spacer(Modifier.weight(1f))
                if (thinkOptions.isNotEmpty() && onThink != null) {
                    ThinkingButton(lang, think, thinkOptions, windNameColor(ringColor, Ink), onThink, onEditThinking)
                }
                if (editing && tallScreen && field.text.isNotBlank() && (multiline || expandedDraft)) {
                    IconButton(onClick = { expandedDraft = !expandedDraft },
                        modifier = Modifier.size(48.dp).testTag("vents-draft-expand")) {
                        val description = if (lang == "en") {
                            if (expandedDraft) "Collapse editor" else "Expand editor"
                        } else if (expandedDraft) "Redueix el camp de text" else "Amplia el camp de text"
                        Icon(if (expandedDraft) Icons.Rounded.CloseFullscreen else Icons.Rounded.OpenInFull,
                            description, tint = Muted, modifier = Modifier.size(18.dp))
                    }
                }
                if (quickVoice && onVoiceTalk != null) {
                    if (dictate != null) IconButton(onClick = dictate, modifier = Modifier.size(44.dp)) {
                        Icon(Icons.Rounded.Mic, voiceCopy(lang, "dictate"), tint = Muted, modifier = Modifier.size(22.dp))
                    }
                    IconButton(onClick = onVoiceTalk, modifier = Modifier.size(GregalChat.send)
                        .clip(CircleShape).background(sendSurface).testTag("voice-talk")) {
                        Icon(Icons.Rounded.GraphicEq, voiceTalkCopy(lang, "talk"), tint = sendInk, modifier = Modifier.size(23.dp))
                    }
                } else {
                    // Mentre el vent treballa: amb text, enviar (el missatge entra
                    // com a steer, sense aturar el torn); sense text, «atura».
                    // Micròfon, enviar i aturar es transformen l'un en l'altre (gira i creix amb una molla)
                    // en lloc de substituir-se de cop: és el botó que més es toca de l'app.
                    val action = when {
                        busy && onStop != null && field.text.isBlank() -> 0
                        field.text.isBlank() && dictate != null -> 1
                        else -> 2
                    }
                    val motion = windMotionEnabled()
                    AnimatedContent(action, label = "composer-action", contentAlignment = Alignment.Center,
                        transitionSpec = {
                            if (!motion) EnterTransition.None togetherWith ExitTransition.None
                            else (scaleIn(spring(dampingRatio = .55f, stiffness = 800f), initialScale = .4f) + fadeIn(tween(120)) +
                                androidx.compose.animation.expandIn(expandFrom = Alignment.Center)) togetherWith
                                (scaleOut(tween(110), targetScale = .4f) + fadeOut(tween(90)))
                        }) { which ->
                        val spin = remember { Animatable(if (motion) -90f else 0f) }
                        LaunchedEffect(Unit) { if (spin.value != 0f) spin.animateTo(0f, spring(dampingRatio = .6f, stiffness = 500f)) }
                        Box(Modifier.graphicsLayer { rotationZ = spin.value }) {
                            when (which) {
                                0 -> if (onStop != null) IconButton(onClick = onStop,
                                    modifier = Modifier.minimumInteractiveComponentSize().size(GregalChat.send).clip(CircleShape).background(sendSurface)) {
                                    Icon(Icons.Rounded.Stop, tr(lang, "app.vents.stop"), tint = sendInk, modifier = Modifier.size(20.dp))
                                }
                                1 -> if (dictate != null) IconButton(onClick = dictate,
                                    modifier = Modifier.minimumInteractiveComponentSize().size(GregalChat.send).clip(CircleShape).background(Ink.copy(alpha = .07f))) {
                                    Icon(Icons.Rounded.Mic, voiceCopy(lang, "dictate"), tint = Ink, modifier = Modifier.size(21.dp))
                                }
                                else -> IconButton(onClick = {
                                    onSend()
                                    keyboard?.hide()
                                    focusManager.clearFocus()
                                }, enabled = canSend,
                                    modifier = Modifier.testTag("vents-send").minimumInteractiveComponentSize().size(GregalChat.send).clip(CircleShape)
                                        .background(if (canSend) sendSurface else Ink.copy(alpha = .12f))) {
                                    // La fletxa de la maqueta i de la portada, no un avió de paper girat.
                                    Icon(Icons.Rounded.ArrowUpward, sendLabel ?: tr(lang, "app.vents.send"), tint = if (canSend) sendInk else Muted,
                                        modifier = Modifier.size(21.dp))
                                }
                            }
                        }
                    }
                }
            }
        }
    }
}

/** La portada manté l'accés al perfil i permet començar un fil amb un toc. */
@Composable
internal fun GregalFloatingHeader(lang: String,
    onMenu: () -> Unit, onProfile: () -> Unit, onNewChat: () -> Unit, modifier: Modifier = Modifier,
    onCode: (() -> Unit)? = null) {
    Box(modifier.fillMaxWidth().heightIn(min = 56.dp)
        .testTag("gregal-floating-header")) {
        Row(Modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 2.dp).floatingPill().padding(horizontal = 4.dp), verticalAlignment = Alignment.CenterVertically) {
            IconButton(onClick = onMenu, modifier = Modifier.testTag("home-menu")) {
                Icon(Icons.Rounded.Menu, tr(lang, "app.nav.menu"), tint = Ink)
            }
            if (onCode != null) {
                IconButton(onClick = onCode, modifier = Modifier.testTag("home-code")) {
                    Icon(Icons.Rounded.Code, tr(lang, "app.mode.code"), tint = Ink)
                }
            }
            Box(Modifier.weight(1f), contentAlignment = Alignment.Center) {
                Row(Modifier.clip(CircleShape).clickable(onClick = onProfile, role = Role.Button)
                    .heightIn(min = 48.dp).padding(horizontal = 10.dp), verticalAlignment = Alignment.CenterVertically) {
                    Icon(androidx.compose.ui.res.painterResource(R.drawable.brisa_gregal), "Gregal",
                        tint = Ink, modifier = Modifier.width(62.dp).height(22.dp))
                    Icon(Icons.Rounded.ExpandMore, null, tint = Muted, modifier = Modifier.size(18.dp))
                }
            }
            if (onCode != null) Spacer(Modifier.width(48.dp))
            IconButton(onClick = onNewChat, modifier = Modifier.softBacking(SendBg).testTag("home-new-chat")) {
                Icon(Icons.Rounded.Edit, tr(lang, "app.chat.newConfirmOk"), tint = SendFg, modifier = Modifier.size(21.dp))
            }
        }
    }
}

/** Com un botó flotant: un cercle del color de fons, semitransparent, darrere de
 *  l'avatar i de cada botó. La barra no és una franja; només ells es llegeixen
 *  sobre el fil que passa per sota. */
/** El cercle de darrere d'un botó flotant: 36 dp com a molt, encara que el target tàctil en faci 48
 *  (els de 48 dibuixats sencers pesaven massa damunt del fil). */
private fun Modifier.softBacking(bg: Color): Modifier = drawBehind {
    drawCircle(bg.copy(alpha = .9f), radius = minOf(size.minDimension / 2f, ChatControlVisual.toPx() / 2f))
}

/** El que es veu d'un botó rodó de capçalera; el target tàctil continua sent sencer. */
internal val ChatControlVisual = 36.dp

// Només la pastilla és opaca. El marge exterior deixa veure el fons del xat.
@Composable
internal fun Modifier.floatingPill(shape: androidx.compose.ui.graphics.Shape = CircleShape, focus: Color? = null): Modifier {
    val pal = LocalPal.current
    val edge = focus ?: pal.ink.copy(alpha = if (pal.dark) .16f else .12f)
    return clip(shape).background(pal.solidSurface).border(1.dp, edge, shape)
}
