package xyz.solanes.gregal

/** Main-thread ordering of stream events, polls and replies, scoped to one origin. */
internal class WindDecisionGate {
    private val pending = mutableSetOf<String>()
    private val resolved = linkedSetOf<String>()
    private var revision = 0L
    fun poll() = revision
    fun current(ticket: Long) = ticket == revision
    fun visible(key: String) = key !in pending && key !in resolved
    fun changed() { revision++ }
    fun begin(key: String): Boolean {
        if (!visible(key)) return false
        pending.add(key)
        changed()
        return true
    }
    fun finish(key: String, success: Boolean) {
        pending.remove(key)
        if (success) {
            resolved.add(key)
            if (resolved.size > 512) resolved.remove(resolved.first())
        }
        changed()
    }
}
