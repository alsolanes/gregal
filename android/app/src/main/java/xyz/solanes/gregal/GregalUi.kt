package xyz.solanes.gregal

import androidx.compose.foundation.text.TextAutoSize
import androidx.compose.foundation.text.BasicText
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.IntrinsicSize
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.selection.selectable
import androidx.compose.foundation.selection.selectableGroup
import androidx.compose.ui.semantics.Role
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.rounded.ErrorOutline
import androidx.compose.material.icons.rounded.KeyboardArrowDown
import androidx.compose.material.icons.rounded.Menu
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TopAppBar
import androidx.compose.material3.TopAppBarDefaults
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/*
 * Peces comunes de la interfície. Totes les pantalles parlen el mateix
 * llenguatge: capçalera transparent sobre el fons marí, etiquetes de secció
 * discretes, targetes opaques amb vora fina i radi moderat, files de
 * preferència amb icona i una sola acció principal per context.
 */

/** Radi de les targetes i files; les píndoles fan servir 999. */
val CardShape = RoundedCornerShape(20.dp)

/** Etiqueta del títol de `GregalTopBar`: els tests hi reconeixen la capçalera comuna. */
const val GregalTopBarTitle = "gregal-top-bar-title"

/**
 * Capçalera de pantalla: menú o enrere, títol ferm amb subtítol opcional
 * (context: servidor, projecte, model) i accions a la dreta. Transparent: el
 * fons de la pantalla (`GregalBg`) hi passa per sota.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
fun GregalTopBar(
    title: String,
    lang: String,
    onMenu: (() -> Unit)? = null,
    onBack: (() -> Unit)? = null,
    subtitle: String? = null,
    actions: @Composable RowScope.() -> Unit = {},
    modifier: Modifier = Modifier,
    /** El títol es pot tocar (amb ⌄): el xat de Codi hi obre el model. */
    onTitleClick: (() -> Unit)? = null,
    /** El que penja del títol (un desplegable ancorat a sota). */
    titleAnchor: @Composable () -> Unit = {},
) {
    TopAppBar(
        modifier = modifier,
        navigationIcon = {
            when {
                onBack != null -> IconButton(onClick = onBack) {
                    Icon(Icons.AutoMirrored.Rounded.ArrowBack, tr(lang, "app.vents.back"), tint = Ink)
                }
                onMenu != null -> IconButton(onClick = onMenu) {
                    Icon(Icons.Rounded.Menu, tr(lang, "app.nav.menu"), tint = Ink)
                }
            }
        },
        title = {
            Box {
                Row(
                    if (onTitleClick == null) Modifier
                    else Modifier.clip(GregalShape.small).clickable(role = Role.Button, onClick = onTitleClick)
                        .padding(end = 4.dp).testTag("top-bar-title-button"),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Column(Modifier.weight(1f, fill = false)) {
                        // Amb tres accions i la lletra gran, un títol llarg s'encongeix
                        // fins a 14 sp abans de tallar-se.
                        BasicText(
                            title, style = GregalType.title.copy(color = Ink),
                            maxLines = 1, overflow = TextOverflow.Ellipsis, modifier = Modifier.semantics { heading() }.testTag(GregalTopBarTitle),
                            autoSize = TextAutoSize.StepBased(minFontSize = 14.sp, maxFontSize = GregalType.title.fontSize),
                        )
                        if (!subtitle.isNullOrBlank()) {
                            Text(subtitle, style = GregalType.caption, color = Muted, maxLines = 1, overflow = TextOverflow.Ellipsis,
                                modifier = Modifier.testTag("top-bar-subtitle"))
                        }
                    }
                    if (onTitleClick != null) Icon(Icons.Rounded.KeyboardArrowDown, null, tint = Muted, modifier = Modifier.size(18.dp))
                }
                titleAnchor()
            }
        },
        actions = actions,
        colors = TopAppBarDefaults.topAppBarColors(containerColor = Color.Transparent, scrolledContainerColor = DeepTop),
    )
}

/** Targeta opaca amb vora fina; clicable si cal (i amb pulsació llarga). */
@OptIn(ExperimentalFoundationApi::class)
@Composable
fun GCard(
    modifier: Modifier = Modifier,
    onClick: (() -> Unit)? = null,
    onLongClick: (() -> Unit)? = null,
    padding: PaddingValues = PaddingValues(16.dp),
    color: Color = Superficie,
    content: @Composable ColumnScope.() -> Unit,
) {
    val click = if (onClick != null || onLongClick != null)
        Modifier.combinedClickable(onClick = onClick ?: {}, onLongClick = onLongClick) else Modifier
    Surface(shape = CardShape, color = color, border = BorderStroke(1.dp, Line), modifier = modifier.clip(CardShape).then(click)) {
        Column(Modifier.padding(padding), content = content)
    }
}

/** Fila de preferència o d'opció: icona en una pastilla tintada, títol, detall i element final. */
@Composable
fun SettingsRow(
    icon: ImageVector,
    title: String,
    subtitle: String? = null,
    tint: Color = Sea,
    onClick: (() -> Unit)? = null,
    trailing: (@Composable () -> Unit)? = null,
) {
    Row(
        Modifier.fillMaxWidth().then(if (onClick != null) Modifier.clickable(onClick = onClick) else Modifier)
            .heightIn(min = 56.dp).padding(horizontal = 16.dp, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(14.dp),
    ) {
        Box(Modifier.size(36.dp).background(tint.copy(alpha = 0.14f), RoundedCornerShape(11.dp)), contentAlignment = Alignment.Center) {
            Icon(icon, null, tint = tint, modifier = Modifier.size(20.dp))
        }
        Column(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(2.dp)) {
            Text(title, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold, color = Ink)
            if (!subtitle.isNullOrBlank()) Text(subtitle, fontSize = GregalSize.caption, color = Muted, lineHeight = 17.sp)
        }
        trailing?.invoke()
    }
}

/** Píndola d'estat amb punt de color: connectat, en pausa, error… mai només color: sempre amb text. */
@Composable
fun StatusPill(text: String, color: Color, modifier: Modifier = Modifier) {
    Row(
        modifier.background(color.copy(alpha = 0.12f), RoundedCornerShape(999.dp)).padding(horizontal = 10.dp, vertical = 5.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(Modifier.size(7.dp).background(color, CircleShape))
        Spacer(Modifier.width(6.dp))
        Text(text, fontSize = GregalSize.caption, fontWeight = FontWeight.Medium, color = Tinta, maxLines = 1, overflow = TextOverflow.Ellipsis)
    }
}

/**
 * Il·lustració dels estats buits: una bombolla amb degradat mariner, un
 * anell fi i la icona al centre. Més acollidora que una icona sola.
 */
@Composable
fun EmptyArt(icon: ImageVector, tint: Color = Sea, box: Dp = 96.dp, glyph: Dp = 40.dp) {
    Box(
        Modifier.size(box)
            .background(Brush.linearGradient(listOf(tint.copy(alpha = 0.22f), Onada.copy(alpha = 0.10f))), CircleShape)
            .border(1.dp, tint.copy(alpha = 0.22f), CircleShape),
        contentAlignment = Alignment.Center,
    ) {
        Box(Modifier.size(box * 0.62f).background(Superficie.copy(alpha = 0.55f), CircleShape), contentAlignment = Alignment.Center) {
            Icon(icon, null, tint = tint, modifier = Modifier.size(glyph))
        }
    }
}

/** Botó principal en píndola, l'única acció destacada d'un context. */
@Composable
fun PrimaryPill(label: String, onClick: () -> Unit, modifier: Modifier = Modifier, icon: ImageVector? = null, enabled: Boolean = true) {
    Button(
        onClick = onClick, enabled = enabled, modifier = modifier.heightIn(min = 48.dp),
        shape = RoundedCornerShape(999.dp),
        colors = ButtonDefaults.buttonColors(containerColor = Sea, contentColor = OnSea),
        contentPadding = PaddingValues(horizontal = 22.dp, vertical = 12.dp),
    ) {
        if (icon != null) { Icon(icon, null, modifier = Modifier.size(18.dp)); Spacer(Modifier.width(8.dp)) }
        Text(label, fontWeight = FontWeight.SemiBold, fontSize = GregalSize.body)
    }
}

/** Estat buit complet: il·lustració, títol, explicació i, si n'hi ha, l'acció. */
@Composable
fun EmptyState(
    icon: ImageVector,
    title: String,
    body: String,
    modifier: Modifier = Modifier,
    actionLabel: String? = null,
    onAction: (() -> Unit)? = null,
) {
    Column(
        modifier.fillMaxWidth().padding(horizontal = 32.dp, vertical = 48.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        EmptyArt(icon)
        Spacer(Modifier.height(20.dp))
        Text(title, color = Ink, fontSize = GregalSize.title, fontWeight = FontWeight.SemiBold, textAlign = TextAlign.Center)
        if (body.isNotBlank()) {
            Spacer(Modifier.height(8.dp))
            Text(body, color = Muted, fontSize = GregalSize.body, lineHeight = 20.sp, textAlign = TextAlign.Center)
        }
        if (actionLabel != null && onAction != null) {
            Spacer(Modifier.height(22.dp))
            PrimaryPill(actionLabel, onAction)
        }
    }
}

/** Si ara no s'arriba al servidor: una llista buida no vol dir que no hi tinguis res. */
val LocalOffline = androidx.compose.runtime.compositionLocalOf { false }

/** El text d'un buit; sense connexió, diu que no s'ha pogut llegir. */
@Composable
internal fun emptyText(lang: String, key: String): String = tr(lang, if (LocalOffline.current) "app.status.unreachable" else key)

/** Un error dins la pantalla, sense l'excepció de xarxa ni el JSON del servidor. */
internal fun errorText(lang: String, e: String): String = if (rawNetworkError(e)) tr(lang, "app.status.unreachable") else serverReasonText(e)

@Composable
internal fun OfflineBoard(vm: GregalViewModel, lang: String) =
    ErrorBoard(tr(lang, "app.offline.chip"), tr(lang, "app.status.unreachable"), lang, onRetry = { vm.retryServerNow() })

/**
 * Error de càrrega amb sortida: què ha fallat, el detall i un sol botó per
 * tornar-hi. La mateixa estructura que EmptyState: una pantalla que no ha
 * pogut carregar no s'ha de confondre amb una de buida.
 */
@Composable
fun ErrorBoard(
    title: String,
    body: String = "",
    lang: String = "ca",
    onRetry: (() -> Unit)? = null,
    modifier: Modifier = Modifier,
) {
    Column(
        modifier.fillMaxWidth().padding(horizontal = 32.dp, vertical = 48.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        EmptyArt(Icons.Rounded.ErrorOutline, tint = Red)
        Spacer(Modifier.height(20.dp))
        Text(title, color = Ink, fontSize = GregalSize.title, fontWeight = FontWeight.SemiBold, textAlign = TextAlign.Center)
        if (body.isNotBlank() && body != title) {
            Spacer(Modifier.height(8.dp))
            Text(body, color = Muted, fontSize = GregalSize.body, lineHeight = 20.sp, textAlign = TextAlign.Center)
        }
        if (onRetry != null) {
            Spacer(Modifier.height(22.dp))
            PrimaryPill(tr(lang, "app.ui.retry"), onRetry)
        }
    }
}

/**
 * Selector segmentat en píndola (tema, idioma…): l'opció triada en l'accent,
 * la resta discretes. Cada opció és un botó de ràdio per a l'accessibilitat.
 */
@Composable
fun ChoicePills(options: List<Pair<String, String>>, selected: String, onSelect: (String) -> Unit, modifier: Modifier = Modifier) {
    Row(
        modifier.fillMaxWidth().background(SuperficieAlta, RoundedCornerShape(999.dp)).padding(4.dp).height(IntrinsicSize.Min).selectableGroup(),
        horizontalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        options.forEach { (value, label) ->
            val on = value == selected
            Box(
                Modifier.weight(1f).fillMaxHeight().clip(RoundedCornerShape(999.dp))
                    .background(if (on) Sea else Color.Transparent)
                    .selectable(on, role = Role.RadioButton) { onSelect(value) }
                    .heightIn(min = 40.dp).padding(horizontal = 8.dp),
                contentAlignment = Alignment.Center,
            ) {
                Text(
                    label, fontSize = GregalSize.body, fontWeight = if (on) FontWeight.SemiBold else FontWeight.Medium,
                    color = if (on) OnSea else Muted, textAlign = TextAlign.Center, maxLines = 2, overflow = TextOverflow.Ellipsis,
                )
            }
        }
    }
}
