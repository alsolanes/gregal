package xyz.solanes.gregal

import androidx.compose.material.icons.rounded.BugReport
import androidx.compose.material.icons.rounded.Flag
import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.RepeatMode
import androidx.compose.animation.core.animateFloat
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.togetherWith
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.clickable
import androidx.compose.foundation.combinedClickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.CompareArrows
import androidx.compose.material.icons.rounded.Image
import androidx.compose.material.icons.rounded.Check
import androidx.compose.material.icons.rounded.Checklist
import androidx.compose.material.icons.rounded.Close
import androidx.compose.material.icons.rounded.Description
import androidx.compose.material.icons.rounded.Lock
import androidx.compose.material.icons.rounded.LockOpen
import androidx.compose.material.icons.rounded.Mic
import androidx.compose.material.icons.rounded.ArrowUpward
import androidx.compose.material.icons.rounded.Stop
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp

/** Tres barres d'onada que pugen i baixen: l'agent és viu. */
@Composable
fun WaveBars(color: Color, modifier: Modifier = Modifier) {
    val t = rememberInfiniteTransition(label = "onada")
    val phase by t.animateFloat(0f, 1f, infiniteRepeatable(tween(900, easing = LinearEasing)), label = "fase")
    Canvas(modifier.size(16.dp)) {
        val w = size.width / 5f
        for (i in 0 until 3) {
            val p = (phase + i * 0.22f) % 1f
            val h = size.height * (0.35f + 0.65f * kotlin.math.abs(kotlin.math.sin(p * Math.PI)).toFloat())
            drawRoundRect(
                color, topLeft = Offset(w * (i * 2), (size.height - h) / 2f),
                size = Size(w, h), cornerRadius = CornerRadius(w / 2f, w / 2f),
            )
        }
    }
}

/** La resposta mentre s'escriu: el mateix markdown i un cursor que respira. */
@Composable
fun LiveAnswer(text: String, lang: String) {
    Column(Modifier.fillMaxWidth()) {
        AssistantResponse(text, lang, streaming = true)
        val t = rememberInfiniteTransition(label = "cursor")
        val a = t.animateFloat(1f, 0.15f, infiniteRepeatable(tween(520), RepeatMode.Reverse), label = "a")
        // L'alfa es llegeix a la capa de dibuix: llegida a la composició,
        // el cursor recompondria la resposta sencera 60 cops per segon.
        Box(Modifier.padding(start = 2.dp, bottom = 6.dp).size(8.dp)
            .graphicsLayer { alpha = a.value }
            .background(Ink, CircleShape))
    }
}

// --- Composer: Pregunta/Planifica/Actua, modes avançats i permisos ---

/**
 * «Planifica primer» (com els agents actuals i la web): un sol mode, i una
 * pastilla que, encesa, fa que proposi un pla i no toqui res fins que
 * l'aprovis. S'amaga a només lectura.
 */
@Composable
fun PlanFirstToggle(on: Boolean, enabled: Boolean, lang: String, onToggle: () -> Unit) {
    Row(
        Modifier.height(36.dp).clip(RoundedCornerShape(50))
            .background(if (on) SeaSoft(0.14f) else Color.Transparent)
            .clickable(enabled = enabled, role = Role.Switch, onClick = onToggle)
            .semantics { contentDescription = tr(lang, "app.mode.planFirst") + " · " + tr(lang, "app.mode.planFirstHelp") }
            .padding(horizontal = 11.dp).testTag("plan-first"),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(5.dp),
    ) {
        Icon(Icons.Rounded.Checklist, null, tint = if (on) Sea else Muted, modifier = Modifier.size(16.dp))
        Text(tr(lang, "app.mode.planFirst"), color = if (on) Sea else Tinta, fontSize = GregalSize.small, fontWeight = FontWeight.SemiBold, maxLines = 1)
    }
}

/** Xip damunt del composer per a un mode especial o uns permisos no habituals. */
@Composable
fun ComposerChip(text: String, color: Color, icon: (@Composable () -> Unit)?, onClick: () -> Unit, onClose: (() -> Unit)?) {
    Surface(
        shape = RoundedCornerShape(50), color = color.copy(alpha = 0.13f),
        border = BorderStroke(1.dp, color.copy(alpha = 0.35f)),
        modifier = Modifier.clip(RoundedCornerShape(50)).clickable(onClick = onClick),
    ) {
        Row(Modifier.padding(start = 10.dp, end = if (onClose != null) 2.dp else 12.dp), verticalAlignment = Alignment.CenterVertically) {
            if (icon != null) { icon(); Spacer(Modifier.width(6.dp)) }
            Text(text, color = color, fontSize = GregalSize.caption, fontWeight = FontWeight.SemiBold,
                maxLines = 1, modifier = Modifier.padding(vertical = 7.dp))
            if (onClose != null) {
                IconButton(onClick = onClose, modifier = Modifier.size(44.dp)) {
                    Icon(Icons.Rounded.Close, null, tint = color, modifier = Modifier.size(15.dp))
                }
            }
        }
    }
}

@Composable
fun PermIcon(open: Boolean, color: Color) =
    Icon(if (open) Icons.Rounded.LockOpen else Icons.Rounded.Lock, null, tint = color, modifier = Modifier.size(15.dp))

/**
 * Un sol botó a la dreta: atura si treballa, envia si hi ha text, dicta si
 * està buit. Canvia de forma amb una animació curta.
 */
@OptIn(ExperimentalFoundationApi::class)
@Composable
fun SendStopButton(busy: Boolean, canSend: Boolean, voice: Boolean, lang: String,
                   onSend: () -> Unit, onStop: () -> Unit, onVoice: () -> Unit, onInterrupt: (() -> Unit)? = null,
                   modifier: Modifier = Modifier) {
    // Camp buit i veu disponible -> micròfon: el botó fa el que mostra.
    // Sense veu, manté Send (apagat) perquè no hi ha res més a tocar.
    val mode = when { busy && !canSend -> 2; canSend -> 1; voice -> 0; else -> 1 }
    Box(
        modifier.size(48.dp).clip(CircleShape).combinedClickable(
            onClick = { when (mode) { 2 -> onStop(); 1 -> if (canSend) onSend(); else -> onVoice() } },
            // Mentre treballa: mantenir premut interromp i li diu ara.
            onLongClick = if (busy && canSend && onInterrupt != null) onInterrupt else null,
        ).semantics {
            contentDescription = tr(lang, when (mode) { 2 -> "app.chat.stop"; 0 -> "app.chat.dictate"; else -> "app.chat.send" })
        },
        contentAlignment = Alignment.Center,
    ) {
        AnimatedContent(targetState = mode, transitionSpec = {
            (fadeIn(tween(140)) + androidx.compose.animation.scaleIn(initialScale = 0.7f)) togetherWith
                (fadeOut(tween(100)) + androidx.compose.animation.scaleOut(targetScale = 0.7f))
        }, label = "enviar") { m ->
            val pal = LocalPal.current
            when (m) {
                0 -> Surface(color = pal.surfaceHi, shape = CircleShape, modifier = Modifier.size(36.dp)) {
                    Box(contentAlignment = Alignment.Center) {
                        Icon(Icons.Rounded.Mic, tr(lang, "app.chat.dictate"), tint = pal.muted, modifier = Modifier.size(20.dp))
                    }
                }
                2 -> Surface(color = pal.ink, shape = CircleShape, modifier = Modifier.size(36.dp)) {
                    Box(contentAlignment = Alignment.Center) {
                        Icon(Icons.Rounded.Stop, tr(lang, "app.chat.stop"), tint = pal.page, modifier = Modifier.size(16.dp))
                    }
                }
                // L'accent de l'app per a l'acció principal; apagat, un gris suau.
                else -> Surface(
                    color = if (canSend) pal.sea else pal.ink.copy(alpha = .10f), shape = CircleShape,
                    shadowElevation = if (canSend) 2.dp else 0.dp, modifier = Modifier.size(36.dp),
                ) {
                    Box(contentAlignment = Alignment.Center) {
                        Icon(Icons.Rounded.ArrowUpward, null, tint = if (canSend) pal.onSea else pal.muted,
                            modifier = Modifier.size(20.dp))
                    }
                }
            }
        }
    }
}

/** Menú «+»: adjuntar, comparar models i modes avançats. Els permisos són al
 *  cadenat del costat (abans també aquí: dos botons per al mateix diàleg). */
@Composable
fun ComposerPlusMenu(
    expanded: Boolean, onClose: () -> Unit, lang: String, st: ServerState,
    canUseInput: Boolean, canAttach: Boolean,
    onAttach: () -> Unit, onCompare: () -> Unit,
    onMode: (String) -> Unit,
    onAttachDoc: () -> Unit = {},
) {
    GregalMenu(expanded = expanded, onDismissRequest = onClose) {
        GregalMenuItem(tr(lang, "app.composer.attach"), { onAttach(); onClose() },
            enabled = canAttach, icon = Icons.Rounded.Image)
        GregalMenuItem(tr(lang, "app.composer.attachDoc"), { onAttachDoc(); onClose() },
            icon = Icons.Rounded.Description, help = tr(lang, "app.composer.attachDocHelp"))
        GregalMenuItem(tr(lang, "app.composer.compare"), { onCompare(); onClose() },
            enabled = canUseInput, icon = Icons.AutoMirrored.Rounded.CompareArrows)
        MenuDivider()
        MenuLabel(tr(lang, "app.mode.more"))
        // «Planifica primer» viu aquí: al compositor només surt quan és encès.
        if (uiModeOf(st.mode) != "chat") GregalMenuItem(tr(lang, "app.mode.planFirst"),
            { onMode(planFirstTarget(st.mode)); onClose() },
            checked = uiModeOf(st.mode) == "plan", icon = Icons.Rounded.Checklist, help = tr(lang, "app.mode.planFirstHelp"))
        GregalMenuItem(tr(lang, "app.mode.goal"), { onMode("goal"); onClose() },
            checked = st.mode == "goal", icon = Icons.Rounded.Flag, help = tr(lang, "app.mode.goalHelp"))
        GregalMenuItem(tr(lang, "app.mode.debug"), { onMode("debug"); onClose() },
            checked = st.mode == "debug", icon = Icons.Rounded.BugReport, help = tr(lang, "app.mode.debugHelp"))
        if (st.mode in setOf("goal", "debug")) GregalMenuItem(tr(lang, "app.mode.exit"), { onMode("act"); onClose() }, icon = Icons.Rounded.Close)
    }
}

/** Permís d'Actua (com la web i el TUI): demana, edicions o autonomia total. */
@Composable
fun PermissionDialog(st: ServerState, lang: String, onPick: (String) -> Unit, onClose: () -> Unit,
    /** Codi: «Només lectura» és el primer permís (el mode chat). Als vents no hi és. */
    readOnly: Boolean = false) {
    val cur = if (readOnly) permSelected(st.mode, st.access) else st.access
    androidx.compose.material3.AlertDialog(
        onDismissRequest = onClose,
        title = { Text(tr(lang, "app.perm.title")) },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
                // Al pla no es canvia res fins que l'aproves: triar-ne un passa a Actua.
                if (uiModeOf(st.mode) == "plan" || (!readOnly && uiModeOf(st.mode) != "act")) {
                    Text(tr(lang, "app.perm.appliesInAct"), color = Muted, fontSize = GregalSize.caption)
                }
                (if (readOnly) PERM_CHOICES else ACCESSES).forEach { id ->
                    val l = "app.perm.$id"
                    val h = "app.perm.${id}Help"
                    val sel = id == cur
                    Surface(
                        shape = RoundedCornerShape(14.dp),
                        color = if (sel) SeaSoft(0.12f) else CodeDark,
                        border = BorderStroke(1.dp, if (sel) Sea.copy(alpha = 0.5f) else Color.Transparent),
                        modifier = Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp))
                            .clickable(role = Role.RadioButton) { onPick(id) }.testTag("perm-$id"),
                    ) {
                        Row(Modifier.padding(12.dp), verticalAlignment = Alignment.CenterVertically) {
                            PermIcon(id == "full", if (id == "full") Sand else if (sel) Sea else Muted)
                            Spacer(Modifier.width(10.dp))
                            Column(Modifier.weight(1f)) {
                                Text(tr(lang, l), color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.SemiBold)
                                Text(tr(lang, h), color = Muted, fontSize = GregalSize.caption)
                            }
                            if (sel) Icon(Icons.Rounded.Check, null, tint = Sea, modifier = Modifier.size(18.dp))
                        }
                    }
                }
            }
        },
        confirmButton = { androidx.compose.material3.TextButton(onClick = onClose) { Text(tr(lang, "btn.close")) } },
    )
}

/**
 * Missatges escrits mentre l'agent treballa: esperen a la cua i surten sols en
 * acabar el torn. Tocar-los (o «Ara») els hi diu ja, com a steer; × els treu.
 */
@Composable
fun QueuedMessages(queue: List<String>, lang: String, canSteer: Boolean, onSteer: (Int) -> Unit, onRemove: (Int) -> Unit) {
    if (queue.isEmpty()) return
    Column(Modifier.fillMaxWidth().padding(horizontal = 14.dp, vertical = 2.dp).testTag("queued-messages"),
        verticalArrangement = Arrangement.spacedBy(4.dp)) {
        queue.forEachIndexed { i, text ->
            Surface(shape = RoundedCornerShape(14.dp), color = PillDark, border = BorderStroke(1.dp, Line),
                modifier = Modifier.fillMaxWidth().testTag("queued-item")) {
                Row(Modifier.padding(start = 12.dp, end = 4.dp), verticalAlignment = Alignment.CenterVertically) {
                    Text(tr(lang, "app.queue.tag"), color = Faint, fontSize = GregalSize.caption, modifier = Modifier.padding(end = 8.dp))
                    Text(text, color = Ink, fontSize = GregalSize.small, maxLines = 1, overflow = androidx.compose.ui.text.style.TextOverflow.Ellipsis,
                        modifier = Modifier.weight(1f).clickable(enabled = canSteer) { onSteer(i) }.padding(vertical = 10.dp))
                    if (canSteer) {
                        Text(tr(lang, "app.queue.now"), color = OnSea, fontSize = GregalSize.caption, fontWeight = androidx.compose.ui.text.font.FontWeight.SemiBold,
                            modifier = Modifier.padding(horizontal = 4.dp).clip(RoundedCornerShape(10.dp)).background(Sea)
                                .clickable { onSteer(i) }.padding(horizontal = 10.dp, vertical = 5.dp)
                                .semantics { contentDescription = tr(lang, "app.queue.nowHelp") }.testTag("queued-now"))
                    }
                    Text("×", color = Muted, fontSize = GregalSize.large,
                        modifier = Modifier.clip(CircleShape).clickable { onRemove(i) }.padding(horizontal = 12.dp, vertical = 12.dp)
                            .semantics { contentDescription = tr(lang, "app.queue.remove") }.testTag("queued-remove"))
                }
            }
        }
    }
}
