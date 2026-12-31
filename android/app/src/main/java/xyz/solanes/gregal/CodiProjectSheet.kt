package xyz.solanes.gregal

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.ChatBubbleOutline
import androidx.compose.material.icons.rounded.Code
import androidx.compose.material.icons.rounded.Home
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Text
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/** El full que obre la píndola del projecte a la capçalera de Codi. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun CodiProjectSheet(
    lang: String, title: String, branch: String, chats: List<SessionInfo>,
    onHome: () -> Unit, onChat: (SessionInfo) -> Unit,
    onMode: (AppArea) -> Unit, onDismiss: () -> Unit,
) {
    ModalBottomSheet(onDismissRequest = onDismiss, containerColor = SuperficieOpaca,
        sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true)) {
        CodiProjectBody(lang, title, branch, chats, onHome, onChat, onMode)
    }
}

/** El contingut del full, a part perquè els tests el puguin pintar sense la finestra. */
@Composable
internal fun CodiProjectBody(
    lang: String, title: String, branch: String, chats: List<SessionInfo>,
    onHome: () -> Unit, onChat: (SessionInfo) -> Unit, onMode: (AppArea) -> Unit,
) {
    val tint = codiTint()
    Column(
        Modifier.fillMaxWidth().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp).padding(bottom = 22.dp)
            .testTag("code-project-sheet"),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            Box(Modifier.size(40.dp).clip(RoundedCornerShape(12.dp)).background(tint.copy(alpha = .14f)), contentAlignment = Alignment.Center) {
                Icon(Icons.Rounded.Code, null, tint = tint, modifier = Modifier.size(22.dp))
            }
            Column(Modifier.weight(1f)) {
                Text(title, color = Ink, fontSize = GregalSize.title, fontWeight = FontWeight.SemiBold,
                    maxLines = 1, overflow = TextOverflow.Ellipsis)
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Text(tr(lang, "app.mode.code"), color = tint, fontSize = GregalSize.caption, fontWeight = FontWeight.Medium)
                    if (branch.isNotBlank()) {
                        Text(" · ", color = Muted, fontSize = GregalSize.caption, fontFamily = FontFamily.Monospace)
                        Text(branch, color = Muted, fontSize = GregalSize.caption, fontFamily = FontFamily.Monospace,
                            maxLines = 1, overflow = TextOverflow.Ellipsis)
                    }
                }
            }
        }
        Spacer(Modifier.height(14.dp))
        SheetRow(Icons.Rounded.Home, tr(lang, "app.codi.home"), onClick = onHome,
            modifier = Modifier.testTag("code-project-home"))
        Spacer(Modifier.height(10.dp))
        HorizontalDivider(color = Line)
        Spacer(Modifier.height(10.dp))
        Text(tr(lang, "app.codi.chats"), color = Faint, fontSize = GregalSize.caption, fontWeight = FontWeight.Medium,
            modifier = Modifier.padding(start = 4.dp, bottom = 4.dp))
        if (chats.isEmpty()) {
            Text(tr(lang, "app.codi.noChats"), color = Muted, fontSize = GregalSize.small,
                modifier = Modifier.padding(horizontal = 4.dp, vertical = 12.dp))
        } else {
            chats.forEach { s ->
                SheetRow(
                    Icons.Rounded.ChatBubbleOutline, drawerSessionTitle(s, lang),
                    detail = threadWhen(s.at, lang), selected = s.current,
                    onClick = { onChat(s) }, modifier = Modifier.testTag("code-project-chat-" + s.name),
                )
            }
        }
        Spacer(Modifier.height(14.dp))
        HorizontalDivider(color = Line)
        Spacer(Modifier.height(14.dp))
        Box(Modifier.fillMaxWidth(), contentAlignment = Alignment.Center) {
            ModeSwitcher(lang, AppArea.Code, ventsDot = false, onSelect = onMode, modifier = Modifier.width(230.dp))
        }
    }
}

@Composable
private fun SheetRow(
    icon: androidx.compose.ui.graphics.vector.ImageVector, label: String, detail: String = "",
    selected: Boolean = false, onClick: () -> Unit, modifier: Modifier = Modifier,
) {
    val tint = codiTint()
    Row(
        modifier.fillMaxWidth().heightIn(min = 48.dp).clip(RoundedCornerShape(12.dp))
            .background(if (selected) tint.copy(alpha = .09f) else androidx.compose.ui.graphics.Color.Transparent)
            .clickable(role = Role.Button, onClick = onClick)
            .semantics { this.selected = selected }
            .padding(horizontal = 10.dp, vertical = 8.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Icon(icon, null, tint = if (selected) tint else Muted, modifier = Modifier.size(20.dp))
        Text(label, color = Ink, fontSize = GregalSize.body,
            fontWeight = if (selected) FontWeight.SemiBold else FontWeight.Normal,
            maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f))
        if (detail.isNotBlank()) Text(detail, color = Faint, fontSize = GregalSize.caption, maxLines = 1)
    }
}
