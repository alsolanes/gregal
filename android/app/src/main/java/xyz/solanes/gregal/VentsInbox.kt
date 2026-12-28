package xyz.solanes.gregal

/** Plain-data projection shared by home/search; timestamps are backend/client facts, never synthesized. */
internal data class VentsInboxRow(
    val key: String,
    val title: String,
    val preview: String,
    val members: List<Wind>,
    val timestamp: Long,
    /** Hi ha missatges, encara que siguin antics i sense hora. */
    val hasMessages: Boolean = timestamp > 0,
    val history: WindThread? = null,
    val draft: Boolean = false,
)

internal fun topicKey(wind: String, thread: String) = "topic:${wind.length}:$wind:$thread"

private val MARKS = Regex("\\p{M}+")
private fun searchable(text: String): String = java.text.Normalizer.normalize(text, java.text.Normalizer.Form.NFD)
    .replace(MARKS, "").lowercase(java.util.Locale.ROOT)

internal fun directoryResults(lang: String, winds: List<Wind>, query: String): List<Wind> {
    val term = searchable(query.trim())
    return if (term.isEmpty()) winds else winds.filter {
        term in searchable(it.name + " " + windRoleLabel(lang, it))
    }
}

internal fun visibleWindSessions(
    sessions: List<WindSessionInfo>, selected: String, query: String,
    threads: Map<String, WindThread>, lang: String,
): List<WindSessionInfo> {
    val needle = searchable(query.trim())
    val matches = if (needle.isEmpty()) sessions else sessions.filter { session ->
        val detail = threads[session.name]?.let { threadDetail(lang, it) }.orEmpty()
        needle in searchable(topicTitle(session.title) + " " + detail)
    }
    return matches.sortedByDescending { it.name == selected }
}

private val TABLE_RULE = Regex("^\\s*\\|?\\s*:?-{2,}")
private val WHITESPACE = Regex("\\s+")
private val TOPIC_LINK = Regex("""https?://[^\s<>"`]+""", RegexOption.IGNORE_CASE)
private val TOPIC_SLUG = Regex("""[\p{L}][\p{L}0-9._-]{0,22}""")

/** Presentació del fil. Manté el títol complet per a la cerca i l'original al servidor. */
internal fun topicTitle(title: String): String = TOPIC_LINK.replace(title) { match ->
    val url = trimUrlTail(match.value).removeSuffix("…")
    val uri = runCatching { java.net.URI(url) }.getOrNull()
    val host = uri?.host?.removePrefix("www.") ?: return@replace "…"
    val path = uri.rawPath.orEmpty().trim('/')
    val page = path.substringAfterLast('/').takeIf {
        it.matches(TOPIC_SLUG) && !path.startsWith("p/") && !path.startsWith("w/") && !it.startsWith("index.")
    }
    val label = when {
        page == null -> host
        host == "localhost" || host == "127.0.0.1" || host == "[::1]" -> page
        else -> "$host/$page"
    }
    label + match.value.substring(url.length)
}.replace(WHITESPACE, " ").trim()

/**
 * Text de la vista prèvia d'una conversa: sense markdown, i les taules com a
 * text pla (abans sortia «| Botiga | Què |» tal qual).
 */
internal fun inboxPreview(text: String): String = stripMdInline(
    ImageRefs.strip(text).ifBlank { if ("gregal-image:" in text) "📷" else "" }.lineSequence().filterNot { TABLE_RULE.containsMatchIn(it) }
        .joinToString(" ") { line ->
            if (!line.contains('|')) line
            else line.trim().trim('|').split('|').map { it.trim() }.filter { it.isNotEmpty() }.joinToString(" · ")
        }
).replace(WHITESPACE, " ").trim()

internal fun ventsInbox(
    winds: List<Wind>, groups: List<Rotllana>,
    chats: Map<String, List<GregalViewModel.PetMsg>>,
    groupChats: Map<String, List<GregalViewModel.PetMsg>>,
    query: String = "",
    /** Últim missatge de cada conversa (key → resum): la portada no carrega tots els fils. */
    summaries: Map<String, ConvoSummary> = emptyMap(),
): List<VentsInboxRow> {
    val needle = searchable(query.trim())
    val rows = mutableListOf<VentsInboxRow>()
    fun add(key: String, title: String, fallback: String, members: List<Wind>, messages: List<GregalViewModel.PetMsg>) {
        val identityMatches = needle.isEmpty() || searchable(title + " " + fallback + " " + members.joinToString(" ") { it.name + " " + it.role }).contains(needle)
        val match = if (needle.isEmpty()) null else messages.lastOrNull { searchable(it.text).contains(needle) }
        if (!identityMatches && match == null) return
        // Sense el fil carregat (o amb un resum més nou), mana el resum del servidor.
        val sum = summaries[key]?.takeIf { it.count > 0 }
        val chatTs = messages.maxOfOrNull { it.ts } ?: 0L
        val useSum = sum != null && match == null && (messages.isEmpty() || sum.ts > chatTs)
        val preview = when {
            useSum -> (if (sum!!.speaker.isNotBlank() && key.startsWith("rot:")) sum.speaker + ": " else "") + sum.text
            else -> ((if (!identityMatches) match else messages.lastOrNull())?.text ?: fallback)
        }
        val has = messages.isNotEmpty() || sum != null
        rows += VentsInboxRow(key, title, inboxPreview(preview), members,
            maxOf(chatTs, sum?.ts ?: 0L), has)
    }
    winds.forEach { w -> add("wind:${w.id}", w.name, w.role, listOf(w), chats[w.id].orEmpty()) }
    if (groups.isNotEmpty()) {
        val windsById = winds.asReversed().associateBy { it.id }
        groups.forEach { g ->
            val members = g.members.mapNotNull(windsById::get)
            add("rot:${g.id}", g.name, members.joinToString(", ") { it.name }, members, groupChats[g.id].orEmpty())
        }
    }
    rows.sortWith(compareByDescending<VentsInboxRow> { it.timestamp }.thenByDescending { it.hasMessages })
    return rows
}

/**
 * L'hora d'una fila: avui l'hora, ahir «ahir», aquesta setmana el dia i,
 * si és més antic, la data. Només l'hora feia semblar més nou un xat d'ahir.
 */
internal fun inboxWhen(ms: Long, lang: String, now: Long = System.currentTimeMillis(),
                       zone: java.time.ZoneId = java.time.ZoneId.systemDefault()): String {
    val at = java.time.Instant.ofEpochMilli(ms).atZone(zone)
    val today = java.time.Instant.ofEpochMilli(now).atZone(zone).toLocalDate()
    val days = java.time.temporal.ChronoUnit.DAYS.between(at.toLocalDate(), today)
    val locale = java.util.Locale.forLanguageTag(if (lang == "en") "en" else "ca")
    fun f(p: String) = java.time.format.DateTimeFormatter.ofPattern(p, locale).format(at)
    return when {
        days <= 0L -> f("HH:mm")
        days == 1L -> tr(lang, "app.inbox.yesterday")
        days < 7L -> f("EEE")
        else -> f("d MMM")
    }
}

/** L'últim missatge d'una conversa (GET /api/winds/summaries); ts en mil·lisegons. */
data class ConvoSummary(val key: String, val from: String, val speaker: String, val text: String, val ts: Long, val count: Int)

/** Don't display stored message counts (includes tool notes) or arbitrary project keys. */
internal fun threadSubtitle(lang: String, wind: String, t: WindThread): String =
    listOf(wind, threadDetail(lang, t)).filter(String::isNotBlank).joinToString(" · ")

/** Counts come from user requests. The session message count includes tool traffic. */
internal fun threadDetail(lang: String, t: WindThread): String {
    val web = t.webTitle.trim().takeIf { it.isNotBlank() && it.none { c -> c in "/\\<>\r\n" } }
    val folder = t.project.takeIf { it.startsWith("folder:") }?.removePrefix("folder:")
        ?.trimEnd('/', '\\')?.substringAfterLast('/')?.substringAfterLast('\\')?.takeIf { it.matches(TOPIC_SLUG) }
    return (web ?: folder)?.takeUnless { it.equals(t.title.trim(), ignoreCase = true) } ?: when {
        t.requests <= 0 -> ""
        lang == "en" -> if (t.requests == 1) "1 request" else "${t.requests} requests"
        else -> if (t.requests == 1) "1 petició" else "${t.requests} peticions"
    }
}

/** Keep live state on the open thread only. Older topics resume by their server IDs. */
internal fun topicInbox(live: List<VentsInboxRow>, threads: List<WindThread>, winds: List<Wind>,
    query: String, lang: String = "ca", current: (String) -> String): List<VentsInboxRow> {
    if (threads.isEmpty()) return live
    val byId = winds.associateBy { it.id }
    val rows = live.associateByTo(linkedMapOf()) { it.key }
    for (t in threadHistory(threads, winds, query)) {
        val w = byId[t.wind] ?: continue
        if (t.name.isBlank() || t.title.isBlank()) continue
        val key = "wind:" + t.wind
        val title = topicTitle(t.title)
        val subtitle = threadSubtitle(lang, w.name, t)
        val ms = runCatching { java.time.OffsetDateTime.parse(t.at).toInstant().toEpochMilli() }.getOrDefault(0L)
        if (current(t.wind) == t.name) {
            rows[key] = VentsInboxRow(key, title, subtitle, listOf(w), maxOf(ms, rows[key]?.timestamp ?: 0L), true)
        } else {
            val topic = topicKey(t.wind, t.name)
            rows[topic] = VentsInboxRow(topic, title, subtitle, listOf(w), ms, true, t)
        }
    }
    return rows.values.sortedWith(compareByDescending<VentsInboxRow> { it.hasMessages }.thenByDescending { it.timestamp })
}
