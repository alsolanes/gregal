package xyz.solanes.gregal

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowForward
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.AllInclusive
import androidx.compose.material.icons.rounded.ExpandLess
import androidx.compose.material.icons.rounded.ExpandMore
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/** L'acció principal del calaix: una conversa nova, com un botó i no com una fila més. */
@Composable
internal fun NewConversationButton(lang: String, onClick: () -> Unit) {
    Row(Modifier.fillMaxWidth().padding(horizontal = 4.dp).clip(GregalShape.large).background(Sea)
        .clickable(role = Role.Button, onClick = onClick).heightIn(min = 48.dp).padding(horizontal = 16.dp).testTag("drawer-new"),
        verticalAlignment = Alignment.CenterVertically) {
        Icon(Icons.Rounded.Add, null, tint = OnSea, modifier = Modifier.size(20.dp))
        Spacer(Modifier.width(10.dp))
        Text(tr(lang, "app.drawer.new"), color = OnSea, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold)
    }
}

/** Same visual weight as other destinations. The chat command toggles the mode. */
@Composable
internal fun PersistentCard(lang: String, onClick: () -> Unit) {
    Row(Modifier.fillMaxWidth().clip(GregalShape.large)
        .clickable(role = Role.Button, onClick = onClick).heightIn(min = 48.dp).padding(horizontal = 14.dp).testTag("drawer-persistent"),
        verticalAlignment = Alignment.CenterVertically) {
        Icon(Icons.Rounded.AllInclusive, null, tint = Muted, modifier = Modifier.padding(horizontal = 1.dp).size(22.dp))
        Spacer(Modifier.width(12.dp))
        Text(if (lang == "en") "Persistent tasks" else "Tasques persistents", color = Ink, fontSize = GregalSize.body)
    }
}

/** «Més»: les eines que no es fan servir cada dia, plegades. */
@Composable
internal fun DrawerMoreToggle(lang: String, open: Boolean, onToggle: () -> Unit) {
    Row(Modifier.fillMaxWidth().padding(top = 8.dp).clip(GregalShape.large)
        .clickable(role = Role.Button, onClick = onToggle).heightIn(min = 44.dp).padding(horizontal = 14.dp).testTag("drawer-more"),
        verticalAlignment = Alignment.CenterVertically) {
        Text(tr(lang, "app.drawer.more"), color = Muted, fontSize = GregalSize.small, fontWeight = FontWeight.SemiBold, modifier = Modifier.weight(1f))
        Icon(if (open) Icons.Rounded.ExpandLess else Icons.Rounded.ExpandMore, null, tint = Muted, modifier = Modifier.size(20.dp))
    }
}
