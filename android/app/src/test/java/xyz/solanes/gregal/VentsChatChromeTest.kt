package xyz.solanes.gregal

import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.unit.dp
import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class VentsChatChromeTest {
    @get:Rule val ui = createComposeRule()

    @Test fun historyRowShowsUnreadCountWithoutLiveMood() {
        var opened = false
        ui.setContent {
            ConversationRow("Projecte", "Notes", Sea, WindStyle(), unreadCount = 3, onClick = { opened = true })
        }
        ui.onNodeWithText("3").assertIsDisplayed()
        ui.onNodeWithText("Projecte").performClick()
        ui.runOnIdle { assertTrue(opened) }
    }

    @Test fun replyActionsHaveRoomForTouch() {
        ui.setContent {
            WindBubble(GregalViewModel.PetMsg("pet", "Resposta"), Sea, onCopyText = {}, onCopy = {})
        }
        for (tag in listOf("copy-reply", "share-reply")) {
            ui.onNodeWithTag(tag).assertWidthIsAtLeast(48.dp).assertHeightIsAtLeast(48.dp)
        }
    }


    /** El «+» només hi és amb el camp tocat: primer el focus, després el botó. */
    private fun openPlus() {
        ui.onNodeWithTag("vents-composer-field").performClick()
        ui.onNodeWithContentDescription(tr("ca", "app.mode.more")).performClick()
    }

    // El «+» és sempre a la vista (com a Grok o als dots): en repòs, amb focus i
    // buit després d'haver escrit; amb eines, adjuntar no s'ha de descobrir.
    @Test fun thePlusIsAlwaysThereWhenThereAreTools() {
        var focus: androidx.compose.ui.focus.FocusManager? = null
        ui.setContent {
            CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = LightPal.scheme()) {
                    var field by remember { mutableStateOf(TextFieldValue("")) }
                    focus = androidx.compose.ui.platform.LocalFocusManager.current
                    VentsComposer("ca", field, { field = it }, "Escriu…", false, onAttachDoc = {}) {}
                }
            }
        }
        val plus = hasContentDescription(tr("ca", "app.mode.more"))
        ui.onNode(plus).assertIsDisplayed()
        ui.onNodeWithTag("vents-composer-field").performClick()
        ui.onNode(plus).assertIsDisplayed()
        ui.onNodeWithTag("vents-composer-field").performTextInput("hola")
        ui.onNodeWithTag("vents-composer-field").performTextClearance()
        ui.runOnIdle { focus!!.clearFocus() }
        ui.onNode(plus).assertIsDisplayed()
    }

    @Test fun composerRetainsDraftAndOnlySendsNonBlankText() {
        var sent = ""
        ui.setContent {
            CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = LightPal.scheme()) {
                    var field by remember { mutableStateOf(TextFieldValue("")) }
                    VentsComposer("ca", field, { field = it }, "Escriu…", field.text.isNotBlank()) { sent = field.text }
                }
            }
        }
        ui.onNodeWithContentDescription(tr("ca", "app.vents.send")).assertIsNotEnabled()
        ui.onNodeWithText("Escriu…").performTextInput("@Xaloc una idea")
        ui.onNodeWithContentDescription(tr("ca", "app.vents.send")).assertIsEnabled().performClick()
        ui.runOnIdle { assertEquals("@Xaloc una idea", sent) }
    }

    @Test fun composerWithToolsExposesWorkspaceAndPlusMenu() {
        var openedWs = false
        var attached = false
        val st = ServerState(mode = "code", access = "edits", project = "gregal-live", branch = "main")
        ui.setContent {
            CompositionLocalProvider(LocalPal provides DarkPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = DarkPal.scheme()) {
                    var field by remember { mutableStateOf(TextFieldValue("")) }
                    VentsComposer(
                        "ca", field, { field = it }, "Escriu…", false,
                        busy = true, accent = Color(0xFFEFA68F), st = st,
                        onAttachDoc = { attached = true },
                        onWorkspace = { openedWs = true },
                    ) {}
                }
            }
        }
        // La carpeta ja no fa una fila fixa sobre el camp: és al «+» → Carpeta, amb el projecte i la branca.
        ui.onNodeWithText("gregal-live · main").assertDoesNotExist()
        openPlus()
        ui.onNodeWithText("gregal-live · main").assertIsDisplayed()
        ui.onNodeWithText(tr("ca", "app.carpeta.title")).performClick()
        ui.runOnIdle { assertTrue(openedWs) }
        openPlus()
        ui.onNodeWithText(tr("ca", "app.composer.attachDoc")).assertIsDisplayed().performClick()
        ui.runOnIdle { assertTrue(attached) }
    }

    @Test fun thePlusMenuKeepsSettingsOutOfTheComposer() {
        // El «+» és per al que va dins d'un missatge. Els permisos són al «…» de
        // la capçalera i les webs, a la carpeta: al «+» competien amb adjuntar.
        ui.setContent {
            CompositionLocalProvider(LocalPal provides DarkPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = DarkPal.scheme()) {
                    var field by remember { mutableStateOf(TextFieldValue("")) }
                    VentsComposer("ca", field, { field = it }, "Escriu…", false,
                        accent = Color(0xFFEFA68F), st = ServerState(mode = "act", access = "edits"),
                        onAttachDoc = {}, onAttachImage = {}, onWorkspace = {}, onVoiceTalk = {}) {}
                }
            }
        }
        openPlus()
        ui.onNodeWithText(tr("ca", "app.preview.open")).assertDoesNotExist()
        ui.onNodeWithText(tr("ca", "app.perm.menu")).assertDoesNotExist()
        ui.onNodeWithText(tr("ca", "app.composer.attachImage")).assertIsDisplayed()
        ui.onNodeWithText(tr("ca", "app.composer.attachDoc")).assertIsDisplayed()
    }

    @Test fun thePlusMenuTurnsDeepOnAndTheChipTurnsItOff() {
        val deep = mutableStateOf(false)
        ui.setContent {
            CompositionLocalProvider(LocalPal provides DarkPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = DarkPal.scheme()) {
                    var field by remember { mutableStateOf(TextFieldValue("")) }
                    VentsComposer("ca", field, { field = it }, "Escriu…", false,
                        accent = Color(0xFFEFA68F), tempesta = deep.value, onTempesta = { deep.value = !deep.value }) {}
                }
            }
        }
        // Al «+», amb el nom i què fa; la barra no hi porta cap icona misteriosa.
        ui.onAllNodesWithText(tr("ca", "app.tempesta.title")).assertCountEquals(0)
        openPlus()
        ui.onNodeWithText(tr("ca", "app.tempesta.title")).assertIsDisplayed().performClick()
        ui.runOnIdle { assertTrue(deep.value) }
        ui.waitForIdle()
        // Encès, es veu en un xip i es treu d'un toc.
        ui.onNodeWithTag("tempesta-chip").assertIsDisplayed().performClick()
        ui.runOnIdle { assertFalse(deep.value) }
    }

    @Test fun switchToCodeDirectlyFromAnActiveChat() {
        var switches = 0
        var activity = 0
        ui.setContent {
            CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = LightPal.scheme()) {
                    VentsChatHeader("ca", "Gregal", "", Color(0xFFEFA68F), WindStyle(), WindMood.THINKING,
                        onBack = {}, onProfile = {}, onCode = { switches++ }, onTasks = { activity++ })
                }
            }
        }
        ui.onNodeWithTag("chat-more").performClick()
        ui.onNodeWithText("Activitat i tasques llargues").performClick()
        ui.runOnIdle { assertEquals(1, activity) }
        ui.onNodeWithTag("chat-more").performClick()
        ui.onNodeWithText("Vents").assertIsSelected().performClick()
        ui.runOnIdle { assertEquals(0, switches) }
        ui.onNodeWithTag("chat-more").performClick()
        ui.onNodeWithText("Codi").assertIsDisplayed().assertIsNotSelected().performClick()
        ui.onNodeWithTag("chat-mode-switch").assertDoesNotExist()
        ui.runOnIdle { assertEquals(1, switches) }
    }

    @Test fun theChatMenuCarriesThePermission() {
        var openedPerm = false
        ui.setContent {
            CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = LightPal.scheme()) {
                    VentsChatHeader("ca", "Xaloc", "", Color(0xFFEFA68F), WindStyle(),
                        WindMood.IDLE, onBack = {}, onProfile = {},
                        access = "edits", onPerm = { openedPerm = true })
                }
            }
        }
        ui.onNodeWithContentDescription(tr("ca", "app.vents.more")).performClick()
        // El nivell actual va a la dreta de «Permisos», en paraules curtes.
        ui.onNodeWithText(tr("ca", "app.perm.editsShort")).assertIsDisplayed()
        ui.onNodeWithText(tr("ca", "app.perm.menu")).performClick()
        ui.runOnIdle { assertTrue(openedPerm) }
    }

    @Test fun tapsOnLinkChipCopyTheRealUrlToTheClipboard() {
        val url = "https://ca.wikipedia.org/wiki/Roure"
        var copied = false
        ui.setContent {
            CompositionLocalProvider(LocalPal provides DarkPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = DarkPal.scheme()) {
                    androidx.compose.material3.Surface(color = androidx.compose.ui.graphics.Color(0xFF13151B)) {
                        androidx.compose.foundation.layout.Column(
                            androidx.compose.ui.Modifier.fillMaxSize().padding(12.dp),
                        ) {
                            MessageLinks("ca", "Mira [el roure]($url) i també https://example.org/informe.pdf. Prou.", Color(0xFFEFA68F)) { copied = true }
                        }
                    }
                }
            }
        }
        // Captura real del render (píxels), no només semàntica.
        ui.waitForIdle()
        ui.runOnIdle {
            val activity = androidx.test.runner.lifecycle.ActivityLifecycleMonitorRegistry.getInstance()
                .getActivitiesInStage(androidx.test.runner.lifecycle.Stage.RESUMED).single()
            val view = activity.window.decorView
            val bmp = android.graphics.Bitmap.createBitmap(view.width, view.height, android.graphics.Bitmap.Config.ARGB_8888)
            view.draw(android.graphics.Canvas(bmp))
            java.io.File("build/link-ui", "chips-dark.png").also { it.parentFile!!.mkdirs() }.outputStream().use {
                bmp.compress(android.graphics.Bitmap.CompressFormat.PNG, 100, it)
            }
        }
        val chip = ui.onNodeWithContentDescription(tr("ca", "app.vents.copyLink") + ": el roure")
        chip.assertIsDisplayed().performClick()
        ui.runOnIdle {
            assertTrue(copied)
            val cm = androidx.test.core.app.ApplicationProvider.getApplicationContext<android.app.Application>()
                .getSystemService(android.content.ClipboardManager::class.java)
            assertEquals(url, cm.primaryClip?.getItemAt(0)?.text?.toString())
        }
    }

    @Test fun whileTheWindWorksTheSendButtonBecomesStop() {
        var stopped = false
        var sent = false
        ui.setContent {
            CompositionLocalProvider(LocalPal provides DarkPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = DarkPal.scheme()) {
                    var field by remember { mutableStateOf(TextFieldValue("text") ) }
                    VentsComposer("ca", field, { field = it }, "Escriu…", true,
                        busy = true, accent = Color(0xFFEFA68F), onStop = { stopped = true }) { sent = true }
                }
            }
        }
        // Amb text mentre el vent treballa, el botó envia (steer): el
        // missatge entra al context del torn sense aturar-lo.
        ui.onNodeWithContentDescription(tr("ca", "app.vents.send")).assertIsDisplayed().performClick()
        ui.runOnIdle { assertTrue("amb esborrany el toc envia el steer, no atura", sent && !stopped) }
        ui.onAllNodesWithContentDescription(tr("ca", "app.vents.stop")).assertCountEquals(0)
    }
}
