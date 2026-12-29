package xyz.solanes.gregal

internal fun automaticLabel(lang: String, kind: String): String? {
    val en = lang.startsWith("en")
    return when (kind) {
        "auto-prep" -> if (en) "Upcoming event" else "Cita propera"
        "auto-job" -> if (en) "Scheduled report" else "Informe programat"
        "auto-remind" -> if (en) "Reminder" else "Recordatori"
        "auto-local" -> if (en) "Local update" else "Informació local"
        "auto-curiosity" -> if (en) "Discovery" else "Descoberta"
        "auto-heartbeat", "auto-responsabilitat" -> if (en) "Automatic follow-up" else "Seguiment automàtic"
        else -> null
    }
}

// Older offline caches can predate the server-side memory filter.
private val memoryMarkers = setOf("", "none", "null", "nil", "n/a", "nothing to remember", "res a recordar", "no durable facts")

internal fun visibleMemoryFacts(text: String): List<String> =
    text.lines().map { it.trim() }.filterNot {
        it.trim('-', '•', '*', '_', '`', '.', '(', ')', ' ').lowercase() in memoryMarkers
    }
