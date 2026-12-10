package xyz.solanes.gregal.ui
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import androidx.compose.foundation.background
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
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.AccountTree
import androidx.compose.material.icons.rounded.ChevronRight
import androidx.compose.material.icons.rounded.Delete
import androidx.compose.material.icons.rounded.ExpandMore
import androidx.compose.material.icons.rounded.Folder
import androidx.compose.material.icons.rounded.FolderOpen
import androidx.compose.material.icons.rounded.Forum
import androidx.compose.material.icons.rounded.MoreVert
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.semantics.stateDescription
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp

// Les files de la llista de converses (SessionsScreen): capçaleres de
// secció, projectes plegables, converses amb les subsessions niuades i
// «Mostra'n N més». L'ordre i el que surt els decideix sessionRows.

private val IndentStep = 18.dp

@Composable
internal fun SessionHeaderRow(row: SessionRow.Header, lang: String) {
    val label = when (row.section) {
        "projects" -> tr(lang, "app.sess.projects")
        "pinned" -> tr(lang, "app.sess.pinned")
        else -> convGroupLabel(row.section, lang)
    }
    Text(label, color = Muted, fontSize = GregalSize.caption, fontWeight = FontWeight.SemiBold,
        modifier = Modifier.padding(start = 4.dp, top = 16.dp, bottom = 6.dp))
}

@Composable
internal fun SessionProjectRow(row: SessionRow.Project, lang: String, onToggle: () -> Unit) {
    val state = tr(lang, if (row.open) "app.sess.expanded" else "app.sess.collapsed")
    Row(Modifier.fillMaxWidth().clip(GregalShape.large)
        .clickable(role = Role.Button, onClickLabel = tr(lang, if (row.open) "app.sess.collapse" else "app.sess.expand")) { onToggle() }
        .semantics { stateDescription = state }
        .testTag("project-" + row.project.key)
        .heightIn(min = 48.dp).padding(start = 4.dp, end = 12.dp, top = 6.dp, bottom = 6.dp),
        verticalAlignment = Alignment.CenterVertically) {
        Icon(if (row.open) Icons.Rounded.ExpandMore else Icons.Rounded.ChevronRight, null, tint = Muted, modifier = Modifier.size(20.dp))
        Spacer(Modifier.width(6.dp))
        Icon(if (row.open) Icons.Rounded.FolderOpen else Icons.Rounded.Folder, null,
            tint = if (row.current) Sea else Muted, modifier = Modifier.size(19.dp))
        Spacer(Modifier.width(10.dp))
        Column(Modifier.weight(1f)) {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(row.name, color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold,
                    maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f, fill = false))
                if (row.hint.isNotEmpty()) {
                    Spacer(Modifier.width(6.dp))
                    Text(row.hint, color = Faint, fontSize = GregalSize.caption, maxLines = 1, overflow = TextOverflow.Ellipsis)
                }
            }
            if (row.open) Text(row.project.path, color = Faint, fontSize = GregalSize.label, maxLines = 1, overflow = TextOverflow.Ellipsis)
        }
        if (!row.open && row.count > 0) KidsCount(row.count)
    }
}

@Composable
private fun KidsCount(n: Int) {
    Text(n.toString(), color = Muted, fontSize = GregalSize.label, fontWeight = FontWeight.SemiBold,
        modifier = Modifier.clip(RoundedCornerShape(50)).background(SeaSoft(.10f)).padding(horizontal = 7.dp, vertical = 1.dp))
}

/** On és una conversa quan no és on es pinta (vegeu [placeMark]). */
internal data class PlaceMark(val worktree: Boolean, val name: String)

/**
 * La marca del worktree on treballa una conversa o, si és una filla d'un
 * altre repo sota la seva mare, el projecte: obrir-la canvia de carpeta.
 */
internal fun placeMark(s: SessionInfo, place: String): PlaceMark? {
    worktreeOf(s.workspace)?.let { return PlaceMark(true, it.second) }
    val proj = projectOf(s)
    return if (proj.isEmpty() || normPath(proj) == place) null else PlaceMark(false, baseName(proj))
}

/** El títol d'una fila: una conversa buida es diu «Conversa sense títol». Pura. */
internal fun sessionTitle(look: ConvLook, lang: String): String = look.title.ifBlank { tr(lang, "app.sess.untitled") }

/**
 * La línia de sota el títol: tipus, missatges, quan i si és la d'ara. A les
 * subsessions, sense el tipus: amb el sagnat no hi cap, i ja el diu la mare. Pura.
 */
internal fun sessionMeta(s: SessionInfo, kind: ConvKind, isSub: Boolean, lang: String): String {
    val count = if (s.msgs == 1) tr(lang, "app.sess.oneMessage") else tr(lang, "app.sess.messages", s.msgs)
    val kindText = tr(lang, when (kind) { ConvKind.WIND -> "app.sess.kindWind"; ConvKind.GROUP -> "app.sess.kindGroup"; ConvKind.AGENT -> "app.sess.kindAgent" })
    // «01-01 00:00» és la data buida del servidor (cap missatge).
    val whenText = if (s.moment.startsWith("01-01 00:00")) "" else " · " + ago(s.moment, lang = lang)
    return (if (isSub) "" else "$kindText · ") + count + whenText +
        (if (s.current) " · ${tr(lang, "app.sess.current")}" else "")
}

@Composable
internal fun SessionConvRow(
    row: SessionRow.Conv, lang: String, wind: Vent?,
    onOpen: () -> Unit, onToggle: () -> Unit, onDelete: () -> Unit,
) {
    val s = row.s
    val look = s.look()
    val title = sessionTitle(look, lang)
    // Una subsessió (filla d'una altra conversa) va un graó més endins.
    val isSub = row.depth > (if (row.place.isEmpty()) 0 else 1)
    Row(Modifier.fillMaxWidth().padding(start = IndentStep * row.depth).clip(GregalShape.large)
        .background(if (s.current) SeaSoft(.14f) else Color.Transparent)
        .clickable { onOpen() }.testTag("conv-" + s.name)
        .heightIn(min = if (isSub) 60.dp else 72.dp)
        .padding(start = 12.dp, top = 10.dp, bottom = 10.dp, end = 4.dp),
        verticalAlignment = Alignment.CenterVertically) {
        // Una conversa amb un vent porta la seva cara i la rotllana la seva icona;
        // la de l'agent no en porta (era la mateixa bombolla a cada fila). El tipus, en paraules.
        if (wind != null || look.kind == ConvKind.GROUP) {
            Box(Modifier.size(32.dp), contentAlignment = Alignment.Center) {
                if (wind != null) WindFace(size = 28, accent = Color(wind.argb), style = wind.faceStyle)
                else Icon(Icons.Rounded.Forum, null, tint = Muted, modifier = Modifier.size(21.dp))
            }
            Spacer(Modifier.width(12.dp))
        }
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Text(title, fontWeight = if (s.current) FontWeight.SemiBold else FontWeight.Normal, fontSize = GregalSize.body,
                color = if (s.current) Ink else Tinta, maxLines = 2, overflow = TextOverflow.Ellipsis)
            Row(verticalAlignment = Alignment.CenterVertically) {
                Text(sessionMeta(s, look.kind, isSub, lang),
                    fontSize = GregalSize.caption, color = Muted, maxLines = 1, overflow = TextOverflow.Ellipsis,
                    modifier = Modifier.weight(1f, fill = false))
                placeMark(s, row.place)?.let { m ->
                    Spacer(Modifier.width(8.dp))
                    Icon(if (m.worktree) Icons.Rounded.AccountTree else Icons.Rounded.Folder, null, tint = Faint, modifier = Modifier.size(13.dp))
                    Spacer(Modifier.width(3.dp))
                    Text(m.name, fontSize = GregalSize.caption, color = Faint, maxLines = 1, overflow = TextOverflow.Ellipsis)
                }
            }
        }
        if (row.kids > 0) {
            // Plegar la mare amaga les subsessions i en diu quantes.
            val label = tr(lang, "app.sess.subsessions", title)
            val state = tr(lang, if (row.open) "app.sess.expanded" else "app.sess.collapsed")
            Row(Modifier.clip(RoundedCornerShape(50)).clickable(role = Role.Button) { onToggle() }
                .semantics { contentDescription = label; stateDescription = state }
                .testTag("twist-" + s.name)
                .heightIn(min = 40.dp).padding(horizontal = 6.dp),
                verticalAlignment = Alignment.CenterVertically) {
                if (!row.open) KidsCount(row.kids)
                Icon(if (row.open) Icons.Rounded.ExpandMore else Icons.Rounded.ChevronRight, null, tint = Muted, modifier = Modifier.size(22.dp))
            }
        }
        var menu by remember(s.name) { mutableStateOf(false) }
        Box {
            IconButton(onClick = { menu = true }) {
                Icon(Icons.Rounded.MoreVert, tr(lang, "app.goals.more"), tint = Muted)
            }
            DropdownMenu(expanded = menu, onDismissRequest = { menu = false }) {
                // Esborrar una conversa no es desfà: en vermell.
                GregalMenuItem(tr(lang, "app.sess.delete"), { menu = false; onDelete() },
                    icon = Icons.Rounded.Delete, tone = MenuTone.Danger)
            }
        }
    }
}

@Composable
internal fun SessionMoreRow(row: SessionRow.More, lang: String, onClick: () -> Unit) {
    val inProject = row.target != MORE_PROJECTS
    TextButton(onClick = onClick, modifier = Modifier.padding(start = if (inProject) IndentStep + 4.dp else 0.dp)) {
        Text(if (row.all) tr(lang, "app.sess.less") else tr(lang, "app.sess.more", row.hidden), color = Sea, fontSize = GregalSize.caption)
    }
}
