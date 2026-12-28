package xyz.solanes.gregal

import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.*
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.*
import kotlinx.coroutines.flow.update

internal data class ChatPersistence(val enabled: Boolean = false, val sending: Boolean = false, val task: String = "", val revision: Long = 0)

internal enum class PersistentChatAction { TOGGLE, TASK }

internal fun persistentAction(text: String, enabled: Boolean): PersistentChatAction? = when {
    ImageRefs.strip(text).trim().equals("/persistent", true) -> PersistentChatAction.TOGGLE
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
        persistentChats.update { it + (id to mode.copy(enabled = !mode.enabled, revision = mode.revision + 1, task = "")) }
        notify(if (mode.enabled) {
            if (en) "Persistent off" else "Mode persistent desactivat"
        } else if (en) "Persistent on · /persistent to turn off" else "Mode persistent actiu · /persistent per desactivar")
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

@Composable
internal fun PersistentHint(vm: GregalViewModel, key: String, lang: String) {
    val modes by vm.persistentChats.collectAsState()
    val id = vm.companionEpoch.toString() + ":" + key
    val mode = modes[id] ?: return
    DisposableEffect(vm, id) {
        onDispose {
            vm.persistentChats.update { all ->
                val latest = all[id]
                if (latest?.sending == true) all + (id to latest.copy(revision = latest.revision + 1)) else all
            }
        }
    }
    if (mode.enabled || mode.sending) {
        TextButton(onClick = { vm.openPersistent("", mode.task) }, enabled = !mode.sending) {
            Text(when {
                mode.sending -> if (lang == "en") "Persistent · Sending…" else "Persistent · Enviant…"
                mode.task.isNotEmpty() -> if (lang == "en") "Persistent · View task" else "Persistent · Veure la feina"
                else -> if (lang == "en") "Persistent · On" else "Persistent · Actiu"
            }, fontSize = GregalSize.caption)
        }
    }
}
