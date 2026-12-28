package xyz.solanes.gregal

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.background
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.ui.draw.clip
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Check
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp

/**
 * Els menús de l'app, amb la mateixa llei: la icona diu què és, el títol què fa,
 * la línia de sota l'explica quan cal, i l'estat (una marca, un interruptor o el
 * valor actual) va a la dreta. Les accions que esborren o surten del compte es
 * tenyeixen de [Red] perquè no es toquin per error.
 *
 * Abans cada menú s'inventava les mides, els colors i on posava la icona; ara
 * tots passen per [GregalMenuItem] i [MenuDivider].
 */

/** El to d'una fila: normal, una acció que encén alguna cosa, un avís o una acció destructiva. */
internal enum class MenuTone { Normal, Accent, Warning, Danger }

/** Un títol de secció dins d'un menú (el que no és una acció). */
@Composable
internal fun MenuLabel(text: String) {
    Text(text, Modifier.padding(start = 22.dp, end = 22.dp, top = 10.dp, bottom = 4.dp),
        color = Muted, fontSize = GregalSize.caption, fontWeight = FontWeight.SemiBold)
}

/** La ratlla entre dos blocs d'un menú. */
@Composable
internal fun MenuDivider() = HorizontalDivider(Modifier.padding(horizontal = 22.dp, vertical = 6.dp), color = Line)

/**
 * Una fila de menú. [help] és la segona línia, curta; [value] l'estat actual en
 * paraules (el nivell de permís, el nom del model…); [checked] hi posa una marca;
 * [toggle] un interruptor que només dibuixa el que ja saps (el toc el fa [onClick]).
 */
@Composable
internal fun GregalMenuItem(
    label: String,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    icon: ImageVector? = null,
    help: String? = null,
    value: String? = null,
    checked: Boolean = false,
    toggle: Boolean? = null,
    tone: MenuTone = MenuTone.Normal,
    enabled: Boolean = true,
    /** Al lloc de la icona: una cara, una miniatura. */
    leading: (@Composable () -> Unit)? = null,
) {
    val row = modifier.padding(horizontal = 6.dp).clip(RoundedCornerShape(12.dp))
        .background(if (checked && enabled) SeaSoft(0.11f) else Color.Transparent)
    val danger = tone == MenuTone.Danger
    val textColor = when {
        !enabled -> Faint
        danger -> Red
        else -> Ink
    }
    val iconTint: Color = when {
        !enabled -> Faint
        danger -> Red
        tone == MenuTone.Warning -> Sand
        tone == MenuTone.Accent -> Sea
        else -> Muted
    }
    Row(
        row.fillMaxWidth().clickable(enabled = enabled, role = Role.Button, onClick = onClick)
            .heightIn(min = 50.dp).padding(horizontal = 16.dp, vertical = 8.dp),
        verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        if (leading != null) leading()
        else if (icon != null) Icon(icon, null, tint = iconTint, modifier = Modifier.size(21.dp))
        Column(Modifier.weight(1f)) {
            Text(label, color = textColor, fontWeight = if (checked) FontWeight.SemiBold else FontWeight.Normal, fontSize = GregalSize.body, maxLines = 2, overflow = TextOverflow.Ellipsis)
            if (!help.isNullOrBlank()) Text(help, color = if (enabled) Muted else Faint,
                fontSize = GregalSize.caption, maxLines = 2, overflow = TextOverflow.Ellipsis)
        }
        when {
            toggle != null -> Switch(toggle, null, enabled = enabled)
            checked -> Icon(Icons.Rounded.Check, null, tint = if (enabled) Sea else Faint, modifier = Modifier.size(22.dp))
            value != null -> Text(value, color = if (enabled) Muted else Faint, fontSize = GregalSize.caption, maxLines = 1)
        }
    }
}

/**
 * El menú d'accions de tota l'app: surt de baix, a l'abast del polze, en lloc
 * d'un requadre estret enganxat al botó que l'obre.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun GregalMenu(expanded: Boolean, onDismissRequest: () -> Unit, content: @Composable ColumnScope.() -> Unit) {
    if (!expanded) return
    ModalBottomSheet(onDismissRequest = onDismissRequest, containerColor = SuperficieOpaca,
        sheetState = rememberModalBottomSheetState(skipPartiallyExpanded = true)) {
        Column(Modifier.fillMaxWidth().verticalScroll(rememberScrollState()).padding(bottom = 12.dp), content = content)
    }
}

/** Esborrar pregunta sempre: què s'esborra, i el botó vermell. */
@Composable
internal fun ConfirmDelete(lang: String, what: String, onDismiss: () -> Unit, action: String = "btn.delete", onDelete: () -> Unit) = AlertDialog(
    onDismissRequest = onDismiss,
    title = { Text(tr(lang, action), color = Ink) },
    text = { Text(what, color = Muted, fontSize = GregalSize.body) },
    confirmButton = { TextButton(onClick = { onDismiss(); onDelete() }) { Text(tr(lang, action), color = Red) } },
    dismissButton = { TextButton(onClick = onDismiss) { Text(tr(lang, "act.cancel")) } },
)
