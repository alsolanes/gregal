package xyz.solanes.gregal.ui
import xyz.solanes.gregal.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.text.KeyboardActions
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.HelpOutline
import androidx.compose.material.icons.rounded.Send
import androidx.compose.material3.ExperimentalMaterial3Api
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.ModalBottomSheet
import androidx.compose.material3.SheetValue
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.material3.rememberModalBottomSheetState
import androidx.compose.runtime.*
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.input.ImeAction
import androidx.compose.ui.unit.dp

/**
 * Pregunta de l'agent al mode Codi (`question_request`), com a la web: la
 * pregunta a dalt, les opcions com a files numerades que es toquen (amb la
 * descripció a sota), una caixa de resposta lliure amb el botó d'enviar a
 * dins i, al peu, «Deixa-ho» i l'avís que l'agent continua sol.
 *
 * Abans era un AlertDialog genèric amb «◇ opció» en botons de text: no es
 * veia què era triable i les opcions llargues quedaven apinyades.
 */
@OptIn(ExperimentalMaterial3Api::class)
@Composable
internal fun QuestionSheet(lang: String, q: QuestionReq, onAnswer: (String) -> Unit) {
    // No es pot fer lliscar fora: la resposta buida és «Deixa-ho», explícit.
    val state = rememberModalBottomSheetState(skipPartiallyExpanded = true, confirmValueChange = { it != SheetValue.Hidden })
    ModalBottomSheet(onDismissRequest = {}, sheetState = state, containerColor = SuperficieOpaca) {
        QuestionBody(lang, q, onAnswer)
    }
}

/** El contingut de la fulla, a part perquè els tests el puguin pintar sense la finestra del sheet. */
@Composable
internal fun QuestionBody(lang: String, q: QuestionReq, onAnswer: (String) -> Unit) {
    val haptic = LocalHapticFeedback.current
    var free by remember(q.key) { mutableStateOf("") }
    val answer = { a: String -> haptic.performHapticFeedback(HapticFeedbackType.LongPress); onAnswer(a) }
    Column(Modifier.fillMaxWidth().verticalScroll(rememberScrollState()).padding(horizontal = 20.dp).padding(bottom = 20.dp)
        .imePadding().testTag("question-sheet"), verticalArrangement = Arrangement.spacedBy(10.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            Icon(Icons.Rounded.HelpOutline, null, tint = Sea, modifier = Modifier.size(18.dp))
            Text(tr(lang, "app.chat.questionTitle"), color = Muted, fontSize = GregalSize.small, fontWeight = FontWeight.Medium)
        }
        Text(q.query, color = Ink, fontSize = GregalSize.large, fontWeight = FontWeight.SemiBold, lineHeight = GregalSize.large * 1.35f)
        // Què has de fer, dit clar: abans no s'entenia que calia triar o escriure.
        Text(tr(lang, if (q.options.isNotEmpty()) "app.chat.questionPick" else "app.chat.questionWrite"),
            color = Sea, fontSize = GregalSize.small, fontWeight = FontWeight.Medium, modifier = Modifier.testTag("question-how"))
        if (q.options.isNotEmpty()) Spacer(Modifier.height(2.dp))
        q.options.forEachIndexed { i, o ->
            Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(Superficie)
                .border(1.dp, Line, RoundedCornerShape(14.dp))
                .clickable(role = Role.Button) { answer(o.label) }
                .padding(horizontal = 14.dp, vertical = 12.dp).testTag("question-option-$i"),
                verticalAlignment = Alignment.Top, horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                Box(Modifier.size(24.dp).clip(CircleShape).background(Sea.copy(alpha = .16f)), contentAlignment = Alignment.Center) {
                    Text("${i + 1}", color = Sea, fontSize = GregalSize.caption, fontWeight = FontWeight.Bold)
                }
                Column(Modifier.weight(1f).padding(top = 2.dp), verticalArrangement = Arrangement.spacedBy(2.dp)) {
                    Text(o.label, color = Ink, fontSize = GregalSize.body, fontWeight = FontWeight.Medium)
                    if (o.description.isNotEmpty()) Text(o.description, color = Muted, fontSize = GregalSize.small)
                }
            }
        }
        // Resposta lliure: una sola caixa amb el botó d'enviar a dins, separada
        // de les opcions per «o escriu-la tu».
        if (q.options.isNotEmpty()) Row(Modifier.fillMaxWidth().padding(vertical = 2.dp), verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            Box(Modifier.weight(1f).height(1.dp).background(Line))
            Text(tr(lang, "app.chat.questionOr"), color = Muted, fontSize = GregalSize.caption)
            Box(Modifier.weight(1f).height(1.dp).background(Line))
        }
        val canSend = free.isNotBlank()
        Row(Modifier.fillMaxWidth().clip(RoundedCornerShape(14.dp)).background(Pagina)
            .border(1.dp, if (canSend) Sea else Line, RoundedCornerShape(14.dp)).padding(start = 14.dp, end = 4.dp),
            verticalAlignment = Alignment.CenterVertically) {
            Box(Modifier.weight(1f).padding(vertical = 12.dp)) {
                if (free.isEmpty()) Text(tr(lang, "app.chat.questionFree"), color = Faint, fontSize = GregalSize.body)
                BasicTextField(free, { free = it }, Modifier.fillMaxWidth().testTag("question-free"),
                    textStyle = TextStyle(color = Ink, fontSize = GregalSize.body), cursorBrush = SolidColor(Sea), maxLines = 4,
                    keyboardOptions = KeyboardOptions(imeAction = ImeAction.Send),
                    keyboardActions = KeyboardActions(onSend = { if (canSend) answer(free.trim()) }))
            }
            IconButton(onClick = { answer(free.trim()) }, enabled = canSend, modifier = Modifier.testTag("question-send")) {
                Box(Modifier.size(32.dp).clip(CircleShape).background(if (canSend) Sea else Line), contentAlignment = Alignment.Center) {
                    Icon(Icons.Rounded.Send, tr(lang, "btn.send"), tint = if (canSend) OnSea else Muted, modifier = Modifier.size(16.dp))
                }
            }
        }
        Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
            Text(tr(lang, "app.chat.questionTimeoutHelp"), color = Faint, fontSize = GregalSize.label, modifier = Modifier.weight(1f))
            TextButton(onClick = { answer("") }, modifier = Modifier.testTag("question-leave")) {
                Text(tr(lang, "app.chat.questionLeave"), color = Muted, fontSize = GregalSize.small)
            }
        }
    }
}
