package xyz.solanes.gregal

import org.json.JSONObject
import java.text.Normalizer

private val accents = Regex("\\p{M}+")
private val spaces = Regex("\\s+")
private val validSkillName = Regex("[a-z0-9_-]{1,160}")

internal fun shelfFold(text: String) = Normalizer.normalize(text.trim(), Normalizer.Form.NFD)
    .replace(accents, "").lowercase().replace(spaces, " ")

internal fun windSkillSlug(name: String) = shelfFold(name).replace(' ', '-')

internal fun validWindSkillName(name: String) = validSkillName.matches(windSkillSlug(name))

internal fun validWindSkill(name: String, description: String, body: String): Boolean =
    validWindSkillName(name) && description.isNotBlank() &&
        description.none { it == '\n' || it == '\r' } && body.isNotBlank()

private fun JSONObject.rows(key: String) = optJSONArray(key)?.let { array ->
    (0 until array.length()).mapNotNull { array.optJSONObject(it) }
}.orEmpty()

internal fun shelfTitle(note: JSONObject): String {
    val card = note.optJSONObject("Card")
    return card?.optString("Titol").orEmpty().ifBlank { card?.optString("Nom").orEmpty() }
        .ifBlank { note.optString("Name") }
}

// This view is local to one account and one wind. Search does not send
// user input or the stored instructions to another service.
internal class ShelfCatalog(data: JSONObject, private val lang: String) {
    private val active = data.rows("Notes")
    private val archive = data.rows("Archive")
    private val drafts = data.optJSONObject("Learning")?.rows("Drafts").orEmpty()
    val sections = linkedMapOf(
        "Skills" to active.filter { it.optJSONObject("Card") != null },
        "Notes" to active.filter { it.optJSONObject("Card") == null },
        "Archive" to archive,
        "Activity" to data.rows("Activity"),
    )
    private val titles = (active + archive + drafts).associate { it.optString("ID") to shelfTitle(it) }
    private val search = mutableMapOf<JSONObject, String>()

    fun event(event: JSONObject) = listOf(shelfLabel(lang, event.optString("Action")),
        titles[event.optString("ID")].orEmpty()).filter { it.isNotBlank() }.joinToString(" · ")

    fun find(section: String, text: String, filter: String = "", hits: Set<String> = emptySet()): List<JSONObject> {
        val query = shelfFold(text).replace('-', ' ').replace('_', ' ')
        return sections[section].orEmpty().filter { item ->
            (filter.isEmpty() || filter == item.optString("Kind")) &&
                (query.isBlank() || item.optString("ID") in hits || search.getOrPut(item) {
                    val card = item.optJSONObject("Card")
                    shelfFold(listOf(shelfTitle(item), card?.optString("Nom").orEmpty(),
                        card?.optString("Descripcio").orEmpty(), item.optString("Text"), item.optString("Cue"),
                        shelfLabel(lang, item.optString("Kind"))).joinToString(" ")).replace('-', ' ').replace('_', ' ')
                }.contains(query))
        }
    }
}

internal fun reviewableDrafts(learning: JSONObject): List<JSONObject> = buildList {
    val drafts = learning.optJSONArray("Drafts") ?: return@buildList
    for (i in 0 until drafts.length()) {
        val draft = drafts.optJSONObject(i) ?: continue
        if (draft.optString("ID").isNotBlank() && draft.optString("Name").isNotBlank()) add(draft)
    }
}
