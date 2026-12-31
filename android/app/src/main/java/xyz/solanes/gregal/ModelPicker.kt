package xyz.solanes.gregal

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Check
import androidx.compose.material.icons.rounded.Visibility
import androidx.compose.foundation.background
import androidx.compose.foundation.horizontalScroll
import androidx.compose.foundation.rememberScrollState
import androidx.compose.ui.platform.LocalContext
import androidx.compose.material.icons.rounded.Search
import androidx.compose.material.icons.rounded.Close
import androidx.compose.foundation.clickable
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/** A provider/model pair always retains its endpoint identity. No catalogue fallback. */
data class ModelChoice(val provider: String, val model: String) {
    val ref: String get() = "$provider/$model"
}

/** Models de xat dels proveïdors configurats, agrupats; els d'imatges, embeddings… no hi surten. */
fun configuredModelChoices(providers: List<ProviderInfo>, models: Map<String, List<String>>,
                           query: String = "", meta: ModelMeta = ModelMeta(),
                           filters: ModelFilters = ModelFilters()): Map<String, List<ModelChoice>> {
    val terms = query.lowercase().split(Regex("\\s+")).filter { it.isNotBlank() }
    return providers.filter { it.canListModels() && (filters.provider.isBlank() || filters.provider == it.name) }.distinctBy { it.name }.sortedBy { it.name }
        .associate { p -> p.name to models[p.name].orEmpty().filter { it.isNotBlank() && meta.isChat(p.name, it) }.distinct()
            .filter { id ->
                val caps = meta.capsOf(p.name, id)
                (filters.favorites == null || p.name + "/$id" in filters.favorites) &&
                    (!filters.vision || caps?.vision == true) && (!filters.reasoning || caps?.reasoning == true) &&
                    (terms.isEmpty() || terms.all((p.name + "/$id " + modelDisplayName(meta, p.name + "/" + id)).lowercase()::contains))
            }
            .map { ModelChoice(p.name, it) } }.filterValues { it.isNotEmpty() }
}

data class ModelFilters(val provider: String = "", val vision: Boolean = false, val reasoning: Boolean = false,
                        val favorites: Set<String>? = null)

internal class ModelDirectory(val filters: ModelFilters, val favorites: Set<String>,
                              val toggle: (String) -> Unit) {
    fun emptyLabel(lang: String, query: String): String = when {
        filters == ModelFilters() && query.isBlank() -> tr(lang, "app.picker.noModels")
        lang == "en" -> "No matches. Try removing a filter."
        else -> "Cap coincidència. Prova de treure un filtre."
    }
}

@Composable
internal fun ModelSearch(lang: String, query: String, change: (String) -> Unit,
                         providers: List<ProviderInfo>, models: Map<String, List<String>>, meta: ModelMeta): ModelDirectory {
    val context = LocalContext.current
    val store = remember(context) { context.getSharedPreferences("model-picker", 0) }
    var favorites by remember(store) { mutableStateOf(store.getStringSet("favorites", null).orEmpty().toSet()) }
    var onlyFavorites by rememberSaveable { mutableStateOf(false) }
    var provider by rememberSaveable { mutableStateOf("") }
    var vision by rememberSaveable { mutableStateOf(false) }
    var reasoning by rememberSaveable { mutableStateOf(false) }
    val groups = remember(providers, models, meta) { configuredModelChoices(providers, models, meta = meta) }
    val caps = remember(groups, meta) { groups.values.flatten().mapNotNull { meta.caps[it.ref] } }
    val active = provider.takeIf { it in groups }.orEmpty()
    val hasVision = caps.any { it.vision }
    val hasReasoning = caps.any { it.reasoning }
    OutlinedTextField(query, change, singleLine = true, shape = RoundedCornerShape(16.dp),
        leadingIcon = { Icon(Icons.Rounded.Search, null) },
        trailingIcon = if (query.isBlank()) null else ({
            IconButton(onClick = { change("") }) {
                Icon(Icons.Rounded.Close, if (lang == "en") "Clear search" else "Esborra la cerca")
            }
        }),
        placeholder = { Text(tr(lang, "app.picker.search"), maxLines = 1, overflow = TextOverflow.Ellipsis) },
        modifier = Modifier.fillMaxWidth().testTag("model-search"))
    val hasFavorites = remember(groups, favorites) {
        groups.values.any { choices -> choices.any { it.ref in favorites } }
    }
    if (groups.size > 1 || hasVision || hasReasoning || hasFavorites) {
        Row(Modifier.fillMaxWidth().horizontalScroll(rememberScrollState()),
            horizontalArrangement = Arrangement.spacedBy(6.dp)) {
            if (groups.size > 1) {
                var expanded by remember { mutableStateOf(false) }
                Box {
                    FilterChip(selected = active.isNotEmpty(), onClick = { expanded = true },
                        modifier = Modifier.testTag("model-provider"),
                        label = { Text(active.ifBlank { if (lang == "en") "Providers" else "Proveïdors" } + " ▾") })
                    GregalMenu(expanded, { expanded = false }) {
                        GregalMenuItem(if (lang == "en") "All providers" else "Tots els proveïdors",
                            { provider = ""; expanded = false }, checked = active.isEmpty())
                        groups.forEach { (name, choices) ->
                            GregalMenuItem(name, { provider = name; expanded = false },
                                value = choices.size.toString(), checked = name == active)
                        }
                    }
                }
            }
            if (hasFavorites) FilterChip(onlyFavorites, { onlyFavorites = !onlyFavorites },
                modifier = Modifier.testTag("only-favorites"),
                label = { Text(if (lang == "en") "★ Favorites" else "★ Preferits") })
            if (hasVision) FilterChip(vision, { vision = !vision },
                label = { Text(if (lang == "en") "Vision" else "Visió") })
            if (hasReasoning) FilterChip(reasoning, { reasoning = !reasoning },
                label = { Text(if (lang == "en") "Reasoning" else "Raona") })
        }
    }
    val filters = ModelFilters(active, vision && hasVision, reasoning && hasReasoning,
        favorites.takeIf { hasFavorites && onlyFavorites })
    return ModelDirectory(filters, favorites) { ref ->
        favorites = if (ref in favorites) favorites - ref else favorites + ref
        if (groups.values.none { choices -> choices.any { it.ref in favorites } }) onlyFavorites = false
        store.edit().putStringSet("favorites", favorites).apply()
    }
}

/** Pistes discretes al costat d'un model: un ull si veu imatges, «raona» i el context. */
@Composable
fun ModelHints(lang: String, caps: ModelCaps?, modifier: Modifier = Modifier) {
    val hints = modelHints(lang, caps)
    if (caps?.vision != true && hints.isEmpty()) return
    Row(modifier, verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(4.dp)) {
        if (caps?.vision == true) Icon(Icons.Rounded.Visibility, tr(lang, "app.picker.vision"), tint = Faint,
            modifier = Modifier.size(14.dp).testTag("model-hint-vision"))
        if (hints.isNotEmpty()) Text(hints.joinToString(" · "), color = Faint, fontSize = GregalSize.label, maxLines = 1)
    }
}

@Composable
fun ProviderSettingsCta(lang: String, onSettings: () -> Unit) {
    Column(Modifier.padding(12.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(tr(lang, "app.picker.setupHelp"), color = Muted, fontSize = GregalSize.small)
        TextButton(onClick = onSettings, modifier = Modifier.testTag("provider-settings-cta")) {
            Text(tr(lang, "prefs.title"))
        }
    }
}

/** Shared real picker content, independent of networking/ViewModel for host UI QA. */
@Composable
fun ModelPickerContent(lang: String, providers: List<ProviderInfo>, models: Map<String, List<String>>,
                       state: ServerState, onSelect: (String) -> Unit, onSettings: () -> Unit,
                       meta: ModelMeta = ModelMeta()) {
    var query by rememberSaveable { mutableStateOf("") }
    Column(Modifier.fillMaxWidth()) {
        if (providers.none { it.canListModels() }) {
            ProviderSettingsCta(lang, onSettings)
        } else {
            Column(Modifier.padding(horizontal = 16.dp)) {
                val directory = ModelSearch(lang, query, { query = it }, providers, models, meta)
                val groups = configuredModelChoices(providers, models, query, meta, directory.filters)
                LazyColumn(Modifier.fillMaxWidth().height(280.dp)) {
                    if (groups.isEmpty()) item {
                        Text(directory.emptyLabel(lang, query), Modifier.padding(12.dp), color = Muted)
                    }
                    groups.forEach { (provider, choices) ->
                        item(key = "provider:$provider") { ModelProviderHeader(provider, choices.size) }
                        items(choices, key = { it.ref }) { choice ->
                            ModelChoiceRow(lang, choice, directory, meta.capsOf(choice.provider, choice.model),
                                picked = state.provider == choice.provider && state.model == choice.model,
                                onClick = { onSelect(choice.ref) }, modifier = Modifier.padding(horizontal = 6.dp),
                                name = modelDisplayName(meta, choice.ref))
                        }
                    }
                }
            }
            TextButton(onClick = onSettings, modifier = Modifier.padding(horizontal = 10.dp)) {
                Text(tr(lang, "prefs.title"))
            }
        }
    }
}

/** La capçalera d'un proveïdor a la llista de models: el nom i quants n'hi ha. */
@Composable
fun ModelProviderHeader(provider: String, count: Int) {
    Row(Modifier.padding(start = 12.dp, end = 12.dp, top = 12.dp, bottom = 4.dp), verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(6.dp)) {
        Text(provider, color = Muted, fontWeight = FontWeight.SemiBold, fontSize = GregalSize.caption)
        Text(count.toString(), color = Faint, fontSize = GregalSize.label)
    }
}

/**
 * Una fila del selector de model, la mateixa a tots els selectors i com a la web: la insígnia de la família (la inicial
 * sobre un color propi), el nom llegible, a sota què sap fer, i la marca del triat. Abans alguns selectors ensenyaven
 * l'identificador cru («deepseek-v4.1-flash») en una línia plana.
 */
@Composable
internal fun ModelChoiceRow(lang: String, choice: ModelChoice, directory: ModelDirectory, caps: ModelCaps?, picked: Boolean, onClick: () -> Unit,
                   modifier: Modifier = Modifier, name: String = "") {
    val model = choice.model
    val label = name.ifBlank { prettyModelName(model) }
    val key = modelFamily(model).ifBlank { label }
    val hue = key.fold(7) { h, c -> (h * 31 + c.code) % 360 }.toFloat()
    Row(
        modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp))
            .background(if (picked) Sea.copy(alpha = 0.12f) else Color.Transparent)
            .clickable(onClick = onClick).padding(horizontal = 10.dp, vertical = 8.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        Box(Modifier.size(32.dp).clip(RoundedCornerShape(9.dp)).background(Color.hsl(hue, 0.45f, 0.30f)), contentAlignment = Alignment.Center) {
            Text(key.take(1).uppercase(), color = Color.hsl(hue, 0.7f, 0.85f), fontWeight = FontWeight.Bold, fontSize = 14.sp)
        }
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Text(label, color = Ink, fontSize = GregalSize.body, fontWeight = if (picked) FontWeight.SemiBold else FontWeight.Medium,
                maxLines = 3, overflow = TextOverflow.Ellipsis)
            if ('/' in model) Text(model, fontSize = GregalSize.label, color = Muted,
                maxLines = 1, overflow = TextOverflow.Ellipsis)
            ModelHints(lang, caps)
        }
        if (picked) Icon(Icons.Rounded.Check, null, tint = Sea, modifier = Modifier.size(18.dp))
        val starred = choice.ref in directory.favorites
        IconToggleButton(checked = starred, onCheckedChange = { directory.toggle(choice.ref) },
            modifier = Modifier.size(40.dp).testTag("favorite-" + choice.ref).semantics {
                contentDescription = (if (lang == "en") "Favorite " else "Preferit ") + choice.ref
            }) {
            Text(if (starred) "★" else "☆", color = if (starred) Sea else Muted, fontSize = 21.sp)
        }
    }
}
