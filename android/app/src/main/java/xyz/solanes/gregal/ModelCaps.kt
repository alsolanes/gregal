package xyz.solanes.gregal

import kotlinx.serialization.json.JsonElement
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.JsonPrimitive
import kotlinx.serialization.json.booleanOrNull
import kotlinx.serialization.json.doubleOrNull

/** Què sap fer un model segons el servidor (GET /api/models «caps»). */
data class ModelCaps(val vision: Boolean = false, val reasoning: Boolean = false, val context: Int = 0)

/**
 * Tipus i capacitats dels models, per «proveïdor/id». Un servidor antic no
 * envia res: tot compta com a xat i sense pistes. Un tipus que falta també és
 * xat (el servidor només marca els que no ho són).
 */
data class ModelMeta(
    val kinds: Map<String, String> = emptyMap(),
    val caps: Map<String, ModelCaps> = emptyMap(),
    val windThinking: Map<String, List<String>> = emptyMap(),
    /** Nom llegible que el proveïdor retorna a /models (id → name). */
    val names: Map<String, String> = emptyMap(),
) {
    fun kind(provider: String, model: String): String =
        kinds["$provider/$model"]?.trim()?.lowercase()?.ifBlank { null } ?: "chat"
    fun isChat(provider: String, model: String) = kind(provider, model) == "chat"
    fun capsOf(provider: String, model: String): ModelCaps? = caps["$provider/$model"]
    fun name(provider: String, model: String): String =
        names["$provider/$model"]?.trim()?.takeIf { it.isNotBlank() }
            ?: names[model]?.trim()?.takeIf { it.isNotBlank() }.orEmpty()
}

/** Tot el que torna GET /api/models que fa servir l'app. */
data class ModelsInfo(
    val models: Map<String, List<String>> = emptyMap(),
    val current: String = "",
    val windsSelected: String = "",
    val meta: ModelMeta = ModelMeta(),
)

/** D'on surten les imatges (GET /api/providers «images»): auto | model | off. */
data class ImagesSetting(val mode: String = "auto", val provider: String = "", val model: String = "") {
    val ref: String get() = if (provider.isBlank() || model.isBlank()) "" else "$provider/$model"
}

private fun parseObject(json: String): JsonObject? =
    runCatching { GregalJson.parseToJsonElement(json) as? JsonObject }.getOrNull()

private fun JsonElement?.flag(): Boolean = when (this) {
    is JsonPrimitive -> booleanOrNull ?: (content == "1")
    else -> false
}

private fun JsonElement?.count(): Int = (this as? JsonPrimitive)?.doubleOrNull?.toInt()?.coerceAtLeast(0) ?: 0

/**
 * Llegeix «kinds» i «caps» de la resposta de /api/models. Tolerant: el que no
 * hi és o té una forma estranya s'ignora, sense fer caure la llista de models.
 */
fun parseModelMeta(json: String): ModelMeta {
    val o = parseObject(json) ?: return ModelMeta()
    val kinds = (o["kinds"] as? JsonObject)?.mapNotNull { (ref, v) ->
        (v as? JsonPrimitive)?.content?.takeIf { it.isNotBlank() }?.let { ref to it }
    }?.toMap().orEmpty()
    val caps = (o["caps"] as? JsonObject)?.mapNotNull { (ref, v) ->
        val c = v as? JsonObject ?: return@mapNotNull null
        ref to ModelCaps(c["vision"].flag(), c["reasoning"].flag(), c["context"].count())
    }?.toMap().orEmpty()
    val order = listOf("default", "auto", "no", "low", "medium", "high", "max")
    val thinking = (o["vents_think_options"] as? JsonObject)?.mapNotNull { (ref, raw) ->
        val levels = (raw as? kotlinx.serialization.json.JsonArray)?.mapNotNull { (it as? JsonPrimitive)?.content }
            ?.let { advertised -> order.filter { it in advertised } }
        if (levels == null || "default" !in levels || levels.size < 2) null else ref to levels
    }?.toMap().orEmpty()
    val names = (o["names"] as? JsonObject)?.mapNotNull { (id, v) ->
        (v as? JsonPrimitive)?.content?.trim()?.takeIf { it.isNotBlank() }?.let { id to it }
    }?.toMap().orEmpty()
    return ModelMeta(kinds, caps, thinking, names)
}

/** Nom per mostrar: el camp name del proveïdor, o el derivat de l'id si no n'hi ha. */
fun modelDisplayName(meta: ModelMeta, ref: String): String {
    val clean = ref.trim()
    val cut = clean.indexOf('/')
    val provider = if (cut > 0) clean.substring(0, cut) else ""
    val model = if (cut > 0) clean.substring(cut + 1) else clean
    return meta.name(provider, model).ifBlank { prettyModelName(clean) }
}

/** «images» de /api/providers; null si el servidor és antic i no en diu res. */
fun parseImagesSetting(json: String): ImagesSetting? {
    val o = parseObject(json)?.get("images") as? JsonObject ?: return null
    fun s(k: String) = (o[k] as? JsonPrimitive)?.content?.trim().orEmpty()
    val mode = s("mode").lowercase().takeIf { it in setOf("auto", "model", "off") } ?: "auto"
    return ImagesSetting(mode, s("provider"), s("model"))
}

/** Només els models de xat (el selector del xat no ha d'oferir embeddings ni imatges). */
fun chatModelsOnly(models: Map<String, List<String>>, meta: ModelMeta): Map<String, List<String>> =
    if (meta.kinds.isEmpty()) models
    else models.mapValues { (p, ids) -> ids.filter { meta.isChat(p, it) } }.filterValues { it.isNotEmpty() }

/** Els models que fan imatges, agrupats per proveïdor i en ordre. */
fun imageModelChoices(models: Map<String, List<String>>, meta: ModelMeta): Map<String, List<ModelChoice>> =
    models.toSortedMap().mapValues { (p, ids) ->
        ids.filter { it.isNotBlank() && meta.kind(p, it) == "image" }.distinct().map { ModelChoice(p, it) }
    }.filterValues { it.isNotEmpty() }

/** Mida de context curta: 131072 → «128k», 200000 → «200k», 1048576 → «1M». */
fun contextLabel(tokens: Int): String? {
    if (tokens <= 0) return null
    val base = if (tokens % 1024 == 0) 1024.0 else 1000.0
    val k = tokens / base
    if (k < 1) return tokens.toString()
    if (Math.round(k) < base) return "${Math.round(k)}k"
    val m = k / base
    val r = Math.round(m * 10) / 10.0
    return (if (r % 1.0 == 0.0) r.toInt().toString() else r.toString()) + "M"
}

/** Pistes de text al costat d'un model («raona», «128k»); la de veure imatges és una icona. */
fun modelHints(lang: String, caps: ModelCaps?): List<String> {
    if (caps == null) return emptyList()
    return listOfNotNull(
        if (caps.reasoning) tr(lang, "app.picker.reasons") else null,
        contextLabel(caps.context),
    )
}

/** Text de la fila «Imatges» de Configuració. */
fun imagesSourceLabel(lang: String, s: ImagesSetting): String = when (s.mode) {
    "off" -> tr(lang, "app.images.off")
    "model" -> if (s.model.isNotBlank()) "${s.provider} · ${prettyModelName(s.model)}" else tr(lang, "app.images.autoLabel")
    else -> tr(lang, "app.images.autoLabel")
}
