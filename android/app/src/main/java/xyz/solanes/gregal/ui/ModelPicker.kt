package xyz.solanes.gregal.ui
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Visibility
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

/** Models de xat dels proveïdors amb clau, agrupats; els d'imatges, embeddings… no hi surten. */
fun configuredModelChoices(providers: List<ProviderInfo>, models: Map<String, List<String>>,
                           query: String = "", meta: ModelMeta = ModelMeta()): Map<String, List<ModelChoice>> {
    val q = query.trim()
    return providers.filter { it.hasKey() }.distinctBy { it.name }.sortedBy { it.name }
        .associate { p -> p.name to models[p.name].orEmpty().filter { it.isNotBlank() && meta.isChat(p.name, it) }.distinct()
            .filter { q.isEmpty() || p.name.contains(q, true) || it.contains(q, true) }
            .map { ModelChoice(p.name, it) } }.filterValues { it.isNotEmpty() }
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
    Column(Modifier.width(320.dp)) {
        if (providers.none { it.hasKey() }) {
            ProviderSettingsCta(lang, onSettings)
        } else {
            OutlinedTextField(query, { query = it }, singleLine = true,
                placeholder = { Text(tr(lang, "app.picker.search")) },
                modifier = Modifier.fillMaxWidth().padding(horizontal = 12.dp).testTag("model-search"))
            val groups = configuredModelChoices(providers, models, query, meta)
            LazyColumn(Modifier.fillMaxWidth().height(280.dp)) {
                if (groups.isEmpty()) item {
                    Text(tr(lang, "app.picker.noModels"), Modifier.padding(12.dp), color = Muted)
                }
                groups.forEach { (provider, choices) ->
                    item(key = "provider:$provider") {
                        Text(provider, Modifier.padding(horizontal = 12.dp, vertical = 8.dp),
                            color = Muted, fontWeight = FontWeight.SemiBold, fontSize = GregalSize.caption)
                    }
                    items(choices, key = { it.ref }) { choice ->
                        DropdownMenuItem(text = {
                                Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                                    Text(prettyModelName(choice.model), fontSize = GregalSize.body,
                                        maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.weight(1f, fill = false))
                                    ModelHints(lang, meta.capsOf(choice.provider, choice.model))
                                }
                            },
                            trailingIcon = { if (state.provider == choice.provider && state.model == choice.model) Text("✓", color = Sea) },
                            onClick = { onSelect(choice.ref) })
                    }
                }
            }
            TextButton(onClick = onSettings, modifier = Modifier.padding(horizontal = 4.dp)) {
                Text(tr(lang, "prefs.title"))
            }
        }
    }
}
