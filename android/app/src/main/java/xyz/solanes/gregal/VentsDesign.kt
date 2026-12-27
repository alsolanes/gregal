package xyz.solanes.gregal

import androidx.compose.material.icons.rounded.Terminal
import androidx.compose.material.icons.rounded.History
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.rememberScrollState

import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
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
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.AutoAwesome
import androidx.compose.material.icons.rounded.AutoStories
import androidx.compose.material.icons.rounded.Shield
import androidx.compose.material.icons.rounded.Bolt
import androidx.compose.material.icons.rounded.Face
import androidx.compose.material.icons.rounded.Construction
import androidx.compose.material.icons.rounded.EditNote
import androidx.compose.material.icons.rounded.Folder
import androidx.compose.material.icons.rounded.FolderOpen
import androidx.compose.material.icons.rounded.Groups
import androidx.compose.material.icons.rounded.Schedule
import androidx.compose.material.icons.rounded.SportsSoccer
import androidx.compose.material3.FilterChip
import androidx.compose.material3.TextButton
import androidx.compose.material3.Icon
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.setValue
import androidx.compose.runtime.remember
import androidx.compose.runtime.mutableStateOf
import androidx.compose.material.icons.rounded.Tune
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

// ventsCopy resol el text per clau a AppStrings: si una clau faltés, el
// fallback és la clau catalana existent, mai el nom de la clau pintat.
internal fun ventsCopy(lang: String, key: String): String = tr(lang, "vnts.$key")

@Composable
internal fun VentsInboxFilters(lang: String, selected: String, unread: Int = 0, onSelected: (String) -> Unit) {
    var more by remember { mutableStateOf(false) }
    val primary = listOf("all", "unread", "pinned")
    val extra = listOf("history", "groups", "code")
    fun label(key: String) = when (key) {
        "all" -> if (lang == "en") "All" else "Tots"
        "pinned" -> if (lang == "en") "Pinned" else "Fixats"
        "history" -> if (lang == "en") "History" else "Historial"
        else -> ventsCopy(lang, key)
    }
    Row(Modifier.fillMaxWidth().padding(start = 16.dp, end = 8.dp, top = 6.dp, bottom = 6.dp),
        verticalAlignment = Alignment.CenterVertically) {
        Row(Modifier.weight(1f).horizontalScroll(rememberScrollState()), horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            val filters = if (selected in extra) listOf("all", selected) else primary
            filters.forEach { key ->
                val active = key == selected
                FilterChip(border = null, selected = active, onClick = { onSelected(key) }, shape = RoundedCornerShape(50),
                    colors = androidx.compose.material3.FilterChipDefaults.filterChipColors(
                        containerColor = SuperficieAlta, labelColor = Muted,
                        selectedContainerColor = Sea, selectedLabelColor = OnSea),
                    label = {
                        Text(label(key), fontSize = 14.sp, fontWeight = if (active) FontWeight.Bold else FontWeight.Normal)
                        if (key == "unread" && unread > 0) Text(" " + unreadBadge(unread), fontWeight = FontWeight.Bold)
                    })
            }
        }
        Box {
            androidx.compose.material3.IconButton(onClick = { more = true }) {
                Icon(Icons.Rounded.Tune, if (lang == "en") "More filters" else "Més filtres", tint = Muted)
            }
            GregalMenu(expanded = more, onDismissRequest = { more = false }) {
                extra.forEach { key ->
                    GregalMenuItem(label(key), { more = false; onSelected(key) }, icon = when (key) {
                        "history" -> Icons.Rounded.History
                        "groups" -> Icons.Rounded.Groups
                        else -> Icons.Rounded.Terminal
                    })
                }
            }
        }
    }
}

/**
 * L'esquelet d'una conversa mentre el fil arriba del servidor: bombolles
 * alternes que respiren amb un accent suau. Substitueix el «comença la
 * conversa» que sortia un instant i marxava — obrir un xat amb historial no
 * hauria de semblar un xat buit.
 */
@Composable
internal fun ChatSkeleton(accent: Color, modifier: Modifier = Modifier) {
    val respiracio = rememberInfiniteTransition(label = "esquelet")
    val glow by respiracio.animateFloat(
        initialValue = 0.35f, targetValue = 0.9f,
        animationSpec = infiniteRepeatable(tween(850), RepeatMode.Reverse), label = "glow",
    )
    Column(
        modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 20.dp),
        // Amb [modifier] a tota l'alçada (el xat obert), les bombolles s'ancoren
        // a baix, com el fil que està arribant: el que es veu mentre espera és
        // ja el final, no el principi. Sense alçada fixada, no canvia res.
        verticalArrangement = Arrangement.spacedBy(12.dp, Alignment.Bottom),
    ) {
        // Amplades i costats com una conversa de debò: la del vent a l'esquerra,
        // les teves a la dreta.
        listOf(
            Triple(0.56f, false, 34.dp),
            Triple(0.74f, true, 34.dp),
            Triple(0.42f, false, 34.dp),
            Triple(0.64f, true, 34.dp),
        ).forEach { (amplada, meu, alt) ->
            Box(
                Modifier.align(if (meu) Alignment.End else Alignment.Start)
                    .fillMaxWidth(amplada).height(alt)
                    .clip(RoundedCornerShape(18.dp))
                    .background(if (meu) SuperficieAlta.copy(alpha = 0.55f + 0.25f * glow)
                    else accent.copy(alpha = 0.10f + 0.18f * glow)),
            )
        }
    }
}

@Composable
internal fun VentsExploreSheet(
    lang: String,
    showCorner: Boolean,
    showGames: Boolean,
    onCorner: () -> Unit,
    onGames: () -> Unit,
    onLibrary: () -> Unit,
    onProgramats: (() -> Unit)? = null,
    onSaved: (() -> Unit)? = null,
    onWiki: (() -> Unit)? = null,
    onFeines: (() -> Unit)? = null,
    onRules: (() -> Unit)? = null,
    onFes: (() -> Unit)? = null,
    onApres: (() -> Unit)? = null,
    onCrew: (() -> Unit)? = null,
    onWorkspace: (() -> Unit)? = null,
) {
    val en = lang == "en"
    Column(Modifier.fillMaxWidth().padding(horizontal = 20.dp, vertical = 8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.padding(bottom = 2.dp)) {
            Icon(Icons.Rounded.AutoAwesome, null, tint = Sea, modifier = Modifier.size(18.dp))
            Text(ventsCopy(lang, "explore"), color = Ink, fontSize = GregalSize.large, modifier = Modifier.padding(start = 8.dp))
        }
        if (onFes != null) ExploreRow(lang, if (en) "Do" else "Fes", if (en) "Templates: today list, email triage, compare prices…" else "Plantilles: llista del dia, triatge del correu, compara preus…", Icons.Rounded.Bolt, onFes)
        if (onSaved != null) ExploreRow(lang, tr(lang, "saved.title"), tr(lang, "explore.saved"), Icons.Rounded.Folder, onSaved)
        if (onCrew != null) ExploreRow(lang, tr(lang, "app.crew.title"), ventsCopy(lang, "explore.crew"), Icons.Rounded.Groups, onCrew)
        if (onFeines != null) ExploreRow(lang, tr(lang, "app.feines.title"), ventsCopy(lang, "explore.feines"), Icons.Rounded.Construction, onFeines)
        if (onApres != null) ExploreRow(lang, apresCopy(lang, "title"), if (en) "What it has learned about you, to forget anything" else "El que ha après de tu, per oblidar el que vulguis", Icons.Rounded.Face, onApres)
        if (onRules != null) ExploreRow(lang, rulesCopy(lang, "title"), if (en) "What it can do alone, what it asks and what never" else "Què pot fer sol, què pregunta i què mai", Icons.Rounded.Shield, onRules)
        if (onProgramats != null) ExploreRow(lang, tr(lang, "app.programats.open"), ventsCopy(lang, "explore.programats"), Icons.Rounded.Schedule, onProgramats)
        if (onWiki != null) ExploreRow(lang, tr(lang, "app.wiki.open"), ventsCopy(lang, "explore.wiki"), Icons.Rounded.AutoStories, onWiki)
        if (onWorkspace != null) ExploreRow(lang, tr(lang, "app.carpeta.title"), ventsCopy(lang, "explore.workspace"), Icons.Rounded.FolderOpen, onWorkspace)
        if (showCorner) ExploreRow(lang, ventsCopy(lang, "raco"), ventsCopy(lang, "explore.raco"), Icons.Rounded.EditNote, onCorner)
        if (showGames) ExploreRow(lang, ventsCopy(lang, "games"), ventsCopy(lang, "explore.games"), Icons.Rounded.SportsSoccer, onGames)
        ExploreRow(lang, ventsCopy(lang, "library"), ventsCopy(lang, "explore.library"), Icons.Rounded.Folder, onLibrary)
    }
}

@Composable
internal fun EmptyInboxFilter(lang: String, filter: String, actionLabel: String? = null, onAction: (() -> Unit)? = null) {
    Column(Modifier.fillMaxWidth().padding(horizontal = 28.dp, vertical = 44.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(ventsCopy(lang, filter), color = Ink, fontSize = GregalSize.large)
        Text(
            if (filter == "groups") {
                if (lang == "en") "Group conversations will appear here." else "Les converses de grup apareixeran aquí."
            } else if (filter == "code") {
                if (lang == "en") "Code conversations, each in its folder, will appear here." else "Les converses de codi, cadascuna a la seva carpeta, apareixeran aquí."
            } else {
                if (lang == "en") "You are caught up. New proactive updates will appear here." else "Estàs al dia. Els avisos nous apareixeran aquí."
            },
            color = Muted, fontSize = GregalSize.body,
        )
        // Un filtre buit no és un carreró: sempre hi ha una sortida visible.
        if (actionLabel != null && onAction != null) {
            TextButton(onClick = onAction) { Text(actionLabel, color = Sea) }
        }
    }
}

@Composable
private fun ExploreRow(@Suppress("UNUSED_PARAMETER") lang: String, title: String, subtitle: String, icon: ImageVector, onClick: () -> Unit) {
    Row(
        Modifier.fillMaxWidth().heightIn(min = 56.dp).clip(GregalShape.md).clickable(onClick = onClick)
            .background(SuperficieAlta.copy(alpha = .42f)).padding(horizontal = 14.dp, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Icon(icon, null, tint = Sea, modifier = Modifier.size(20.dp))
        Column(Modifier.padding(start = 12.dp), verticalArrangement = Arrangement.spacedBy(1.dp)) {
            Text(title, color = Ink, style = GregalType.body, fontWeight = FontWeight.Medium)
            Text(subtitle, color = Muted, style = GregalType.caption)
        }
    }
}
