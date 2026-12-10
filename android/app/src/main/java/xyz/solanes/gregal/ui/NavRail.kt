package xyz.solanes.gregal.ui
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import androidx.compose.animation.animateColorAsState
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Settings
import androidx.compose.material3.Icon
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp

/**
 * A les pantalles amples (tauleta, plegable obert, mòbil apaïsat), la barra
 * d'icones de 52 px de la web al costat esquerre en lloc de la barra de baix:
 * les mateixes cinc destinacions i, al peu, la Configuració.
 *
 * Cada pantalla continua cridant [GregalBottomBar] com sempre; en ample, la
 * barra no es dibuixa a baix sinó que deixa aquí què hi ha triat, les
 * insígnies i què fer en tocar. A una pantalla sense barra (Notes, Docs…), la
 * barra d'icones hi continua, sense res triat, i porta a la destinació.
 */
internal const val WideNavMinWidthDp = 600

internal data class NavBarArgs(
    val current: String,
    val onSelect: ((String) -> Unit)?,
    val unread: Int = 0,
    val today: Int = 0,
    val work: Int = 0,
    val windsName: String = "",
)

internal class NavRailState {
    var bar by mutableStateOf<NavBarArgs?>(null)
    /** La pantalla que l'ha deixat: en sortir-ne, només ella el treu. */
    var owner: Any? = null
}

/** No nul només dins d'un [WideNavFrame] ample: llavors [GregalBottomBar] no es dibuixa. */
internal val LocalNavRail = staticCompositionLocalOf<NavRailState?> { null }

/** La pantalla sencera: en ample, la barra d'icones a l'esquerra i el contingut al costat. */
@Composable
internal fun WideNavFrame(lang: String, onSelect: (String) -> Unit, onSettings: () -> Unit, content: @Composable () -> Unit) {
    if (LocalConfiguration.current.screenWidthDp < WideNavMinWidthDp) { content(); return }
    val rail = remember { NavRailState() }
    Row(Modifier.fillMaxSize()) {
        GregalIconRail(lang, rail.bar, onSelect, onSettings)
        Box(Modifier.weight(1f).fillMaxHeight()
            .consumeWindowInsets(WindowInsets.safeDrawing.only(WindowInsetsSides.Start))) {
            CompositionLocalProvider(LocalNavRail provides rail) { content() }
        }
    }
}

/** Dins d'un [WideNavFrame] ample, la barra de baix publica aquí el seu estat. Cert si ho ha fet. */
@Composable
internal fun publishToRail(args: NavBarArgs): Boolean {
    val rail = LocalNavRail.current ?: return false
    val owner = remember { Any() }
    SideEffect { rail.owner = owner; rail.bar = args }
    DisposableEffect(rail) {
        onDispose { if (rail.owner === owner) rail.bar = rail.bar?.copy(current = "", onSelect = null) }
    }
    return true
}

@Composable
internal fun GregalIconRail(lang: String, bar: NavBarArgs?, fallback: (String) -> Unit, onSettings: () -> Unit) {
    val line = Line
    Column(
        Modifier.fillMaxHeight().width(52.dp).background(Pagina)
            .drawBehind { drawLine(line, Offset(size.width, 0f), Offset(size.width, size.height), 1.dp.toPx()) }
            .windowInsetsPadding(WindowInsets.safeDrawing.only(WindowInsetsSides.Vertical + WindowInsetsSides.Start))
            .padding(vertical = 8.dp)
            .testTag("nav-rail"),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        val select = bar?.onSelect ?: fallback
        NavDest.all.forEach { dest ->
            val badge = when (dest) { NavDest.Chats -> bar?.unread; NavDest.Today -> bar?.today; NavDest.Work -> bar?.work; else -> 0 } ?: 0
            RailButton(navIcon(dest), navLabel(lang, dest, if (dest == NavDest.Winds) bar?.windsName.orEmpty() else ""),
                on = dest == bar?.current, badge = badge, tag = "rail-$dest") { select(dest) }
        }
        Spacer(Modifier.weight(1f))
        RailButton(Icons.Rounded.Settings, tr(lang, "app.settings.title"), on = false, badge = 0, tag = "rail-settings", onClick = onSettings)
    }
}

@Composable
private fun RailButton(icon: ImageVector, label: String, on: Boolean, badge: Int, tag: String, onClick: () -> Unit) {
    val tint by animateColorAsState(if (on) Ink else Muted, label = "rail-tint")
    val pill by animateColorAsState(if (on) SeaSoft(.16f) else Color.Transparent, label = "rail-pill")
    Box(
        Modifier.size(40.dp).clip(RoundedCornerShape(10.dp)).background(pill)
            .clickable(role = Role.Tab, onClick = onClick)
            .semantics { selected = on; contentDescription = label }
            .testTag(tag),
        contentAlignment = Alignment.Center,
    ) {
        Icon(icon, null, tint = tint, modifier = Modifier.size(20.dp))
        if (badge > 0) Surface(shape = RoundedCornerShape(999.dp), color = Sea,
            modifier = Modifier.align(Alignment.TopEnd).offset(x = 4.dp, y = (-2).dp).testTag("rail-badge-${tag.removePrefix("rail-")}")) {
            Text(unreadBadge(badge), color = OnSea, fontSize = GregalSize.label, fontWeight = FontWeight.Bold,
                modifier = Modifier.padding(horizontal = 4.dp))
        }
    }
}
