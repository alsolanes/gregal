package xyz.solanes.gregal

import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.*
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.*
import kotlinx.coroutines.flow.update

internal data class ChatPersistence(val enabled: Boolean = false, val sending: Boolean = false, val task: String = "")

internal fun persistentChatSpec(index: PersistentIndex, text: String, scope: String) =
    PersistentSpec(text.trim(), scope, minOf(120, index.maxMinutes), minOf(60, index.maxRounds))

internal fun GregalViewModel.chatPersistence(key: String, text: String, attachments: Boolean = false, clear: () -> Unit): Boolean {
    val source = conn.value
    val epoch = companionEpoch
    val id = "$epoch:$key"
    val mode = persistentChats.value[id] ?: ChatPersistence()
    val en = _idioma.value == "en"
    val task = text.trim()
    if (task.equals("/persistent", true)) {
        clear()
        if (source.local) {
            notify(if (en) "Persistent requires a server" else "El mode persistent necessita un servidor")
            return true
        }
        persistentChats.update { it + (id to mode.copy(enabled = !mode.enabled)) }
        notify(if (mode.enabled) {
            if (en) "Persistent off" else "Mode persistent desactivat"
        } else if (en) "Persistent on · /persistent to turn off" else "Mode persistent actiu · /persistent per desactivar")
        return true
    }
    if (!mode.enabled) return false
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
            if (!isCompanionOrigin(source, epoch) || persistentChats.value[id]?.enabled != true) return@launch
            val spec = persistentChatSpec(index, task, if (key.startsWith("code:")) "code" else "draft")
            val body = index.models[spec.scope]?.let { persistentRun(index, spec, it) }
            if (body == null) {
                notify(if (en) "Check the model and workspace in Work" else "Revisa el model i el projecte a Feina")
                return@launch
            }
            posted = true
            val detail = withContext(Dispatchers.IO) { api.persistentSubmit(body) }
            if (!isCompanionOrigin(source, epoch)) return@launch
            clear()
            persistentChats.update { it + (id to (it[id] ?: mode).copy(task = detail.id)) }
            notify(if (en) "Task sent · Work → Persistent" else "Tasca enviada · Feina → Persistent")
        } catch (e: CancellationException) {
            throw e
        } catch (e: Exception) {
            if (isCompanionOrigin(source, epoch)) notify(if (posted) {
                if (en) "Check Work before resending" else "Comprova Feina abans de tornar-la a enviar"
            } else if (en) "Cannot reach the server" else "No s’ha pogut connectar al servidor")
        } finally {
            persistentChats.update { it + (id to (it[id] ?: mode).copy(sending = false)) }
        }
    }
    return true
}

@Composable
internal fun PersistentHint(vm: GregalViewModel, key: String, lang: String) {
    val modes by vm.persistentChats.collectAsState()
    val mode = modes[vm.companionEpoch.toString() + ":" + key] ?: return
    if (mode.enabled || mode.sending) {
        TextButton(onClick = { vm.openPersistent("") }) {
            Text(when {
                mode.sending -> if (lang == "en") "Persistent · Sending…" else "Persistent · Enviant…"
                mode.task.isNotEmpty() -> if (lang == "en") "Persistent · View tasks" else "Persistent · Veure les feines"
                else -> if (lang == "en") "Persistent · On" else "Persistent · Actiu"
            }, fontSize = GregalSize.caption)
        }
    }
}
