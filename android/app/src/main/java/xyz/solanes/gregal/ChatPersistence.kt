package xyz.solanes.gregal

import androidx.compose.foundation.layout.*
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.ChatBubbleOutline
import androidx.compose.material.icons.rounded.Memory
import androidx.compose.foundation.clickable
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.ui.draw.clip
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.sp
import androidx.compose.material.icons.rounded.Flag
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.unit.dp
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.*
import kotlinx.coroutines.flow.update

internal data class ChatPersistence(val enabled: Boolean = false, val sending: Boolean = false, val task: String = "", val revision: Long = 0, val inline: Boolean = false)

internal fun ChatPersistence.selectMode(command: String) = copy(
    enabled = command.lowercase() in listOf("/goal", "/objectiu") && !enabled,
    inline = command.equals("/persistent", true) && !inline,
    revision = revision + 1, task = ""
)

internal fun GregalViewModel.inlineMode(key: String) = persistentChats.value["$companionEpoch:$key"]?.inline == true

private fun privateComposer(key: String) = key.startsWith("wind:") || key.startsWith("code:") || key.startsWith("home:")

internal enum class PersistentChatAction { TOGGLE, TASK }

internal fun persistentAction(text: String, enabled: Boolean): PersistentChatAction? = when {
    ImageRefs.strip(text).trim().lowercase() in listOf("/persistent", "/goal", "/objectiu", "/normal") -> PersistentChatAction.TOGGLE
    enabled && text.isNotBlank() -> PersistentChatAction.TASK
    else -> null
}

internal fun PersistentChatAction.label(lang: String): String = when (this) {
    PersistentChatAction.TOGGLE -> if (lang == "en") "Toggle persistent mode" else "Canvia el mode persistent"
    PersistentChatAction.TASK -> if (lang == "en") "Send persistent task" else "Envia la tasca persistent"
}

internal fun persistentChatSpec(index: PersistentIndex, text: String, scope: String) =
    PersistentSpec(text.trim(), scope, minOf(120, index.maxMinutes), minOf(60, index.maxRounds))

internal fun GregalViewModel.chatPersistence(
    key: String, text: String, attachments: Boolean = false, wind: String = "",
    current: () -> Boolean = { true }, clear: () -> Unit,
): Boolean {
    val source = conn.value
    val epoch = companionEpoch
    val id = "$epoch:$key"
    val mode = persistentChats.value[id] ?: ChatPersistence()
    val en = _idioma.value == "en"
    val task = text.trim()
    val action = persistentAction(task, mode.enabled) ?: return false
    if (ImageRefs.strip(task) != task) {
        notify(if (en) "Remove the photo before using persistent mode. Your draft is safe."
            else "Treu la foto abans de fer servir el mode persistent. Es conserva l’esborrany.")
        return true
    }
    if (action == PersistentChatAction.TOGGLE) {
        clear()
        if (source.local) {
            notify(if (en) "Persistent requires a server" else "El mode persistent necessita un servidor")
            return true
        }
        if (task.equals("/persistent", true) && !privateComposer(key)) {
            notify(if (en) "Persistent requires a private thread" else "Persistent necessita un fil privat")
            return true
        }
        persistentChats.update { it + (id to mode.selectMode(task)) }
        return true
    }
    if (mode.sending || task.isBlank()) return true
    if (attachments) {
        notify(if (en) "Remove attachments before sending a persistent task" else "Treu els adjunts abans d’enviar una tasca persistent")
        return true
    }
    if (task.length > 6000) {
        notify(if (en) "Limit of 6,000 characters" else "Límit de 6.000 caràcters")
        return true
    }
    persistentChats.update { it + (id to mode.copy(sending = true)) }
    viewModelScope.launch {
        var posted = false
        try {
            val api = source.api()
            val index = withContext(Dispatchers.IO) { api.persistentIndex() }
            if (!isCompanionOrigin(source, epoch) || persistentChats.value[id]?.revision != mode.revision || !current()) return@launch
            if (wind.isNotEmpty() && !index.windDrafts) {
                notify(if (en) "Update the server to use this wind in persistent mode. Your text is safe."
                    else "Actualitza el servidor per fer servir aquest vent en mode persistent. El text es conserva.")
                return@launch
            }
            val spec = persistentChatSpec(index, task, if (key.startsWith("code:")) "code" else "draft")
            val body = index.models[spec.scope]?.let { persistentRun(index, spec, it, wind = wind) }
            if (body == null) {
                notify(if (en) "Check the model and workspace in Work" else "Revisa el model i el projecte a Feina")
                return@launch
            }
            if (index.draftRecovery && spec.scope == "draft") body.put("autoRecover", true)
            posted = true
            val detail = withContext(Dispatchers.IO) { api.persistentSubmit(body) }
            if (!isCompanionOrigin(source, epoch)) return@launch
            if (persistentChats.value[id]?.revision == mode.revision) {
                if (current()) clear()
                persistentChats.update { it + (id to it.getValue(id).copy(task = detail.id)) }
            }
            notify(if (en) "Task sent · Work → Persistent" else "Tasca enviada · Feina → Persistent")
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            if (isCompanionOrigin(source, epoch)) notify(persistentFailure(e, en, posted))
        } finally {
            persistentChats.update { all -> all[id]?.let { all + (id to it.copy(sending = false)) } ?: all }
        }
    }
    return true
}

/** El mode de treball del fil, amb una icona per estat i el nom al contentDescription. */
private enum class ComposerMode(val icon: ImageVector, val ca: String, val en: String) {
    NORMAL(Icons.Rounded.ChatBubbleOutline, "Normal", "Normal"),
    PERSISTENT(Icons.Rounded.Refresh, "Persistent", "Persistent"),
    GOAL(Icons.Rounded.Flag, "Objectiu", "Goal"),
    SENDING(Icons.Rounded.Refresh, "Enviant…", "Sending…");

    fun label(lang: String) = if (lang == "en") en else ca
}

private fun ChatPersistence.composerMode() = when {
    sending -> ComposerMode.SENDING
    inline -> ComposerMode.PERSISTENT
    enabled -> ComposerMode.GOAL
    else -> ComposerMode.NORMAL
}

// Keep the full name in the picker and TalkBack. Only the inline label is abbreviated.
internal fun composerLabels(model: String): List<String> {
    val name = composerModelLabel(model).ifBlank { "Auto" }
    val parts = name.split(' ')
    val version = parts.firstOrNull { part -> part.any { it.isDigit() } }
    val short = if (version != null && version != parts.first() && version != parts.last()) "$version ${parts.last()}" else parts.first()
    return listOfNotNull(name, short, version, parts.first()).filter { it.isNotBlank() }.distinct()
}

@Composable
internal fun RowScope.ComposerSelectors(
    mode: (@Composable () -> Unit)?, model: String, description: String, tag: String,
    picked: Boolean, onModel: (() -> Unit)?,
    thinking: (@Composable () -> Unit)? = null, menu: @Composable () -> Unit = {},
) {
    mode?.invoke()
    if (onModel != null) {
        BoxWithConstraints(Modifier.weight(1f).height(GregalChat.composerControl).testTag(tag)
            .clip(RoundedCornerShape(18.dp))
            .clickable(role = Role.Button, onClick = onModel)
            .semantics { contentDescription = description }, contentAlignment = Alignment.Center) {
            val style = androidx.compose.material3.LocalTextStyle.current.copy(
                fontSize = 12.sp, lineHeight = 16.sp, fontWeight = FontWeight.Medium)
            val measurer = androidx.compose.ui.text.rememberTextMeasurer()
            val available = constraints.maxWidth - with(androidx.compose.ui.platform.LocalDensity.current) { 20.dp.roundToPx() }
            val label = remember(model, available, measurer, style) {
                val choices = composerLabels(model)
                choices.firstOrNull { measurer.measure(it, style, maxLines = 1).size.width <= available }
                    ?: choices.minBy { it.length }
            }
            val width = maxWidth
            val tint = if (picked) Sea else Muted
            Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.Center) {
                if (width < 44.dp) Icon(Icons.Rounded.Memory, null, tint = tint, modifier = Modifier.size(19.dp))
                else Text(label, color = Ink, style = style, maxLines = 1, overflow = TextOverflow.Ellipsis,
                    modifier = Modifier.weight(1f, fill = false))
                if (width >= 64.dp) Icon(androidx.compose.ui.res.painterResource(R.drawable.lucide_chevron_down),
                    null, tint = tint, modifier = Modifier.size(16.dp))
            }
            menu()
        }
    } else Spacer(Modifier.weight(1f))
    thinking?.invoke()
}

@Composable
internal fun NormalModeButton(description: String, modifier: Modifier = Modifier, onClick: () -> Unit) {
    IconButton(onClick = onClick, modifier = modifier.size(GregalChat.composerControl).testTag("persistent-mode")) {
        Icon(androidx.compose.ui.res.painterResource(R.drawable.lucide_message_circle), description, tint = Ink, modifier = Modifier.size(GregalChat.composerIcon))
    }
}

@Composable
internal fun PersistentModePill(vm: GregalViewModel, key: String, lang: String, modifier: Modifier = Modifier) {
    if (vm.conn.value.local) return
    val modes by vm.persistentChats.collectAsState()
    val id = vm.companionEpoch.toString() + ":" + key
    val mode = modes[id] ?: ChatPersistence()
    DisposableEffect(vm, id) {
        onDispose {
            vm.persistentChats.update { all ->
                val latest = all[id]
                if (latest?.sending == true) all + (id to latest.copy(revision = latest.revision + 1)) else all
            }
        }
    }
    val current = mode.composerMode()
    val label = current.label(lang)
    val describe = when (current) {
        ComposerMode.NORMAL -> if (lang == "en") "Normal · Work in this thread" else "Normal · Treballa en aquest fil"
        ComposerMode.PERSISTENT -> if (lang == "en") "Persistent · Continue in this thread" else "Persistent · Continua al fil"
        ComposerMode.GOAL -> if (lang == "en") "Goal · Independent task in Work" else "Objectiu · Feina independent a Feina"
        ComposerMode.SENDING -> label
    }
    var open by remember(id) { mutableStateOf(false) }
    if (current == ComposerMode.NORMAL) {
        NormalModeButton(describe, modifier) { open = true }
    } else {
        IconButton(onClick = { open = true }, enabled = !mode.sending,
            modifier = modifier.size(GregalChat.composerControl).testTag("persistent-mode")) {
            Icon(current.icon, describe, tint = Sea, modifier = Modifier.size(GregalChat.composerIcon))
        }
    }
    GregalMenu(open, { open = false }) {
        Text(if (lang == "en") "Chat mode" else "Mode de xat", color = Ink, fontWeight = FontWeight.SemiBold,
            modifier = Modifier.padding(horizontal = 20.dp, vertical = 12.dp))
        @Composable
        fun option(item: ComposerMode, command: String, ca: String, en: String) {
            GregalMenuItem(item.label(lang), {
                open = false
                vm.persistentChats.update { all ->
                    val latest = all[id] ?: ChatPersistence()
                    if (latest.sending || latest.composerMode() == item) all
                    else all + (id to latest.selectMode(command))
                }
            }, modifier = Modifier.testTag("choose-" + item.name), icon = item.icon,
                checked = current == item, help = if (lang == "en") en else ca)
        }
        option(ComposerMode.NORMAL, "/normal", "Respon al fil sense revisió extra.", "Reply here without an extra review.")
        if (privateComposer(key)) option(ComposerMode.PERSISTENT, "/persistent",
            "Revisa la resposta al fil si queda temps.", "Review the reply here if time allows.")
        option(ComposerMode.GOAL, "/goal", "Crea una tasca a Feina sense historial ni adjunts.", "Start a task in Work without history or attachments.")
    }
}

@Composable
internal fun PersistentHint(vm: GregalViewModel, key: String, lang: String, taskOnly: Boolean = false) {
    if (vm.conn.value.local) return
    val modes by vm.persistentChats.collectAsState()
    val mode = modes[vm.companionEpoch.toString() + ":" + key] ?: ChatPersistence()
    Row(verticalAlignment = Alignment.CenterVertically) {
        if (!taskOnly) PersistentModePill(vm, key, lang)
        if (mode.task.isNotEmpty()) TextButton(onClick = { vm.openPersistent("", mode.task) },
            contentPadding = PaddingValues(horizontal = 6.dp)) {
            Text(if (lang == "en") "View task" else "Veure la feina", fontSize = GregalSize.caption)
        }
    }
}
