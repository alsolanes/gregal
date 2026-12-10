package xyz.solanes.gregal.ui
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.material3.RadioButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/** La tria que hi ha ara: "" = automàtic, "off" = desactivades, o «proveïdor/model». */
fun imagesSelection(s: ImagesSetting): String = when (s.mode) {
    "off" -> "off"
    "model" -> s.ref
    else -> ""
}

/**
 * Configuració › Models › Imatges: d'on surten les imatges. Automàtic (el
 * servei gratuït per defecte), un model d'imatges de qualsevol proveïdor o
 * cap. Pur de dades (rep la llista ja feta), per provar-lo sense servidor.
 */
@Composable
fun ImagesPrefsContent(
    lang: String,
    setting: ImagesSetting,
    choices: Map<String, List<ModelChoice>>,
    canEdit: Boolean,
    onPick: (String) -> Unit,
) {
    val selected = imagesSelection(setting)
    // Un model triat que el proveïdor ja no marca com d'imatges continua sortint, al seu grup.
    val groups = if (selected.isNotBlank() && selected != "off" && choices.values.flatten().none { it.ref == selected }) {
        (choices + (setting.provider to (choices[setting.provider].orEmpty() + ModelChoice(setting.provider, setting.model))))
            .toSortedMap()
    } else choices
    Column(Modifier.fillMaxWidth().selectableGroup()) {
        Text(tr(lang, "app.images.help"), color = Muted, fontSize = GregalSize.caption, lineHeight = 17.sp,
            modifier = Modifier.padding(horizontal = 16.dp, vertical = 8.dp))
        ImageOption(tr(lang, "app.images.auto"), tr(lang, "app.images.autoHelp"), selected == "", canEdit, "images-auto") { onPick("") }
        if (groups.isEmpty()) {
            Text(tr(lang, "app.images.none"), color = Muted, fontSize = GregalSize.caption, lineHeight = 17.sp,
                modifier = Modifier.padding(horizontal = 16.dp, vertical = 8.dp).testTag("images-none"))
        }
        groups.forEach { (provider, models) ->
            PrefsSection(provider)
            models.forEach { c ->
                ImageOption(prettyModelName(c.model), c.model, selected == c.ref, canEdit, "images-model-${c.ref}") { onPick(c.ref) }
            }
        }
        Spacer(Modifier.padding(top = 6.dp))
        ImageOption(tr(lang, "app.images.off"), tr(lang, "app.images.offHelp"), selected == "off", canEdit, "images-off") { onPick("off") }
        if (!canEdit) {
            Text(tr(lang, "app.images.adminOnly"), color = Faint, fontSize = GregalSize.label,
                modifier = Modifier.padding(horizontal = 16.dp, vertical = 8.dp))
        }
    }
}

@Composable
private fun ImageOption(title: String, help: String, selected: Boolean, enabled: Boolean, tag: String, onClick: () -> Unit) {
    Row(
        Modifier.fillMaxWidth().selectable(selected, enabled = enabled, role = Role.RadioButton) { if (!selected) onClick() }
            .heightIn(min = 56.dp).padding(horizontal = 16.dp, vertical = 10.dp).testTag(tag),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        RadioButton(selected, onClick = null, enabled = enabled)
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Text(title, color = Ink, fontSize = GregalSize.body, maxLines = 1, overflow = TextOverflow.Ellipsis)
            if (help.isNotBlank() && help != title) {
                Text(help, color = Muted, fontSize = GregalSize.caption, lineHeight = 17.sp, maxLines = 2, overflow = TextOverflow.Ellipsis)
            }
        }
    }
}
