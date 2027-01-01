package xyz.solanes.gregal

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.input.TextFieldValue

/** Offline fixture, compiled only into the isolated .perf APK. */
class ChatPerfActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        setContent {
            MaterialTheme(typography = gregalTypography(), shapes = gregalShapes()) {
                Surface {
                    Column(Modifier.fillMaxSize().systemBarsPadding()) {
                        LazyColumn(Modifier.weight(1f).fillMaxWidth()) {
                            items(120, key = { it }, contentType = { it % 2 }) { i ->
                                val message = remember(i) {
                                    if (i % 2 == 0) GregalViewModel.PetMsg("user", "Pregunta $i")
                                    else GregalViewModel.PetMsg("pet", "**Resum $i**\n\n- Primer punt\n- Segon punt\n\nUna resposta breu.")
                                }
                                WindBubble(message, Sea)
                            }
                        }
                        var field by remember { mutableStateOf(TextFieldValue()) }
                        VentsComposer("ca", field, { field = it }, "Pregunta", false,
                            modeSelector = { NormalModeButton("Normal") {} },
                            modelLabel = "Gregal", onModel = {},
                            thinkOptions = listOf("default", "medium"), think = "medium", onThink = {}) {}
                    }
                }
            }
        }
    }
}
