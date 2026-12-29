package xyz.solanes.gregal

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable
import org.json.JSONArray
import org.json.JSONObject

/** The server owns the task, review and budget. Android never replays a start
 * on reconnect and never reconstructs an approval from a cached description. */
@Serializable
internal data class PersistentModel(
    val name: String = "", val target: String = "", val allowed: Boolean = false,
    val local: Boolean = false, val selectable: Boolean = false, val catalog: Boolean = false,
) : java.io.Serializable

@Serializable
internal data class PersistentCatalog(val models: List<PersistentModel> = emptyList(), val offline: Int = 0)

@Serializable
internal data class PersistentIndex(
    val tasks: List<PersistentSummary> = emptyList(),
    val models: Map<String, PersistentModel> = emptyMap(),
    val workspace: String = "", val hasLocal: Boolean = false, val gated: Boolean = false,
    val maxMinutes: Int = 0, val maxRounds: Int = 0, val maxSteps: Int = 0, val maxCost: Double = 0.0,
    val checks: List<String> = emptyList(), val windDrafts: Boolean = false, val draftRecovery: Boolean = false,
)

@Serializable
internal data class PersistentSummary(
    val id: String, val task: String, val scope: String, val status: String,
    val phase: String = "", val approval: Boolean = false, val updated: String = "",
)

@Serializable
internal data class PersistentSpec(
    val task: String, val scope: String, val minutes: Int, val rounds: Int,
    val criteria: List<String> = emptyList(), val reviewer: Boolean = false, val check: String = "",
    @SerialName("verify_only") val verifyOnly: Boolean = false,
)

@Serializable
internal data class PersistentReview(val verdict: String, val criteria: List<Criterion> = emptyList()) {
    @Serializable
    data class Criterion(val id: Int, val status: String, val detail: String = "", val quote: String = "")
}

@Serializable
internal data class PersistentRound(
    val n: Int, val steps: Int, val seconds: Int = 0, val review: PersistentReview? = null,
    val reason: String = "", val progress: String = "", val check: String = "",
    val sources: List<String> = emptyList(),
)

@Serializable
internal data class PersistentResult(
    val status: String, val reason: String = "", val answer: String = "", val next: String = "",
    val rounds: Int = 0, val steps: Int = 0, val history: List<PersistentRound> = emptyList(),
    val unverified: List<String> = emptyList(), val improved: List<String> = emptyList(),
    val calls: Int = 0, val tokens: Long = 0, val skills: List<String> = emptyList(),
    @SerialName("cost_usd") val costUSD: Double = 0.0,
)

@Serializable
internal data class PersistentApproval(val token: String, val tool: String, val args: String, val reason: String = "")

/** Supplement the full approval with a small, literal before/after comparison.
 *  Never truncate a change or infer the operation from an unknown payload. */
internal data class PersistentEditPreview(val path: String, val before: String, val after: String, val all: Boolean)

internal fun PersistentApproval.editPreview(): PersistentEditPreview? {
    if (tool != "edit" || args.length > 16_384) return null
    val o = runCatching { JSONObject(args) }.getOrNull() ?: return null
    val fields = setOf("path", "old_string", "new_string", "replace_all")
    if (o.keys().asSequence().any { it !in fields }) return null
    val path = o.opt("path") as? String ?: return null
    val before = o.opt("old_string") as? String ?: return null
    val after = o.opt("new_string") as? String ?: return null
    val all = if (o.has("replace_all")) o.opt("replace_all") as? Boolean ?: return null else false
    if (path.isBlank() || path.length > 512 || before.isEmpty() || before == after) return null
    if (listOf(before, after).any { it.length > 600 || it.count { c -> c == '\n' } > 8 }) return null
    return PersistentEditPreview(visiblePersistentText(path), visiblePersistentText(before), visiblePersistentText(after), all)
}

@Serializable
internal data class PersistentAction(
    val kind: String, val round: Int = 0, val file: String = "", val state: String = "",
    val attempt: Int = 0, val total: Int = 0,
)

@Serializable
internal data class PersistentDetail(
    val id: String, val spec: PersistentSpec, val result: PersistentResult,
    val worker: PersistentModel, val reviewer: PersistentModel,
    val workspace: String = "", val phase: String = "", val round: Int = 0, val step: Int = 0,
    val first: Int = 1, val started: String = "", val expires: String = "",
    val notes: List<String> = emptyList(), val approval: PersistentApproval? = null,
    val activity: List<PersistentAction> = emptyList(), val wind: String = "", val windName: String = "",
)

internal val persistentId = Regex("[0-9a-f]{32}")
internal fun persistentActive(status: String) = status in setOf("queued", "running", "stopping")

/** Bind both models and the working folder to what the person just saw.
 * A resumed run keeps the server's objective, checks and review history. */
internal fun persistentRun(
    index: PersistentIndex, spec: PersistentSpec, worker: PersistentModel,
    reviewer: PersistentModel = worker, resume: PersistentDetail? = null, wind: String = "",
): JSONObject? {
    fun allowed(choice: PersistentModel, role: String): Boolean {
        val configured = index.models[role] ?: return false
        if (!choice.allowed || choice.target.isBlank()) return false
        return if (choice.catalog) choice.local && configured.selectable else choice.target == configured.target && configured.allowed
    }
    if (index.gated || spec.scope !in listOf("draft", "inspect", "code") || !allowed(worker, spec.scope)) return null
    if (spec.reviewer && !allowed(reviewer, "reviewer")) return null
    if (spec.minutes !in 1..index.maxMinutes || spec.rounds !in 1..index.maxRounds) return null
    if (spec.task.isBlank() || spec.task.length > 6000 || spec.criteria.size > 6 ||
        spec.criteria.any { it.isBlank() || it.length > 500 }) return null
    if (spec.scope != "draft" && index.workspace.isBlank()) return null
    if (spec.check.isNotEmpty() && (spec.scope != "code" || spec.check != "none" && spec.check !in index.checks)) return null
    val body = JSONObject().put("target", worker.target).put("localWorker", worker.catalog)
        .put("reviewTarget", if (spec.reviewer) reviewer.target else worker.target)
        .put("localReviewer", spec.reviewer && reviewer.catalog)
        .put("workspace", if (spec.scope == "draft") "" else index.workspace)
    if (wind.isNotEmpty()) {
        if (spec.scope != "draft" || !index.windDrafts || resume != null) return null
        body.put("wind", wind)
    }
    val limits = JSONObject().put("minutes", spec.minutes).put("rounds", spec.rounds).put("reviewer", spec.reviewer)
    if (resume != null) {
        if (!persistentId.matches(resume.id) || resume.workspace != body.getString("workspace") ||
            resume.result.status !in listOf("paused", "stalled", "blocked", "limit", "error") ||
            resume.spec.copy(minutes = spec.minutes, rounds = spec.rounds, reviewer = spec.reviewer) != spec) return null
        return body.put("action", "resume").put("id", resume.id).put("renew", limits)
    }
    return body.put("action", "start").put("spec", limits.put("task", spec.task.trim()).put("scope", spec.scope)
        .put("criteria", JSONArray(spec.criteria)).put("check", spec.check).put("verify_only", spec.verifyOnly))
}

/** Keep invisible direction overrides from reversing part of an approval. */
internal fun visiblePersistentText(value: String): String = buildString {
    for (ch in value) {
        if (ch in '\u202a'..'\u202e' || ch in '\u2066'..'\u2069' || ch in '\u200b'..'\u200f' ||
            ch == '\u061c' || ch == '\ufeff' || (ch.isISOControl() && ch != '\n' && ch != '\t'))
            append("\\u" + ch.code.toString(16).padStart(4, '0'))
        else append(ch)
    }
}
