package xyz.solanes.gregal

import xyz.solanes.gregal.GregalViewModel.PetMsg

/** Una connexió perduda no ens diu si el servidor ha acabat. */
object DetachedTurn {
    const val WAIT_MS = 20 * 60_000L
    const val POLL_MS = 3_000L
    const val MAX_MISSES = 16
    const val IDLE_POLLS = 2

    // Els primers segons prioritzem la resposta. Si falta xarxa o la feina
    // és llarga, espaiem les lectures sense repetir mai la feina.
    fun delayMs(polls: Int, misses: Int): Long = when {
        misses > 1 || polls >= 20 -> POLL_MS * 4
        polls >= 5 -> POLL_MS * 2
        else -> POLL_MS
    }

    // Only an unanswered, ordinary user turn can trigger a read-only check.
    fun unanswered(history: List<PetMsg>): PetMsg? =
        history.lastOrNull { it.kind !in setOf("progress", "consult", "memory") }
            ?.takeIf { it.from == "user" && it.kind.isEmpty() && it.speakerId.isBlank() && it.text.isNotBlank() }

    data class Result(val history: List<PetMsg>, val message: PetMsg) {
        val failed: Boolean get() = message.kind == "error"
        val answered: Boolean get() = !failed && message.kind != "pending"
    }

    private fun terminal(m: PetMsg) = m.from == "pet" && !m.streaming && !m.proactive && m.text.isNotBlank() &&
        m.kind !in setOf("progress", "memory", "doc", "debate", "steer", "consult", "guest")

    /**
     * El missatge de la persona és l'àncora. A «Continua» l'última resposta
     * pot créixer conservant l'id. Les pàgines antigues no resolen el torn.
     */
    fun result(hist: List<PetMsg>, known: List<PetMsg>, sent: String): Result? {
        val start = if (sent.isNotBlank()) hist.indexOfLast { it.from == "user" && it.text.trim() == sent.trim() } else -1
        if (sent.isNotBlank() && start < 0) return null
        val index = hist.indexOfLast(::terminal)
        if (index <= start) return null
        val last = hist[index]
        val same = { m: PetMsg -> terminal(m) && m.text.trim() == last.text.trim() }
        if (last.id.isNotBlank() && known.any { it.id == last.id && same(it) }) return null
        // Older local bubbles may have no id. A repeated "done" after a
        // different request is still a new reply. With a repeated request,
        // require evidence that the earlier reply precedes this one.
        val ambiguous = known.indexOfLast { same(it) && (it.id.isBlank() || last.id.isBlank()) }
        if (ambiguous >= 0) {
            if (sent.isBlank()) return null
            val earlierPrompt = known.take(ambiguous).lastOrNull { it.from == "user" }?.text?.trim()
            if ((earlierPrompt == null || earlierPrompt == sent.trim()) && hist.take(start).none(same)) return null
        }
        return Result(hist, last)
    }

    fun answered(hist: List<PetMsg>, known: List<PetMsg>, sent: String): Boolean =
        result(hist, known, sent)?.answered == true
}
