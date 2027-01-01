package xyz.solanes.gregal

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.rounded.Link
import androidx.compose.foundation.selection.toggleable
import androidx.compose.material3.Switch
import androidx.compose.material.icons.rounded.Alarm
import androidx.compose.material.icons.rounded.Upload
import androidx.compose.material.icons.rounded.Visibility
import androidx.compose.material.icons.rounded.History
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.Article
import androidx.compose.material.icons.automirrored.rounded.Logout
import androidx.compose.material.icons.automirrored.rounded.Undo
import androidx.compose.material.icons.rounded.Dns
import androidx.compose.material.icons.rounded.Folder
import androidx.compose.material.icons.rounded.EditNote
import androidx.compose.material.icons.rounded.Language
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.Code
import androidx.compose.material.icons.rounded.Construction
import androidx.compose.material.icons.rounded.Description
import androidx.compose.material.icons.rounded.FolderOpen
import androidx.compose.material.icons.rounded.Forum
import androidx.compose.material.icons.rounded.Today
import androidx.compose.material.icons.rounded.Schedule
import androidx.compose.material.icons.rounded.Settings
import androidx.compose.material.icons.rounded.Tag
import androidx.compose.material.icons.rounded.Groups
import androidx.compose.material.icons.rounded.ExpandLess
import androidx.compose.material.icons.rounded.ExpandMore
import androidx.compose.material.icons.rounded.Bookmark
import androidx.compose.material.icons.rounded.Person
import androidx.compose.material.icons.rounded.WbSunny
import androidx.compose.material.icons.rounded.AutoAwesome
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.remember
import androidx.compose.foundation.relocation.bringIntoViewRequester
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.material3.DropdownMenu
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.LocalContentColor
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.setValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/**
 * L'únic calaix de l'app, curt: només el que no és a la barra de baix
 * (Avui, les converses i els vents hi són; abans el calaix ho repetia, amb
 * catorze files més). La carpeta de treball a dalt, perquè sempre se sàpiga
 * on treballen; una conversa nova; programar en una carpeta; les eines; i al
 * peu Configuració i tu.
 */
@Composable
fun GregalDrawerContent(
    vm: GregalViewModel,
    lang: String,
    screen: Screen,
    local: Boolean,
    server: String,
    project: String,
    branch: String,
    nav: (Screen) -> Unit,
    close: () -> Unit,
) {
    val user by vm.usuari.collectAsState()
    val panel by vm.ventsPanel.collectAsState()
    CappedFontScale(1.5f) {
        Column(Modifier.fillMaxSize().padding(horizontal = 14.dp, vertical = 8.dp)) {
            Column(Modifier.weight(1f).verticalScroll(rememberScrollState())) {
                var showServer by remember(local, server) { mutableStateOf(false) }
                val switchLabel = tr(lang, if (local) "app.server.add" else "app.server.switch")
                Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.fillMaxWidth()
                    .clip(RoundedCornerShape(16.dp)).clickable(onClickLabel = switchLabel) { showServer = !showServer }
                    .testTag("drawer-server").heightIn(min = 56.dp).padding(horizontal = 6.dp)) {
                    GregalMark(36.dp)
                    Spacer(Modifier.width(12.dp))
                    Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(4.dp)) {
                        Text("Gregal", fontSize = GregalSize.title, fontWeight = FontWeight.Bold, color = Ink, letterSpacing = (-0.3).sp)
                        Text(if (local) tr(lang, "app.server.thisDevice") else if (user.isNotBlank()) "$user · $server" else server, color = Muted, fontSize = GregalSize.caption, maxLines = 1, overflow = TextOverflow.Ellipsis)
                    }
                    Icon(if (showServer) Icons.Rounded.ExpandLess else Icons.Rounded.ExpandMore, null, tint = Muted)
                }
                androidx.compose.animation.AnimatedVisibility(showServer,
                    enter = if (windMotionEnabled()) androidx.compose.animation.expandVertically() else androidx.compose.animation.EnterTransition.None,
                    exit = if (windMotionEnabled()) androidx.compose.animation.shrinkVertically() else androidx.compose.animation.ExitTransition.None) {
                    DrawerRow(switchLabel, false, { close(); vm.switchServer() }, Icons.Rounded.Link)
                }
                Spacer(Modifier.height(10.dp))
                val tasks by vm.windTasks.collectAsState()
                val stack by vm.backStack.collectAsState()
                ModeSwitcher(
                    lang, currentArea(screen, stack),
                    ventsDot = tasks.orEmpty().any { it.running },
                    onSelect = { area -> vm.switchArea(area); close() },
                    modifier = Modifier.fillMaxWidth(),
                )
                Spacer(Modifier.height(12.dp))
                val code = currentArea(screen, stack) == AppArea.Code
                val home = screen == Screen.Company || screen == Screen.Ventet
                val en = lang == "en"
                // Una acció principal, clara: abans era una fila més entre setze.
                NewConversationButton(lang) { close(); if (code) vm.newCodeChat(clearDraft = true) { } else vm.openTab(NavDest.Home) }
                val admin by vm.isAdmin.collectAsState()
                if (code) {
                // El mode persistent (feina llarga al servidor, per rondes, fins que està feta): abans
                // només era al menú «+» del compositor. Al dispositiu no hi ha servidor que el faci córrer.
                if (!local) PersistentCard(lang) { close(); vm.openPersistent("") }
                Spacer(Modifier.height(6.dp))
                    // Programar: converses, projectes i GitHub. L'agenda i els vents són a l'altre mode.
                    DrawerRow(if (en) "Conversations" else "Converses", screen == Screen.Sessions, { nav(Screen.Sessions) }, Icons.Rounded.Forum)
                    DrawerRow(navLabel(lang, NavDest.Projects), screen == Screen.Carpeta, { nav(Screen.Carpeta) }, Icons.Rounded.Folder)
                    // GitHub és de l'administrador del servidor, i al dispositiu no hi ha la CLI gh: només en remot.
                    if (!local && admin) DrawerRow(tr(lang, "app.nav.github"), false, { close(); vm.obreGithub() }, Icons.Rounded.Code)
                } else {
                    // El que es fa servir cada dia, i prou. La resta, sota «Més», plegat.
                    for (dest in listOf(NavDest.Chats, NavDest.Today, NavDest.Work, NavDest.Projects)) {
                        DrawerRow(navLabel(lang, dest), when (dest) {
                            NavDest.Work -> screen == Screen.Feina
                            NavDest.Projects -> screen == Screen.Webs
                            else -> home && panel == dest
                        },
                            { close(); vm.openTab(dest) }, navIcon(dest),
                            badge = if (dest == NavDest.Work) feinaBadge(vm.windAsks.collectAsState().value.size, tasks) else 0)
                    }
                    Spacer(Modifier.height(8.dp))
                    val running = tasks.orEmpty().count { it.running }
                    DrawerRow(tr(lang, "nav.automations"), screen in setOf(Screen.Automatitzacions, Screen.Jobs, Screen.Flows), { nav(Screen.Automatitzacions) }, Icons.Rounded.Alarm, badge = running)
                    DrawerRow(tr(lang, "saved.title"), screen == Screen.Desat, { nav(Screen.Desat) }, Icons.Rounded.Bookmark)
                    val moreScreens = setOf(Screen.Docs, Screen.Notes)
                    var more by remember { mutableStateOf(screen in moreScreens || home && panel == "explore") }
                    DrawerMoreToggle(lang, more) { more = !more }
                    if (more) {
                        DrawerRow(tr(lang, "docs.home"), screen == Screen.Docs, { close(); vm.openDocsHome() }, Icons.AutoMirrored.Rounded.Article)
                        DrawerRow(tr(lang, "nav.notes"), screen == Screen.Notes, { nav(Screen.Notes); vm.loadNotes() }, Icons.Rounded.EditNote)
                        // Explora (biblioteca, wiki, regles, el que ha après…).
                        DrawerRow(ventsCopy(lang, "explore"), home && panel == "explore", { close(); vm.openVentsPanel("explore") }, Icons.Rounded.AutoAwesome)
                        DrawerRow(codeNewLabel(lang), false, { close(); vm.codeInVents() }, Icons.Rounded.Code)
                        // Maleta: enviar-se un APK o un document a si mateix pel servidor, sense serveis externs.
                        if (!local) DrawerRow(if (en) "Send me a file" else "Enviar-me un fitxer", false, { close(); vm.openMaleta() }, Icons.Rounded.Upload)
                    }
                }
                DrawerSection(if (en) "Workspace" else "Espai de treball")
                Box(Modifier.padding(horizontal = 6.dp).clip(RoundedCornerShape(50)).clickable { nav(Screen.Carpeta) }.testTag("drawer-folder")) {
                    ProjectPill(project.ifEmpty { tr(lang, "app.nav.project") }, branch)
                }
                Spacer(Modifier.height(12.dp))
                if (!code && !local) PersistentCard(lang) { close(); vm.openPersistent("") }
                // Un respir abans del peu: l'última fila no queda enganxada a la ratlla.
                Spacer(Modifier.height(8.dp))
            }
            HorizontalDivider(Modifier.padding(vertical = 6.dp, horizontal = 8.dp), color = Line)
            // Tu i la configuració, en una sola fila: abans eren dues (Configuració i el teu nom).
            Row(verticalAlignment = Alignment.CenterVertically) {
                Box(Modifier.weight(1f)) { UserAvatarRow(vm, lang) { nav(Screen.Prefs); vm.openPreferences(PrefsPage.General) } }
                val inSettings = screen == Screen.Settings || screen == Screen.Prefs
                IconButton(onClick = { nav(Screen.Settings) }, modifier = Modifier.testTag("drawer-settings")
                    .semantics { selected = inSettings }) {
                    Icon(Icons.Rounded.Settings, tr(lang, "app.settings.title"), tint = if (inSettings) Sea else Muted)
                }
            }
        }
    }
}

/** El títol d'una fila del calaix: mai en blanc (una conversa sense text es diu «Conversa sense títol»). */
internal fun drawerSessionTitle(s: SessionInfo, lang: String): String = s.displayTitle().ifBlank { tr(lang, "app.sess.untitled") }

/** Les converses del calaix de Codi: les cinc més noves del projecte obert (com la portada del xat) i l'oberta, si és més vella. */
internal fun drawerRecentSessions(sessions: List<SessionInfo>, project: String, max: Int = 5): List<SessionInfo> {
    val mine = sessions.filter {
        !it.missing && (sameProject(projectOf(it), project) || sameProject(it.workspace, project))
    }
    val top = mine.take(max)
    val open = mine.drop(max).firstOrNull { it.current }
    return if (open != null) top + open else top
}

@Composable
private fun DrawerSection(label: String) {
    Text(
        label, fontSize = GregalSize.caption, fontWeight = FontWeight.SemiBold, color = Muted,
        modifier = Modifier.padding(start = 14.dp, top = 12.dp, bottom = 4.dp),
    )
}

@Composable
private fun DrawerRow(label: String, selected: Boolean, onClick: () -> Unit, icon: ImageVector, muted: Boolean = false, badge: Int = 0) =
    DrawerRow(label, selected, onClick, muted, badge) { Icon(icon, null, modifier = Modifier.size(22.dp)) }

/** Files tàctils de 48 dp, amb selecció suau i sense indicador duplicat. */
@Composable
private fun DrawerRow(label: String, selected: Boolean, onClick: () -> Unit, muted: Boolean = false, badge: Int = 0,
                      trailing: (@Composable () -> Unit)? = null, icon: @Composable () -> Unit) {
    val shape = RoundedCornerShape(12.dp)
    Row(
        Modifier.fillMaxWidth().clip(shape)
            .background(if (selected) SeaSoft(0.11f) else Color.Transparent)
            .clickable(onClick = onClick)
            .semantics { this.selected = selected }
            .heightIn(min = 48.dp).padding(horizontal = 14.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        CompositionLocalProvider(LocalContentColor provides when { selected -> Sea; muted -> Faint; else -> Muted }) {
            Box(Modifier.size(24.dp), contentAlignment = Alignment.Center) { icon() }
        }
        Spacer(Modifier.width(12.dp))
        Text(
            label, fontSize = GregalSize.body, fontWeight = if (selected) FontWeight.SemiBold else FontWeight.Normal,
            color = when { selected -> Ink; muted -> Muted; else -> Tinta },
            maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f),
        )
        if (badge > 0) Box(Modifier.background(Sea, CircleShape).padding(horizontal = 7.dp, vertical = 1.dp)) {
            Text(badge.toString(), color = OnSea, fontSize = GregalSize.label, fontWeight = FontWeight.Bold)
        }
        trailing?.invoke()

    }
}

/**
 * Els vents del calaix: primer els que tenen novetats per llegir, després els
 * cinc amb l'últim missatge més recent (sense Gregal, que va a part); si n'hi
 * ha menys, els primers de la llista.
 */
internal fun drawerRecentWinds(winds: List<Wind>, chats: Map<String, List<GregalViewModel.PetMsg>>, news: Map<String, Int> = emptyMap(), max: Int = 5): List<Wind> {
    val others = winds.filter { it.id != "gregal" }
    val last = { w: Wind -> chats[w.id].orEmpty().maxOfOrNull { it.ts } ?: 0L }
    val fresh = others.filter { (news[it.id] ?: 0) > 0 }
    val used = others.filter { last(it) > 0 && it !in fresh }.sortedByDescending(last)
    return (fresh + used + others.filterNot { it in used || it in fresh }).take(max)
}
