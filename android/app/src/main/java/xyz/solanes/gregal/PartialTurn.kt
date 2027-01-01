package xyz.solanes.gregal

internal fun canResumeTurn(messages: List<ChatMsg>, index: Int): Boolean {
    val later = messages.drop(index + 1)
    return later.none { it.role == "user" || it.kind == "partial" } &&
        later.any { it.role == "assistant" && it.kind == "text" && it.text.isNotBlank() }
}

internal fun partialTurnText(lang: String, reason: String, steps: Int, limit: Int, tools: Int): String {
    val en = lang == "en"
    val why = when (reason) {
        "repeated" -> if (en) "Stopped after repeating the same actions." else "He aturat el torn perquè repetia les mateixes accions."
        "blocked" -> if (en) "Actions were blocked." else "Les accions han quedat bloquejades."
        "stalled" -> if (en) "No further progress." else "El torn no avançava."
        "invalid_tool" -> if (en) "Invalid tool calls." else "Les crides a les eines no eren vàlides."
        "failed_checks" -> if (en) "Checks failed repeatedly." else "Les comprovacions han fallat repetidament."
        "time" -> if (en) "Time limit reached." else "S’ha esgotat el temps."
        "cost" -> if (en) "Stopped by the cost budget." else "El pressupost de cost ha aturat el torn."
        "tool_limit" -> if (en) "Tool limit reached." else "S’ha arribat al límit d’eines."
        "steps" -> if (en) "Step limit reached." else "S’ha arribat al límit de passos."
        else -> if (en) "Turn incomplete." else "El torn ha quedat inacabat."
    }
    val stats = buildList {
        if (steps > 0) add((if (limit > 0) "$steps/$limit" else "$steps") + if (en) " steps" else " passos")
        else if (limit > 0) add(if (en) "Step limit $limit" else "Límit de $limit passos")
        if (tools >= 0) add(if (en) "$tools tool calls" else "$tools crides d’eina")
    }
    return listOf(why, stats.joinToString(" · ")).filter { it.isNotBlank() }.joinToString("\n")
}
