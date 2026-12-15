package xyz.solanes.gregal

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowForward
import androidx.compose.material.icons.rounded.Description
import androidx.compose.material.icons.rounded.Insights
import androidx.compose.material.icons.rounded.Language
import androidx.compose.material.icons.rounded.SportsEsports
import androidx.compose.material3.HorizontalDivider
import androidx.compose.material3.Icon
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp

/** A starter edits the draft. The user can add details, dictate or attach a
 * source before anything leaves the phone. */
internal data class GregalStarter(
    val key: String, val label: String, val draft: String, val icon: ImageVector, val tone: Color,
)

internal fun gregalStarters(en: Boolean): List<GregalStarter> = listOf(
    GregalStarter("web", if (en) "Create a website" else "Crea una web",
        if (en) "Build a mobile-friendly website. Test it and show me a private preview. The idea is "
        else "Fes una web adaptada al mòbil. Prova-la i ensenya-me’n una vista prèvia privada. La idea és ",
        Icons.Rounded.Language, Color(0xFF087569)),
    GregalStarter("analysis", if (en) "Analyse data" else "Analitza dades",
        if (en) "Analyse the data and check the calculations. Show me the main finding and its limits. The source is "
        else "Analitza les dades i comprova els càlculs. Explica’m la conclusió principal i els límits de l’anàlisi. La font és ",
        Icons.Rounded.Insights, Color(0xFF435AC0)),
    GregalStarter("game", if (en) "Make a game" else "Fes un joc",
        if (en) "Create a touch game. Test a full round and the restart button. I want a game about "
        else "Crea un joc per a pantalla tàctil. Prova una partida sencera i el botó de reinici. Vull un joc sobre ",
        Icons.Rounded.SportsEsports, Color(0xFF8A459B)),
    GregalStarter("doc", if (en) "Write a document" else "Redacta un document",
        if (en) "Write a clear document with a title and short sections. Check the text before delivering it. The topic is "
        else "Prepara un document amb títol i seccions curtes. Revisa el text abans de lliurar-me’l. El tema és ",
        Icons.Rounded.Description, Color(0xFFA34B21)),
)

/** A short prompt remains above the editor when a full suggestion list
 * would crowd the keyboard. It never replaces what the person has typed. */
@Composable
internal fun GregalDraftGuide(lang: String, text: String, modifier: Modifier, face: @Composable () -> Unit) {
    val en = lang == "en"
    val starters = remember(en) { gregalStarters(en) }
    val starter = starters.firstOrNull { text.startsWith(it.draft.trimEnd()) }
    val hint = when (starter?.key) {
        "web" -> if (en) "Who is it for, and what should visitors be able to do?" else "Per a qui és i què vols que hi puguin fer els visitants?"
        "analysis" -> if (en) "Paste a link, attach a file or add a table." else "Enganxa-hi un enllaç o una taula, o adjunta un fitxer."
        "game" -> if (en) "Describe the goal and how to play." else "Explica com s’hi juga i què cal fer per guanyar."
        "doc" -> if (en) "Tell me who will read it and what tone to use." else "Digues-me qui el llegirà i quin to ha de tenir."
        else -> if (en) "Use + to add a photo or file." else "Amb el botó + pots afegir una foto o un fitxer."
    }
    Column(modifier.fillMaxWidth().padding(horizontal = 24.dp, vertical = 10.dp).testTag("draft-guide"),
        horizontalAlignment = Alignment.CenterHorizontally, verticalArrangement = Arrangement.Center) {
        face()
        Spacer(Modifier.height(12.dp))
        Text(starter?.label ?: if (en) "Your draft" else "El teu esborrany", color = Ink, fontSize = 21.sp,
            lineHeight = 26.sp, fontWeight = FontWeight.SemiBold, textAlign = TextAlign.Center)
        Spacer(Modifier.height(6.dp))
        Text(hint, color = Muted, fontSize = 15.sp, lineHeight = 21.sp, textAlign = TextAlign.Center,
            modifier = Modifier.widthIn(max = 315.dp))
    }
}

@Composable
internal fun GregalWelcome(
    lang: String, accent: Color, face: @Composable () -> Unit, onDraft: (String) -> Unit,
) {
    val en = lang == "en"
    val ideas = remember(en) { gregalStarters(en) }
    val dark = LocalPal.current.dark
    Column(
        Modifier.fillMaxWidth().padding(horizontal = 10.dp, vertical = 18.dp).testTag("gregal-welcome"),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Box(Modifier.size(132.dp).background(Brush.radialGradient(listOf(
            accent.copy(alpha = .31f), accent.copy(alpha = .12f), accent.copy(alpha = 0f),
        )), CircleShape), contentAlignment = Alignment.Center) { face() }
        Text(if (en) "What shall we work on?" else "Què fem avui?", color = Ink, fontSize = 27.sp,
            fontWeight = FontWeight.Bold, lineHeight = 32.sp, letterSpacing = (-.7).sp,
            textAlign = TextAlign.Center, modifier = Modifier.semantics { heading() })
        Spacer(Modifier.height(8.dp))
        Text(if (en) "Start with a message or adapt an idea." else "Escriu-me o tria una idea per adaptar-la.",
            color = Muted, fontSize = 15.sp, lineHeight = 21.sp, textAlign = TextAlign.Center)
        Spacer(Modifier.height(24.dp))
        Surface(shape = RoundedCornerShape(24.dp), color = Superficie.copy(alpha = .90f),
            border = BorderStroke(1.dp, Line), modifier = Modifier.widthIn(max = 446.dp).fillMaxWidth()) {
            Column {
                ideas.forEachIndexed { index, idea ->
                    val tint = if (dark) androidx.compose.ui.graphics.lerp(idea.tone, Color.White, .48f) else idea.tone
                    if (index > 0) HorizontalDivider(modifier = Modifier.padding(start = 62.dp, end = 16.dp), color = Line)
                    Row(Modifier.fillMaxWidth().clickable(role = Role.Button, onClickLabel = if (en) "Edit draft" else "Edita l’esborrany") {
                        onDraft(idea.draft)
                    }.heightIn(min = 60.dp).padding(horizontal = 14.dp, vertical = 9.dp)
                        .testTag("gregal-starter-" + idea.key), verticalAlignment = Alignment.CenterVertically,
                        horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                        Box(Modifier.size(36.dp).background(tint.copy(alpha = .105f), RoundedCornerShape(12.dp)),
                            contentAlignment = Alignment.Center) {
                            Icon(idea.icon, null, tint = tint, modifier = Modifier.size(21.dp))
                        }
                        Text(idea.label, color = Ink, modifier = Modifier.weight(1f), fontSize = 16.sp,
                            lineHeight = 21.sp, fontWeight = FontWeight.Medium)
                        Icon(Icons.AutoMirrored.Rounded.ArrowForward, null, tint = Muted, modifier = Modifier.size(17.dp))
                    }
                }
            }
        }
    }
}
