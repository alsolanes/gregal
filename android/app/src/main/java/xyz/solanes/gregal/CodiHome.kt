package xyz.solanes.gregal

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.CreateNewFolder
import androidx.compose.material.icons.rounded.Folder
import androidx.compose.material.icons.rounded.FolderOpen
import androidx.compose.material.icons.rounded.Menu
import androidx.compose.material.icons.rounded.Search
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp

/*
 * La portada de Codi: els projectes i, sota cada un, els seus xats. Es tria un
 * projecte tocant-lo i el que s'escriu a baix hi comença una conversa nova.
 */

internal data class CodiProject(val path: String, val name: String, val open: Boolean, val chats: List<SessionInfo>)

private const val CHATS_PER_PROJECT = 3

/** Els projectes amb els xats més nous: primer l'obert, després per l'últim ús. Pura. */
internal fun codiProjects(sessions: List<SessionInfo>, folders: List<WorkspaceInfo>, current: String): List<CodiProject> {
    val chats = sessions.filter { !it.missing && it.parent.isEmpty() && it.look().kind == ConvKind.AGENT }
        .groupBy { normPath(projectOf(it)) }
    val here = normPath(worktreeOf(current)?.first ?: current)
    val paths = listOf(current) + chats.values.map { projectOf(it.first()) } + folders.filter { !it.missing }.map { it.path }
    return paths.filter { it.isNotBlank() }.distinctBy { normPath(worktreeOf(it)?.first ?: it) }.map { path ->
        val key = normPath(worktreeOf(path)?.first ?: path)
        CodiProject(path, folders.firstOrNull { normPath(it.path) == key }?.name?.ifBlank { null } ?: baseName(path),
            key == here, chats[key].orEmpty().take(CHATS_PER_PROJECT))
    }
}

/** ☰ · Vents | Codi · cerca. */
@Composable
internal fun CodiHomeBar(lang: String, onMenu: () -> Unit, onVents: () -> Unit, onSearch: () -> Unit, modifier: Modifier = Modifier) {
    Row(modifier.fillMaxWidth().statusBarsPadding().padding(horizontal = 4.dp, vertical = 6.dp).testTag("chat-top-bar"),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.SpaceBetween) {
        IconButton(onClick = onMenu) { Icon(Icons.Rounded.Menu, tr(lang, "app.nav.menu"), tint = Ink) }
        ModeSwitcher(lang, AppArea.Code, ventsDot = false, onSelect = { if (it == AppArea.Vents) onVents() }, modifier = Modifier.width(230.dp))
        IconButton(onClick = onSearch, modifier = Modifier.testTag("codi-search")) {
            Icon(Icons.Rounded.Search, if (lang == "en") "All conversations" else "Totes les converses", tint = Ink)
        }
    }
}

@Composable
internal fun CodiHome(
    lang: String, projects: List<CodiProject>, branch: String, working: Boolean,
    onProject: (CodiProject) -> Unit, onChat: (SessionInfo) -> Unit, onFolder: () -> Unit,
    modifier: Modifier = Modifier, bars: PaddingValues = PaddingValues(0.dp), nowMs: Long = System.currentTimeMillis(),
) {
    LazyColumn(modifier.fillMaxSize().testTag("codi-home"), contentPadding = bars) {
        items(projects, key = { it.path }) { p ->
            Column(Modifier.fillMaxWidth().padding(top = 10.dp)) {
                Row(Modifier.fillMaxWidth().clickable(role = Role.Button) { onProject(p) }.semantics { selected = p.open }
                    .testTag("codi-project-" + p.name).heightIn(min = 48.dp).padding(horizontal = 20.dp),
                    verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                    Icon(if (p.open) Icons.Rounded.FolderOpen else Icons.Rounded.Folder, null,
                        tint = if (p.open) Sea else Muted, modifier = Modifier.size(22.dp))
                    Text(p.name, color = Ink, style = GregalType.heading, maxLines = 1, overflow = TextOverflow.Ellipsis,
                        modifier = Modifier.weight(1f, fill = false))
                    if (p.open && branch.isNotBlank()) Text(branch, color = Muted, fontFamily = FontFamily.Monospace,
                        fontSize = GregalSize.caption, maxLines = 1, overflow = TextOverflow.Ellipsis)
                }
                p.chats.forEach { s ->
                    Row(Modifier.fillMaxWidth().clickable(role = Role.Button) { onChat(s) }.heightIn(min = 48.dp)
                        .padding(start = 54.dp, end = 20.dp, top = 6.dp, bottom = 6.dp),
                        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                        Text(drawerSessionTitle(s, lang), color = Tinta, fontSize = GregalSize.body, maxLines = 1,
                            overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f))
                        val busy = working && s.current
                        Text(if (busy) (if (lang == "en") "working" else "treballant") else threadWhen(s.at, lang, nowMs),
                            color = if (busy) Sea else Muted, fontSize = GregalSize.caption,
                            fontWeight = if (busy) FontWeight.SemiBold else FontWeight.Normal, maxLines = 1)
                    }
                }
            }
        }
        item(key = "folder") {
            Row(Modifier.padding(top = 10.dp).fillMaxWidth().clickable(role = Role.Button, onClick = onFolder)
                .testTag("codi-folder").heightIn(min = 52.dp).padding(horizontal = 20.dp),
                verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                Icon(Icons.Rounded.CreateNewFolder, null, tint = Muted, modifier = Modifier.size(22.dp))
                Text(if (lang == "en") "Open or create a project" else "Obre o crea un projecte", color = Muted, fontSize = GregalSize.body)
            }
        }
    }
}
