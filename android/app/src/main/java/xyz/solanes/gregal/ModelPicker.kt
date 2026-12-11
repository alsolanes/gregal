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
import androidx.compose.foundation.clickable
import androidx.compose.foundation.shape.RoundedCornerShape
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
                    item(key = "provider:$provider") { ModelProviderHeader(provider, choices.size) }
                    items(choices, key = { it.ref }) { choice ->
                        ModelChoiceRow(lang, choice.model, meta.capsOf(choice.provider, choice.model),
                            picked = state.provider == choice.provider && state.model == choice.model,
                            onClick = { onSelect(choice.ref) }, modifier = Modifier.padding(horizontal = 6.dp))
                    }
                }
            }
            TextButton(onClick = onSettings, modifier = Modifier.padding(horizontal = 4.dp)) {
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
fun ModelChoiceRow(lang: String, model: String, caps: ModelCaps?, picked: Boolean, onClick: () -> Unit,
                   modifier: Modifier = Modifier) {
    val name = prettyModelName(model)
    val key = modelFamily(model).ifBlank { name }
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
            Text(name, color = Ink, fontSize = GregalSize.body, fontWeight = if (picked) FontWeight.SemiBold else FontWeight.Medium,
                maxLines = 1, overflow = TextOverflow.Ellipsis)
            ModelHints(lang, caps)
        }
        if (picked) Icon(Icons.Rounded.Check, null, tint = Sea, modifier = Modifier.size(18.dp))
    }
}
