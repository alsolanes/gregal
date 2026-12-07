package xyz.solanes.gregal

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Groups
import androidx.compose.material.icons.rounded.GridView
import androidx.compose.material.icons.rounded.Home
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp

/** Les tres pestanyes de la barra inferior dels Vents. */
internal enum class NavTab { Home, Winds, More }

/** On som: el directori és «Vents»; Explora i les pestanyes Avui/Xats, «Més»; la resta, «Inici» (pura: testejable). */
internal fun navTabFor(manage: Boolean, exploreOpen: Boolean, tab: String): NavTab = when {
    manage -> NavTab.Winds
    exploreOpen || tab != "home" -> NavTab.More
    else -> NavTab.Home
}

/**
 * Inici | Vents | Més, com la barra de la nova ChatGPT: la pregunta, els agents
 * (els vents) i una graella amb la resta. [attention] posa un punt a «Vents»
 * mentre algun vent treballa o té novetats.
 */
@Composable
internal fun VentsNavBar(lang: String, selected: NavTab, attention: Boolean, onSelect: (NavTab) -> Unit) {
    val en = lang == "en"
    Column(Modifier.fillMaxWidth().background(SuperficieOpaca).navigationBarsPadding().testTag("vents-nav-bar")) {
        HorizontalDivider(color = Line)
        Row(Modifier.fillMaxWidth().padding(horizontal = 8.dp, vertical = 4.dp)) {
            NavItem(Icons.Rounded.Home, if (en) "Home" else "Inici", selected == NavTab.Home, false, "nav-home") { onSelect(NavTab.Home) }
            NavItem(Icons.Rounded.Groups, tr(lang, "app.mode.vents"), selected == NavTab.Winds, attention, "nav-winds") { onSelect(NavTab.Winds) }
            NavItem(Icons.Rounded.GridView, if (en) "More" else "Més", selected == NavTab.More, false, "nav-more") { onSelect(NavTab.More) }
        }
    }
}

@Composable
private fun RowScope.NavItem(icon: ImageVector, label: String, on: Boolean, dot: Boolean, tag: String, onClick: () -> Unit) {
    Column(
        Modifier.weight(1f).heightIn(min = 52.dp).clip(GregalShape.pill)
            .clickable(role = Role.Tab, onClick = onClick).semantics { selected = on }.testTag(tag),
        horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.Center,
    ) {
        Box {
            Icon(icon, null, tint = if (on) Sea else Muted, modifier = Modifier.size(24.dp))
            if (dot) Box(Modifier.align(Alignment.TopEnd).size(8.dp).clip(CircleShape).background(Sea))
        }
        Text(label, color = if (on) Ink else Muted, fontSize = GregalSize.caption,
            fontWeight = if (on) FontWeight.SemiBold else FontWeight.Normal)
    }
}
