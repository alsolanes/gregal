package xyz.solanes.gregal

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.EnterTransition
import androidx.compose.animation.ExitTransition
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.animation.core.snap
import androidx.compose.ui.unit.sp
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.scaleIn
import androidx.compose.animation.scaleOut
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.slideOutVertically
import androidx.compose.animation.togetherWith
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.ChatBubbleOutline
import androidx.compose.material.icons.rounded.Code
import androidx.compose.material.icons.rounded.Construction
import androidx.compose.material.icons.outlined.Groups
import androidx.compose.material.icons.rounded.Home
import androidx.compose.material.icons.outlined.Folder
import androidx.compose.material.icons.rounded.WbSunny
import androidx.compose.material3.Icon
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.platform.LocalView
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp

/**
 * La barra de baix: les quatre parts dels Vents (Inici, Avui, Xats i l'equip
 * de vents) i Codi, l'altre mode, a un toc. Abans Avui i Xats només eren al
 * calaix des de la portada i canviar a Codi demanava obrir el calaix i el
 * selector de mode. La mateixa barra surt al xat de Codi (portada i converses),
 * amb Codi triat, perquè tornar sigui el mateix gest.
 */
internal object NavDest {
    const val Home = "home"
    const val Today = "today"
    const val Chats = "chats"
    const val Winds = "winds"
    const val Work = "work"
    const val Code = "code"
    /** Codi ja no és una pestanya: les seves converses són a Xats. */
    const val Projects = "projects"
    val phone = listOf(Home, Winds, Chats, Work)
    val all = listOf(Home, Today, Chats, Projects, Work, Winds)
}

/** El nom de cada destinació (pur: testejable). [winds] és com l'usuari anomena els vents. */
internal fun navLabel(lang: String, dest: String, winds: String = ""): String {
    val en = lang == "en"
    return when (dest) {
        NavDest.Home -> if (en) "Home" else "Inici"
        NavDest.Today -> if (en) "Today" else "Avui"
        NavDest.Chats -> if (en) "Chats" else "Xats"
        NavDest.Winds -> winds.ifBlank { if (en) "Winds" else "Vents" }
        NavDest.Projects -> if (en) "Projects" else "Projectes"
        NavDest.Work -> if (en) "Work" else "Feina"
        NavDest.Code -> if (en) "Code" else "Codi"
        else -> dest
    }
}

/**
 * Per als tests (i les captures): força el teclat obert (`true`) o tancat
 * (`false`); `null` és el teclat de debò.
 */
internal val LocalKeyboardOpen = staticCompositionLocalOf<Boolean?> { null }

/** El teclat hi és segons les insercions de la finestra (pur: testejable). */
internal fun imeShown(insets: WindowInsetsCompat?): Boolean =
    insets?.isVisible(WindowInsetsCompat.Type.ime()) == true

/**
 * La barra de baix només surt quan no escrius (el teclat ja ocupa aquest lloc)
 * ni cerques. Pur: testejable.
 */
internal fun bottomBarShown(keyboardOpen: Boolean, searching: Boolean = false): Boolean =
    !keyboardOpen && !searching

/**
 * Si el teclat és obert. `WindowInsets.isImeVisible` sol no n'hi ha prou: sense
 * edge-to-edge (MainActivity no ho és, `adjustResize`) la decoració es menja
 * les insercions i sempre deia «tancat», i la barra de baix sortia damunt del
 * teclat mentre escrivies. Les insercions de l'arrel de la finestra sí que el
 * veuen; es tornen a llegir a cada canvi de mida (el teclat redimensiona).
 */
@OptIn(ExperimentalLayoutApi::class)
@Composable
internal fun rememberKeyboardOpen(): Boolean {
    val forced = LocalKeyboardOpen.current
    val compose = WindowInsets.isImeVisible
    val view = LocalView.current
    var root by remember(view) { mutableStateOf(imeShown(ViewCompat.getRootWindowInsets(view))) }
    DisposableEffect(view) {
        val read = android.view.ViewTreeObserver.OnGlobalLayoutListener {
            root = imeShown(ViewCompat.getRootWindowInsets(view))
        }
        val obs = view.viewTreeObserver
        obs.addOnGlobalLayoutListener(read)
        onDispose { if (obs.isAlive) obs.removeOnGlobalLayoutListener(read) else view.viewTreeObserver.removeOnGlobalLayoutListener(read) }
    }
    return forced ?: (compose || root)
}

internal fun navIcon(dest: String): ImageVector = when (dest) {
    NavDest.Today -> Icons.Rounded.WbSunny
    NavDest.Chats -> Icons.Rounded.ChatBubbleOutline
    NavDest.Winds -> Icons.Outlined.Groups
    NavDest.Projects -> androidx.compose.material.icons.Icons.Outlined.Folder
    NavDest.Work -> Icons.Rounded.Construction
    NavDest.Code -> Icons.Rounded.Code
    else -> Icons.Rounded.Home
}

@Composable
internal fun GregalBottomBar(
    lang: String,
    current: String,
    onSelect: (String) -> Unit,
    modifier: Modifier = Modifier,
    /** Converses amb missatges nous (insígnia a Xats). */
    unread: Int = 0,
    /** Coses d'avui per decidir (insígnia a Avui). */
    today: Int = 0,
    /** Feines que t'esperen o que corren (insígnia a Feina). */
    work: Int = 0,
    windsName: String = "",
) {
    // En ample, la barra d'icones de l'esquerra (NavRail.kt) en fa les vegades.
    if (publishToRail(NavBarArgs(current, onSelect, unread, today, work, windsName))) return
    val line = Line
    Row(
        modifier.fillMaxWidth().background(StudioPaper)
            .drawBehind { drawLine(line, Offset(0f, 0f), Offset(size.width, 0f), 1.dp.toPx()) }
            .navigationBarsPadding()
            .padding(horizontal = 6.dp, vertical = 6.dp)
            .testTag("bottom-bar"),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        NavDest.phone.forEach { dest ->
            val on = dest == current
            val badge = when (dest) { NavDest.Chats -> unread; NavDest.Today -> today; NavDest.Work -> work; else -> 0 }
            val motion = windMotionEnabled()
            val activeColor = if (contrastWith(Color(0xFF00776F), Pagina) >= 4.5) Color(0xFF00776F) else Color(0xFF62E1D2)
            val tint by animateColorAsState(if (on) activeColor else Muted, label = "nav-tint")
            val pill by animateColorAsState(if (on) activeColor else Color.Transparent, label = "nav-pill")
            // La píndola s'eixampla des del centre (com l'indicador de Material 3) i la icona fa
            // un saltet amb molla: el toc es nota a la barra, no només a la pantalla que canvia.
            val pillWidth by animateDpAsState(if (on) 56.dp else 28.dp,
                if (motion) spring(dampingRatio = .6f, stiffness = 500f) else snap(), label = "nav-pill-width")
            val pop = remember { Animatable(1f) }
            LaunchedEffect(on) {
                if (on && motion) { pop.snapTo(.82f); pop.animateTo(1f, spring(dampingRatio = .38f, stiffness = 600f)) }
            }
            Column(
                Modifier.weight(1f).clip(GregalShape.large)
                    .clickable(role = Role.Tab, onClick = { onSelect(dest) })
                    .semantics { selected = on }
                    .heightIn(min = 52.dp).padding(vertical = 4.dp)
                    .testTag("nav-$dest"),
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.spacedBy(3.dp, Alignment.CenterVertically),
            ) {
                Box(contentAlignment = Alignment.Center) {
                    Box(Modifier.size(width = 56.dp, height = 30.dp), contentAlignment = Alignment.Center) {
                        Icon(navIcon(dest), null, tint = tint, modifier = Modifier.size(25.dp)
                            .graphicsLayer { scaleX = pop.value; scaleY = pop.value })
                    }
                    // La insígnia apareix amb un bot i el número canvia rodant, no de cop.
                    androidx.compose.animation.AnimatedVisibility(badge > 0, Modifier.align(Alignment.TopEnd).offset(x = 2.dp, y = (-4).dp),
                        enter = if (motion) scaleIn(spring(dampingRatio = .45f, stiffness = 700f)) + fadeIn() else EnterTransition.None,
                        exit = if (motion) scaleOut(tween(120)) + fadeOut(tween(120)) else ExitTransition.None) {
                        Surface(shape = RoundedCornerShape(999.dp), color = Sea, modifier = Modifier.testTag("nav-badge-$dest")) {
                            AnimatedContent(unreadBadge(badge.coerceAtLeast(1)), label = "nav-badge-count",
                                transitionSpec = {
                                    if (motion) (slideInVertically { it } + fadeIn()) togetherWith (slideOutVertically { -it } + fadeOut())
                                    else EnterTransition.None togetherWith ExitTransition.None
                                }) { n ->
                                Text(n, color = OnSea, fontSize = GregalSize.label, fontWeight = FontWeight.Bold,
                                    modifier = Modifier.padding(horizontal = 5.dp))
                            }
                        }
                    }
                }
                val label = when {
                    dest == NavDest.Home -> "Gregal"
                    dest == NavDest.Work && lang == "ca" -> "Feines"
                    else -> navLabel(lang, dest, if (dest == NavDest.Winds) windsName else "")
                }
                Text(label, color = tint,
                    style = GregalType.caption.copy(fontSize = 13.sp),
                    fontWeight = if (on) FontWeight.SemiBold else FontWeight.Medium, maxLines = 1)
                Box(Modifier.size(width = pillWidth, height = 3.dp).background(pill, RoundedCornerShape(50)))
            }
        }
    }
}
