package xyz.solanes.gregal

import androidx.compose.runtime.*
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import org.json.JSONObject
import java.net.URLEncoder

private val starterSlug = Regex("[a-z0-9][a-z0-9_-]{1,63}")

internal fun parseStarterNames(data: JSONObject): List<String> {
    val values = data.optJSONArray("names") ?: return emptyList()
    return (0 until minOf(values.length(), 3)).mapNotNull { i ->
        (values.opt(i) as? String)?.takeIf { starterSlug.matches(it) }
    }.distinct()
}

internal fun trySkillName(note: JSONObject): String? {
    if (note.opt("CanTry") != true) return null
    return (note.optJSONObject("Card")?.opt("Nom") as? String)?.takeIf(starterSlug::matches)
}

internal fun skillStarter(lang: String, name: String, draft: String = ""): String {
    if (!starterSlug.matches(name)) return draft
    val prefix = if (lang == "en") "Read the skill «$name»." else "Consulta la skill «$name»."
    return when {
        prefix in draft -> draft
        draft.isNotBlank() -> "$prefix $draft"
        lang == "en" -> "$prefix What is it for and what do you need to get started?"
        else -> "$prefix Per a què serveix i què necessites per començar?"
    }
}

@Composable
internal fun rememberStarterNames(conn: Conn, id: String): List<String> {
    var names by remember(conn, id) { mutableStateOf(emptyList<String>()) }
    LaunchedEffect(conn, id) {
        names = withContext(Dispatchers.IO) {
            runCatching {
                parseStarterNames(conn.api().get("/api/winds/skill-starters?wind=" + URLEncoder.encode(id, "UTF-8")))
            }.getOrDefault(emptyList())
        }
    }
    return names
}
