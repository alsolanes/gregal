package xyz.solanes.gregal

import androidx.compose.animation.animateColorAsState
import androidx.compose.animation.animateContentSize
import androidx.compose.animation.core.animateDpAsState
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material.icons.rounded.Lock
import androidx.compose.material.icons.rounded.LockOpen
import androidx.compose.material.icons.rounded.Memory
import androidx.compose.material.icons.rounded.OpenInFull
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.focus.FocusRequester
import androidx.compose.ui.focus.focusRequester
import androidx.compose.ui.focus.onFocusChanged
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalSoftwareKeyboardController
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.KeyboardCapitalization
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.compose.ui.window.Dialog
import androidx.compose.ui.window.DialogProperties

/**
 * La zona on s'escriu a Codi, dins la targeta que va a baix del fil.
 *
 * El camp creix amb el text (fins a vuit línies) i la targeta s'encongeix o
 * s'estira suaument quan hi ha adjunts o diverses línies. Els controls van
 * en una fila pròpia, amb les pastilles en un carril horitzontal perquè en un
 * mòbil estret cap no quedi tallada fora de la pantalla; el «+» i el botó
 * d'enviar/aturar sempre queden fixos als extrems.
 */
@Composable
internal fun CodiComposer(
    lang: String,
    input: String,
    onInput: (String) -> Unit,
    hint: String,
    st: ServerState,
    model: String,
    pendingImgs: List<String>,
    onRemoveImage: (Int) -> Unit,
    busy: Boolean,
    sending: Boolean,
    voiceAvailable: Boolean,
    modePill: @Composable (chevron: Boolean) -> Unit,
    modelMenu: @Composable (onClose: () -> Unit) -> Unit,
    showPlus: Boolean,
    onShowPlus: (Boolean) -> Unit,
    showModelMenu: Boolean,
    onShowModelMenu: (Boolean) -> Unit,
    onOpenPermissions: () -> Unit,
    onPickMode: (String) -> Unit,
    onAttachImage: () -> Unit,
    onAttachDoc: () -> Unit,
    onCompare: () -> Unit,
    onSend: () -> Unit,
    onInterrupt: () -> Unit,
    onStop: () -> Unit,
    onVoice: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val pal = LocalPal.current
    val haptic = LocalHapticFeedback.current
    val focusRequester = remember { FocusRequester() }
    var focused by remember { mutableStateOf(false) }
    var multiline by remember { mutableStateOf(false) }
    var fullscreen by remember { mutableStateOf(false) }
    LaunchedEffect(input.isEmpty()) { if (input.isEmpty()) multiline = false }

    val shape = RoundedCornerShape(if (multiline) 24.dp else 26.dp)
    val border by animateColorAsState(
        if (focused) pal.sea.copy(alpha = .58f) else pal.lineHi,
        label = "codi-composer-border",
    )
    val elevation by animateDpAsState(
        if (focused) 8.dp else if (pal.glass || pal.dark) 0.dp else 2.dp,
        label = "codi-composer-elevation",
    )

    Surface(
        modifier = modifier.fillMaxWidth().padding(horizontal = 12.dp, vertical = 8.dp)
            .animateContentSize().shadow(elevation, shape).testTag("codi-composer"),
        shape = shape,
        color = if (pal.glass) pal.surface else pal.solidSurface,
        border = BorderStroke(if (focused) 1.5.dp else 1.dp, border),
    ) {
        Column(Modifier.fillMaxWidth()) {
            // Els adjunts viuen dins la mateixa targeta: el que s'envia es veu
            // junt amb el text, no com una fila flotant a fora.
            if (pendingImgs.isNotEmpty()) {
                DataUrlThumbs(pendingImgs, onRemoveImage, Modifier.padding(top = 2.dp), inset = 10.dp)
                HorizontalDivider(color = pal.line.copy(alpha = .65f), modifier = Modifier.padding(horizontal = 12.dp))
            }
            Row(
                Modifier.fillMaxWidth().padding(start = 10.dp, end = 4.dp, top = 4.dp),
                verticalAlignment = Alignment.Top,
            ) {
                BasicTextField(
                    value = input,
                    onValueChange = onInput,
                    modifier = Modifier.weight(1f).padding(vertical = 10.dp).testTag("chat-composer-field")
                        .focusRequester(focusRequester)
                        .onFocusChanged { focused = it.isFocused },
                    textStyle = MaterialTheme.typography.bodyLarge.copy(color = pal.ink),
                    cursorBrush = SolidColor(pal.sea),
                    maxLines = 8,
                    keyboardOptions = KeyboardOptions(
                        capitalization = KeyboardCapitalization.Sentences,
                        autoCorrectEnabled = true,
                        keyboardType = KeyboardType.Text,
                    ),
                    onTextLayout = { multiline = it.lineCount > 1 },
                    decorationBox = { inner ->
                        Box(
                            Modifier.fillMaxWidth().heightIn(min = 32.dp).padding(horizontal = 4.dp),
                            contentAlignment = Alignment.CenterStart,
                        ) {
                            if (input.isEmpty()) Text(
                                hint, color = pal.muted, style = MaterialTheme.typography.bodyLarge,
                                maxLines = 1, overflow = TextOverflow.Ellipsis,
                            )
                            inner()
                        }
                    },
                )
                if (input.length > 36 || '\n' in input) {
                    IconButton(
                        onClick = { fullscreen = true },
                        modifier = Modifier.size(40.dp).padding(top = 2.dp).testTag("composer-expand"),
                    ) {
                        Icon(Icons.Rounded.OpenInFull, tr(lang, "app.chat.expand"), tint = pal.muted,
                            modifier = Modifier.size(18.dp))
                    }
                }
                if (input.isNotEmpty()) {
                    IconButton(
                        onClick = {
                            onInput("")
                            focusRequester.requestFocus()
                        },
                        modifier = Modifier.size(40.dp).padding(top = 2.dp).testTag("composer-clear"),
                    ) {
                        Icon(Icons.Rounded.Close, tr(lang, "app.chat.clear"), tint = pal.muted,
                            modifier = Modifier.size(18.dp))
                    }
                }
            }
            Row(
                Modifier.fillMaxWidth().padding(start = 2.dp, end = 2.dp, bottom = 4.dp)
                    .testTag("chat-composer-controls"),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Box {
                    IconButton(
                        onClick = { onShowPlus(true) },
                        modifier = Modifier.size(48.dp).testTag("composer-plus"),
                    ) {
                        Icon(Icons.Rounded.Add, tr(lang, "app.mode.more"), tint = pal.ink,
                            modifier = Modifier.size(23.dp))
                    }
                    ComposerPlusMenu(
                        expanded = showPlus, onClose = { onShowPlus(false) }, lang = lang, st = st,
                        canUseInput = !busy && input.isNotBlank(), canAttach = !sending && pendingImgs.size < 3,
                        onAttach = onAttachImage,
                        onAttachDoc = onAttachDoc,
                        onCompare = {
                            haptic.performHapticFeedback(HapticFeedbackType.LongPress)
                            onCompare()
                        },
                        onMode = onPickMode,
                    )
                }
                Spacer(Modifier.width(2.dp))
                BoxWithConstraints(Modifier.weight(1f)) {
                    val width = maxWidth.value / LocalDensity.current.fontScale
                    // Tres densitats segons l'espai: amb xivat, sense xivat i
                    // el permís només amb el cadenat. Així cap pastilla no queda
                    // tallada a mig text en un mòbil estret.
                    val tier = when { width >= 365f -> 0; width >= 238f -> 1; width >= 205f -> 2; else -> 3 }
                    Row(
                        Modifier.fillMaxWidth().testTag("composer-tools"),
                        verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.spacedBy(if (tier == 0) 6.dp else 4.dp),
                    ) {
                        modePill(tier == 0)
                        CappedFontScale(1.3f) {
                            // Un sol mode, com els agents actuals: «Planifica primer» i
                            // el cadenat dels permisos (que inclou «Només lectura»).
                            val readOnly = uiModeOf(st.mode) == "chat"
                            Row(verticalAlignment = Alignment.CenterVertically) {
                                val permText = when (tier) {
                                    0, 1 -> permPillLabel(lang, st.mode, st.access)
                                    2 -> permTinyLabel(lang, st.mode, st.access)
                                    else -> ""
                                }
                                CodiPill(
                                    permText, onOpenPermissions,
                                    Modifier.testTag("perm-button"),
                                    icon = if (st.access == "full" && !readOnly) Icons.Rounded.LockOpen else Icons.Rounded.Lock,
                                    tint = if (readOnly) pal.sea else if (st.access == "full" || st.autoReview) pal.sand else pal.muted,
                                    enabled = !sending, describe = permButtonLabel(lang, st),
                                    chevron = tier == 0, iconOnly = tier == 3,
                                )
                                if (!readOnly && uiModeOf(st.mode) == "plan") PlanFirstToggle(
                                    on = true, enabled = !sending, lang = lang,
                                    onToggle = {
                                        haptic.performHapticFeedback(HapticFeedbackType.TextHandleMove)
                                        onPickMode(planFirstTarget(st.mode))
                                    },
                                )
                            }
                        }
                        val label = when (tier) {
                            0 -> shortModelLabel(model, maxOf(96f, width))
                            else -> modelFamily(model).ifBlank { shortModelLabel(model, 96f) }
                        }
                        Box {
                            if (label.isBlank()) IconButton(
                                onClick = { onShowModelMenu(true) },
                                modifier = Modifier.testTag("model-pill").size(40.dp),
                            ) {
                                Icon(Icons.Rounded.Memory, tr(lang, if (lang == "en") "Choose model, $model" else "Tria el model, $model"),
                                    tint = pal.muted, modifier = Modifier.size(20.dp))
                            } else CodiPill(
                                label, { onShowModelMenu(true) }, Modifier.testTag("model-pill"),
                                describe = model, compact = true, chevron = tier == 0,
                            )
                            if (showModelMenu) modelMenu { onShowModelMenu(false) }
                        }
                    }
                }
                ContextRing(st.usedTokens, st.contextWindow, lang)
                Spacer(Modifier.width(2.dp))
                SendStopButton(
                    busy = busy, canSend = input.isNotBlank(), voice = voiceAvailable, lang = lang,
                    onSend = onSend, onInterrupt = onInterrupt, onStop = onStop, onVoice = onVoice,
                )
            }
        }
    }
    if (fullscreen) {
        val fullReq = remember { FocusRequester() }
        val keyboard = LocalSoftwareKeyboardController.current
        LaunchedEffect(Unit) {
            fullReq.requestFocus()
            keyboard?.show()
        }
        Dialog(
            onDismissRequest = { fullscreen = false },
            properties = DialogProperties(usePlatformDefaultWidth = false, decorFitsSystemWindows = false),
        ) {
            Surface(Modifier.fillMaxSize(), color = pal.solidSurface) {
                Column(
                    Modifier.fillMaxSize().statusBarsPadding().navigationBarsPadding().imePadding()
                        .padding(horizontal = 16.dp),
                ) {
                    Row(
                        Modifier.fillMaxWidth().heightIn(min = 56.dp),
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        Text(
                            tr(lang, "app.chat.fullscreenTitle"), color = pal.ink,
                            style = GregalType.heading, modifier = Modifier.weight(1f),
                        )
                        IconButton(
                            onClick = { fullscreen = false },
                            modifier = Modifier.testTag("composer-fullscreen-close"),
                        ) {
                            Icon(Icons.Rounded.Close, tr(lang, "btn.close"), tint = pal.muted)
                        }
                    }
                    if (pendingImgs.isNotEmpty()) {
                        DataUrlThumbs(pendingImgs, onRemoveImage, Modifier.padding(bottom = 4.dp), inset = 0.dp)
                        HorizontalDivider(color = pal.line.copy(alpha = .65f))
                    }
                    BasicTextField(
                        value = input,
                        onValueChange = onInput,
                        modifier = Modifier.weight(1f).fillMaxWidth().padding(vertical = 10.dp)
                            .focusRequester(fullReq).testTag("composer-fullscreen-field"),
                        textStyle = MaterialTheme.typography.bodyLarge.copy(color = pal.ink, lineHeight = 26.sp),
                        cursorBrush = SolidColor(pal.sea),
                        maxLines = Int.MAX_VALUE,
                        keyboardOptions = KeyboardOptions(
                            capitalization = KeyboardCapitalization.Sentences,
                            autoCorrectEnabled = true,
                            keyboardType = KeyboardType.Text,
                        ),
                        decorationBox = { inner ->
                            Box(Modifier.fillMaxSize()) {
                                if (input.isEmpty()) {
                                    Text(hint, color = pal.muted, style = MaterialTheme.typography.bodyLarge)
                                }
                                inner()
                            }
                        },
                    )
                    Row(
                        Modifier.fillMaxWidth().padding(bottom = 10.dp),
                        verticalAlignment = Alignment.CenterVertically,
                    ) {
                        if (input.isNotEmpty()) {
                            TextButton(onClick = {
                                onInput("")
                                fullReq.requestFocus()
                            }) { Text(tr(lang, "app.chat.clear"), color = pal.muted) }
                        }
                        Spacer(Modifier.weight(1f))
                        SendStopButton(
                            busy = busy, canSend = input.isNotBlank(), voice = voiceAvailable, lang = lang,
                            onSend = { onSend(); fullscreen = false }, onInterrupt = onInterrupt,
                            onStop = onStop, onVoice = onVoice,
                            modifier = Modifier.testTag("composer-fullscreen-send"),
                        )
                    }
                }
            }
        }
    }
}
