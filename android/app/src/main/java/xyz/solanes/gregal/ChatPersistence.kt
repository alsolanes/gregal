package xyz.solanes.gregal

import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.size
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.NavigateNext
import androidx.compose.material.icons.rounded.Flag
import androidx.compose.material.icons.rounded.Refresh
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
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
    NORMAL(Icons.AutoMirrored.Rounded.NavigateNext, "Normal", "Normal"),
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

private fun ChatPersistence.nextModeCommand(privateThread: Boolean) = when {
    enabled -> "/normal"
    inline || !privateThread -> "/goal"
    else -> "/persistent"
}

/** El selector Normal / Persistent / Objectiu, dins del compositor de Codi. */
@Composable
internal fun PersistentModePill(vm: GregalViewModel, key: String, lang: String, modifier: Modifier = Modifier,
                                chevron: Boolean = true) {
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
    Row(modifier, verticalAlignment = Alignment.CenterVertically) {
        CodiPill(label, onClick = {
            val command = mode.nextModeCommand(privateComposer(key))
            vm.persistentChats.update { it + (id to mode.selectMode(command)) }
        }, modifier = Modifier.testTag("persistent-mode"), enabled = !mode.sending, compact = true, describe = describe,
            icon = current.icon, chevron = chevron)
        if (mode.task.isNotEmpty()) TextButton(onClick = { vm.openPersistent("", mode.task) },
            contentPadding = PaddingValues(horizontal = 6.dp)) {
            Text(if (lang == "en") "View task" else "Veure la feina", fontSize = GregalSize.label)
        }
    }
}

/** Icona del mode als xats dels vents: l'estat actiu es veu al color i el nom al contentDescription. */
@Composable
internal fun PersistentHint(vm: GregalViewModel, key: String, lang: String) {
    val modes by vm.persistentChats.collectAsState()
    val id = vm.companionEpoch.toString() + ":" + key
    if (vm.conn.value.local) return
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
    val active = current != ComposerMode.NORMAL
    Row(verticalAlignment = Alignment.CenterVertically) {
        val tint = if (active) Sea else Muted
        IconButton(
            onClick = {
                val command = mode.nextModeCommand(privateComposer(key))
                vm.persistentChats.update { it + (id to mode.selectMode(command)) }
            },
            enabled = !mode.sending,
            modifier = Modifier.size(34.dp).testTag("persistent-mode")
                .semantics { contentDescription = describe },
        ) {
            Icon(current.icon, null, tint = tint, modifier = Modifier.size(18.dp))
        }
        if (mode.task.isNotEmpty()) TextButton(onClick = { vm.openPersistent("", mode.task) },
            contentPadding = PaddingValues(horizontal = 6.dp)) {
            Text(if (lang == "en") "View task" else "Veure la feina", fontSize = GregalSize.caption)
        }
    }
}
