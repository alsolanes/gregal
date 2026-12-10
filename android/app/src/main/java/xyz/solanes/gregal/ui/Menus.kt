package xyz.solanes.gregal.ui
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Check
import androidx.compose.material3.DropdownMenuItem
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.Switch
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.scale
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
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
    Text(text, Modifier.padding(start = 16.dp, end = 16.dp, top = 10.dp, bottom = 4.dp),
        color = Muted, fontSize = GregalSize.caption, fontWeight = FontWeight.SemiBold)
}

/** La ratlla entre dos blocs d'un menú. */
@Composable
internal fun MenuDivider() = HorizontalDivider(Modifier.padding(vertical = 4.dp), color = Line)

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
) {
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
    DropdownMenuItem(
        modifier = modifier,
        enabled = enabled,
        leadingIcon = icon?.let { { Icon(it, null, tint = iconTint, modifier = Modifier.size(21.dp)) } },
        text = {
            Column {
                Text(label, color = textColor, fontSize = GregalSize.body, maxLines = 1, overflow = TextOverflow.Ellipsis)
                if (!help.isNullOrBlank()) Text(help, color = if (enabled) Muted else Faint,
                    fontSize = GregalSize.caption, maxLines = 2, overflow = TextOverflow.Ellipsis)
            }
        },
        trailingIcon = when {
            toggle != null -> {
                { Switch(toggle, null, modifier = Modifier.scale(.8f), enabled = enabled) }
            }
            checked -> {
                { Icon(Icons.Rounded.Check, null, tint = if (enabled) Sea else Faint, modifier = Modifier.size(20.dp)) }
            }
            value != null -> {
                { Text(value, color = if (enabled) Muted else Faint, fontSize = GregalSize.caption, maxLines = 1) }
            }
            else -> null
        },
        onClick = onClick,
    )
}
