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
import androidx.compose.material.icons.rounded.Search
import androidx.compose.material3.CircularProgressIndicator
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
import androidx.compose.ui.graphics.ImageBitmap
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp

/** El full que obre la píndola del projecte a la capçalera de Codi. */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun CodiProjectSheet(
    lang: String, title: String, branch: String, chats: List<SessionInfo>,
    onHome: () -> Unit, onChat: (SessionInfo) -> Unit,
    onMode: (AppArea) -> Unit, onDismiss: () -> Unit,
    otherProjects: List<CodiProject> = emptyList(),
    icons: Map<String, ImageBitmap> = emptyMap(),
    loading: Boolean = false,
    onAllChats: () -> Unit = {},
    onProject: (CodiProject) -> Unit = {},
) {
    ModalBottomSheet(onDismissRequest = onDismiss, containerColor = SuperficieOpaca,
        sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true)) {
        CodiProjectBody(lang, title, branch, chats, onHome, onChat, onMode,
            otherProjects = otherProjects, icons = icons, loading = loading,
            onAllChats = onAllChats, onProject = onProject)
    }
}

/**
 * Els xats del projecte que surten al full. Si la llista del servidor encara
 * no ha arribat (o la conversa d'ara és nova i no s'ha desat), la conversa
 * actual hi surt igualment: el full no ha de dir «no hi ha xats» mentre hi ets.
 */
internal fun projectSheetChats(
    sessions: List<SessionInfo>, project: String, codeChat: String,
    currentTitle: String, max: Int = 8,
): List<SessionInfo> {
    val recent = drawerRecentSessions(sessions, project, max)
    if (recent.any { it.current }) return recent
    val fromCode = if (codeChat.startsWith("code:")) codeChat.removePrefix("code:") else ""
    val currentName = sessions.firstOrNull { it.current }?.name
        ?: fromCode.takeIf { it.isNotBlank() && !it.startsWith("new") }.orEmpty()
    if (currentName.isBlank() && currentTitle.isBlank()) return recent
    if (currentName.isNotBlank() && recent.any { it.name == currentName }) {
        return recent.map { if (it.name == currentName) it.copy(current = true) else it }
    }
    val known = if (currentName.isNotBlank()) sessions.firstOrNull { it.name == currentName } else null
    val current = known?.copy(current = true) ?: SessionInfo(
        name = currentName.ifBlank { "current" }, msgs = 0, moment = "",
        title = currentTitle, at = "", current = true,
        workspace = project, projectDir = project,
    )
    return (listOf(current) + recent).take(max)
}

/** El contingut del full, a part perquè els tests el puguin pintar sense la finestra. */
@Composable
internal fun CodiProjectBody(
    lang: String, title: String, branch: String, chats: List<SessionInfo>,
    onHome: () -> Unit, onChat: (SessionInfo) -> Unit, onMode: (AppArea) -> Unit,
    otherProjects: List<CodiProject> = emptyList(),
    icons: Map<String, ImageBitmap> = emptyMap(),
    loading: Boolean = false,
    onAllChats: () -> Unit = {},
    onProject: (CodiProject) -> Unit = {},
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
        SheetRow(Icons.Rounded.Home, tr(lang, "app.codi.home"),
            detail = tr(lang, "app.codi.homeHelp"), onClick = onHome,
            modifier = Modifier.testTag("code-project-home"))
        SheetRow(Icons.Rounded.Search, tr(lang, "app.codi.allChats"),
            detail = tr(lang, "app.codi.allChatsHelp"), onClick = onAllChats,
            modifier = Modifier.testTag("code-project-all-chats"))
        Spacer(Modifier.height(10.dp))
        HorizontalDivider(color = Line)
        Spacer(Modifier.height(10.dp))
        Text(tr(lang, "app.codi.chats"), color = Faint, fontSize = GregalSize.caption, fontWeight = FontWeight.Medium,
            modifier = Modifier.padding(start = 4.dp, bottom = 4.dp))
        if (loading && chats.isEmpty()) {
            Row(
                Modifier.fillMaxWidth().padding(horizontal = 4.dp, vertical = 12.dp).testTag("code-project-loading"),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(10.dp),
            ) {
                CircularProgressIndicator(Modifier.size(16.dp), color = tint, strokeWidth = 2.dp)
                Text(tr(lang, "app.codi.loadingChats"), color = Muted, fontSize = GregalSize.small)
            }
        } else if (chats.isEmpty()) {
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
        if (otherProjects.isNotEmpty()) {
            Spacer(Modifier.height(10.dp))
            HorizontalDivider(color = Line)
            Spacer(Modifier.height(10.dp))
            Text(tr(lang, "app.codi.otherProjects"), color = Faint, fontSize = GregalSize.caption,
                fontWeight = FontWeight.Medium, modifier = Modifier.padding(start = 4.dp, bottom = 4.dp))
            otherProjects.forEach { p ->
                SheetRow(
                    label = p.name, detail = p.chats.firstOrNull()?.let { drawerSessionTitle(it, lang) }.orEmpty(),
                    onClick = { onProject(p) }, modifier = Modifier.testTag("code-project-other-" + p.name),
                    leading = {
                        ProjectIconBadge(p.path, p.open, icons,
                            tint = if (p.open) tint else Muted, size = 20.dp)
                    },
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
    icon: ImageVector? = null, label: String, detail: String = "",
    selected: Boolean = false, onClick: () -> Unit, modifier: Modifier = Modifier,
    leading: (@Composable () -> Unit)? = null,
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
        if (leading != null) leading() else if (icon != null) {
            Icon(icon, null, tint = if (selected) tint else Muted, modifier = Modifier.size(20.dp))
        }
        Column(Modifier.weight(1f)) {
            Text(label, color = Ink, fontSize = GregalSize.body,
                fontWeight = if (selected) FontWeight.SemiBold else FontWeight.Normal,
                maxLines = 1, overflow = TextOverflow.Ellipsis)
            if (detail.isNotBlank()) Text(detail, color = if (selected) Muted else Faint,
                fontSize = GregalSize.caption, maxLines = 1, overflow = TextOverflow.Ellipsis)
        }
    }
}
