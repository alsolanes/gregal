package xyz.solanes.gregal

import android.content.Context
import android.content.Intent
import android.speech.RecognizerIntent
import android.speech.tts.TextToSpeech
import android.speech.tts.UtteranceProgressListener
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.size
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.VolumeUp
import androidx.compose.material.icons.rounded.Stop
import androidx.compose.material.icons.rounded.GraphicEq
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.unit.sp
import androidx.compose.runtime.setValue
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import java.util.Locale

/**
 * La veu dels Vents, com als grans assistents: dictar al camp (el reconeixedor
 * del sistema, sense permís de micròfon) i escoltar una resposta (el motor de
 * veu del telèfon). Tot local i opcional: si el telèfon no en té, els botons no
 * surten.
 */

internal fun voiceCopy(lang: String, key: String): String {
    val en = lang == "en"
    return when (key) {
        "dictate" -> if (en) "Dictate" else "Dicta"
        "listen" -> if (en) "Read aloud" else "Llegeix en veu alta"
        "stop" -> if (en) "Stop reading" else "Atura la lectura"
        "prompt" -> if (en) "Speak now" else "Parla ara"
        else -> key
    }
}

/** El que es llegeix en veu alta: sense marques, codi, taules, imatges ni enllaços crus. */
internal fun speakableText(md: String): String {
    var t = md.replace(Regex("```[\\s\\S]*?```"), " ")
    t = t.lines().filterNot { it.trimStart().startsWith("|") }.joinToString("\n")
    t = t.replace(Regex("!\\[[^\\]]*]\\([^)]*\\)"), " ")
    t = t.replace(Regex("\\[([^\\]]+)]\\([^)]*\\)"), "$1")
    t = t.replace(Regex("https?://\\S+"), " ")
    t = stripMdInline(t)
    return t.replace(Regex("[ \\t]+"), " ").replace(Regex("\\n{2,}"), "\n").trim()
}

internal fun speechLocale(lang: String): Locale = if (lang == "en") Locale.US else Locale("ca", "ES")

internal object VentsSpeaker {
    private var tts: TextToSpeech? = null
    private var ready = false
    private var pending: (() -> Unit)? = null
    private val _speaking = MutableStateFlow<String?>(null)
    /** La clau del missatge que s'està llegint (null si cap). */
    val speaking: StateFlow<String?> = _speaking
    private val _wordAt = MutableStateFlow<Long?>(null)
    /** Quan (uptime, ms) ha començat l'última paraula que llegeix; null si el motor encara no n'ha anunciada cap. La boca del vent hi va. */
    val wordAt: StateFlow<Long?> = _wordAt

    private fun engine(ctx: Context): TextToSpeech? {
        tts?.let { return it }
        val t = TextToSpeech(ctx.applicationContext) { status ->
            ready = status == TextToSpeech.SUCCESS
            if (ready) pending?.invoke() else _speaking.value = null
            pending = null
        }
        t.setOnUtteranceProgressListener(object : UtteranceProgressListener() {
            override fun onStart(id: String?) {}
            override fun onRangeStart(id: String?, start: Int, end: Int, frame: Int) {
                _wordAt.value = android.os.SystemClock.uptimeMillis()
            }
            override fun onDone(id: String?) { if (_speaking.value == id) _speaking.value = null }
            @Deprecated("Deprecated in Java") override fun onError(id: String?) { if (_speaking.value == id) _speaking.value = null }
        })
        tts = t
        return t
    }

    fun speak(ctx: Context, key: String, text: String, lang: String) {
        val clean = speakableText(text)
        if (clean.isBlank()) return
        val t = engine(ctx) ?: return
        _speaking.value = key
        _wordAt.value = null
        val go = {
            val loc = speechLocale(lang)
            // Sense veu catalana instal·lada, la del telèfon (millor que res).
            if (t.isLanguageAvailable(loc) >= TextToSpeech.LANG_AVAILABLE) t.language = loc
            // El motor té un límit per frase: es trosseja per paràgrafs.
            val parts = clean.split("\n").map { it.trim() }.filter { it.isNotEmpty() }
                .flatMap { it.chunked(TextToSpeech.getMaxSpeechInputLength() - 1) }
            parts.forEachIndexed { i, p ->
                t.speak(p, if (i == 0) TextToSpeech.QUEUE_FLUSH else TextToSpeech.QUEUE_ADD, null,
                    if (i == parts.lastIndex) key else "$key#$i")
            }
        }
        if (ready) go() else pending = go
    }

    fun stop() {
        tts?.stop()
        _speaking.value = null
    }
}

/** L'altaveu sota una resposta: un toc la llegeix, un altre l'atura. */
@Composable
internal fun ReadAloudButton(key: String, text: String, lang: String, tint: Color) {
    val ctx = LocalContext.current
    val speaking by VentsSpeaker.speaking.collectAsState()
    val on = speaking == key
    IconButton(onClick = { if (on) VentsSpeaker.stop() else VentsSpeaker.speak(ctx, key, text, lang) },
        modifier = Modifier.size(48.dp)) {
        Icon(if (on) Icons.Rounded.Stop else Icons.AutoMirrored.Rounded.VolumeUp,
            voiceCopy(lang, if (on) "stop" else "listen"), tint = if (on) Sea else tint, modifier = Modifier.size(21.dp))
    }
}

// Querying installed speech handlers crosses a process boundary. Share
// one off-main lookup between both composers and the conversation button.
internal val LocalSpeechInput = androidx.compose.runtime.compositionLocalOf { false }

@Composable
internal fun rememberSpeechInput(): Boolean {
    val context = LocalContext.current.applicationContext
    val enabled by androidx.compose.runtime.produceState(false, context) {
        value = kotlinx.coroutines.withContext(kotlinx.coroutines.Dispatchers.IO) {
            try {
                context.packageManager.queryIntentActivities(
                    Intent(RecognizerIntent.ACTION_RECOGNIZE_SPEECH), 0,
                ).isNotEmpty()
            } catch (_: Exception) { false }
        }
    }
    return enabled
}

/**
 * Dictar: torna l'acció que obre el reconeixedor del sistema (o null si el
 * telèfon no en té). El text reconegut arriba a [onText].
 */
@Composable
internal fun rememberDictation(lang: String, onText: (String) -> Unit): (() -> Unit)? {
    val available = LocalSpeechInput.current
    val launcher = rememberLauncherForActivityResult(ActivityResultContracts.StartActivityForResult()) { res ->
        res.data?.getStringArrayListExtra(RecognizerIntent.EXTRA_RESULTS)?.firstOrNull()
            ?.trim()?.takeIf { it.isNotEmpty() }?.let(onText)
    }
    if (!available) return null
    return {
        val tag = speechLocale(lang).toLanguageTag()
        val intent = Intent(RecognizerIntent.ACTION_RECOGNIZE_SPEECH)
            .putExtra(RecognizerIntent.EXTRA_LANGUAGE_MODEL, RecognizerIntent.LANGUAGE_MODEL_FREE_FORM)
            .putExtra(RecognizerIntent.EXTRA_LANGUAGE, tag)
            .putExtra(RecognizerIntent.EXTRA_LANGUAGE_PREFERENCE, tag)
            .putExtra(RecognizerIntent.EXTRA_PROMPT, voiceCopy(lang, "prompt"))
        try { launcher.launch(intent) } catch (_: Exception) { }
    }
}

/** Afegeix el que s'ha dictat al que ja hi havia al camp. */
internal fun appendDictated(current: String, dictated: String): String =
    (current.trimEnd() + " " + dictated.trim()).trim()

/**
 * Conversa per veu (com dots): escolta (el reconeixedor del sistema), envia sol,
 * llegeix la resposta en veu alta (VentsSpeaker) i torna a escoltar fins que
 * l'atures. Si no sents res dues vegades seguides, s'atura sola. La web fa el
 * mateix a winds-workspace.js (voiceListen / voiceReply).
 */
internal class VoiceConversation {
    var on by androidx.compose.runtime.mutableStateOf(false)
    /** listening | thinking | speaking */
    var phase by androidx.compose.runtime.mutableStateOf("")
    var empty = 0
    var listen: () -> Unit = {}
    /** La resposta que ja hi havia quan has parlat: aquesta no es llegeix. */
    var before = ""
}

internal fun voiceTalkCopy(lang: String, key: String): String {
    val en = lang == "en"
    return when (key) {
        // The working row already describes progress, including thinking.
        "talk", "thinking" -> if (en) "Voice conversation" else "Conversa per veu"
        "listening" -> if (en) "Listening…" else "T'escolto…"
        "speaking" -> if (en) "Answering…" else "Et responc…"
        "stop" -> if (en) "Stop" else "Atura"
        else -> key
    }
}

/** Torna el controlador, o null si el telèfon no té reconeixedor de veu. */
@Composable
internal fun rememberVoiceConversation(lang: String, onHeard: (String) -> Unit): VoiceConversation? {
    val conv = remember { VoiceConversation() }
    val available = LocalSpeechInput.current
    val launcher = rememberLauncherForActivityResult(ActivityResultContracts.StartActivityForResult()) { res ->
        if (!conv.on) return@rememberLauncherForActivityResult
        val said = res.data?.getStringArrayListExtra(RecognizerIntent.EXTRA_RESULTS)?.firstOrNull()?.trim().orEmpty()
        if (said.isEmpty()) {
            conv.empty++
            if (conv.empty >= 2) { conv.on = false; conv.phase = "" } else conv.listen()
        } else {
            conv.empty = 0
            conv.phase = "thinking"
            onHeard(said)
        }
    }
    if (!available) return null
    conv.listen = {
        conv.phase = "listening"
        val tag = speechLocale(lang).toLanguageTag()
        val intent = Intent(RecognizerIntent.ACTION_RECOGNIZE_SPEECH)
            .putExtra(RecognizerIntent.EXTRA_LANGUAGE_MODEL, RecognizerIntent.LANGUAGE_MODEL_FREE_FORM)
            .putExtra(RecognizerIntent.EXTRA_LANGUAGE, tag)
            .putExtra(RecognizerIntent.EXTRA_LANGUAGE_PREFERENCE, tag)
            .putExtra(RecognizerIntent.EXTRA_PROMPT, voiceCopy(lang, "prompt"))
        try { launcher.launch(intent) } catch (_: Exception) { conv.on = false; conv.phase = "" }
    }
    return conv
}

/** Engega o atura la conversa per veu. */
internal fun VoiceConversation.toggle() {
    if (on) { on = false; phase = ""; VentsSpeaker.stop() } else { on = true; empty = 0; listen() }
}

/**
 * La resposta ha arribat: es llegeix i, quan acaba de parlar, es torna a escoltar.
 * [key] identifica la resposta perquè no es llegeixi dues vegades.
 */
@Composable
internal fun VoiceConversationEffects(conv: VoiceConversation, lang: String, busy: Boolean, replyKey: String, replyText: String) {
    val ctx = LocalContext.current
    val speaking by VentsSpeaker.speaking.collectAsState()
    androidx.compose.runtime.LaunchedEffect(conv.on, busy, replyKey) {
        if (conv.on && conv.phase == "thinking" && !busy && replyKey.isNotEmpty() && replyKey != conv.before) {
            conv.phase = "speaking"
            VentsSpeaker.speak(ctx, "voice:$replyKey", replyText, lang)
        }
    }
    androidx.compose.runtime.LaunchedEffect(speaking) {
        if (conv.on && conv.phase == "speaking" && speaking == null) conv.listen()
    }
}

/** La franja sobre el camp mentre dura la conversa per veu. */
@Composable
internal fun VoiceConversationStrip(conv: VoiceConversation, lang: String, accent: Color) {
    if (!conv.on) return
    androidx.compose.foundation.layout.Row(
        Modifier.fillMaxWidth().padding(horizontal = 16.dp, vertical = 4.dp)
            .clip(androidx.compose.foundation.shape.RoundedCornerShape(999.dp))
            .background(accent.copy(alpha = 0.14f))
            .padding(start = 14.dp, end = 4.dp, top = 4.dp, bottom = 4.dp)
            .testTag("voice-strip"),
        verticalAlignment = androidx.compose.ui.Alignment.CenterVertically,
    ) {
        Icon(Icons.Rounded.GraphicEq, contentDescription = null, tint = Ink, modifier = Modifier.size(21.dp))
        androidx.compose.material3.Text(voiceTalkCopy(lang, conv.phase.ifEmpty { "listening" }), color = Ink, fontSize = GregalSize.body,
            modifier = Modifier.weight(1f).padding(start = 9.dp))
        androidx.compose.material3.TextButton(onClick = { conv.toggle() }) { androidx.compose.material3.Text(voiceTalkCopy(lang, "stop"), color = Ink) }
    }
}

