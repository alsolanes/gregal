package xyz.solanes.gregal

import android.app.Application
import android.graphics.Bitmap
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.semantics.SemanticsProperties
import androidx.compose.ui.semantics.getOrNull
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.test.core.app.ApplicationProvider
import kotlinx.coroutines.flow.MutableStateFlow
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode
import java.io.File

/**
 * 129: com al web (128), cada vent (Gregal inclòs) té la mateixa capçalera, el vent reacciona amb el
 * cos (assenteix en enviar, s'hi acosta en arribar la resposta, fa que no si falla) i un torn que no
 * ha arribat el diu el vent al fil amb «Torna-ho a provar». Fotogrames clar i fosc a output/ui-review/129/.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class WindHeaderReactTest {
    @Test fun activePortraitLeavesProgressToTheLabel() {
        for (mood in WindMood.entries) {
            assertEquals(mood, windPortraitMood(mood, plain = false))
            assertEquals(if (mood in windWorkMoods) WindMood.IDLE else mood, windPortraitMood(mood, plain = true))
        }
    }

    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()
    private val gregal = Wind("gregal", "Gregal", "#5AA9E6", "Assistent")
    private val xaloc = Wind("xaloc", "Xaloc", "#EFA68F", "Música i concerts")

    private fun vmWith(wind: Wind, msgs: List<GregalViewModel.PetMsg>) =
        GregalViewModel(ApplicationProvider.getApplicationContext<Application>()).apply {
            // Un servidor que no respon: res de dades reals.
            setConn(Conn("127.0.0.1", "9", "", local = true))
            (windChat as MutableStateFlow<Map<String, List<GregalViewModel.PetMsg>>>).value = mapOf(wind.id to msgs)
        }

    private fun show(pal: GregalPalette = LightPal, motion: Boolean = false, content: @Composable () -> Unit) {
        ui.mainClock.autoAdvance = false
        ui.setContent {
            CompositionLocalProvider(LocalPal provides pal, LocalWindMotion provides motion) {
                MaterialTheme(colorScheme = pal.scheme()) { content() }
            }
        }
        ui.mainClock.advanceTimeBy(800)
    }

    private val chat = listOf(GregalViewModel.PetMsg("user", "Hola"), GregalViewModel.PetMsg("pet", "Bon dia!"))

    private fun menuItems(): List<String> = ui.onAllNodes(hasAnyAncestor(isPopup()) and hasClickAction()).fetchSemanticsNodes()
        .map { n -> n.config.getOrNull(SemanticsProperties.Text)?.joinToString("") { it.text }.orEmpty() }

    private fun header(wind: Wind, lang: String): List<String> {
        show { WindConversation(vmWith(wind, chat), lang, wind, onBack = {}) }
        ui.onNode(hasText(wind.name) and hasAnyAncestor(hasTestTag("chat-header-pill")), useUnmergedTree = true).assertExists()
        val header = ui.onNodeWithTag("chat-header").getBoundsInRoot()
        val role = ui.onNodeWithTag("role-pill", useUnmergedTree = true).getBoundsInRoot()
        val slot = ui.onNodeWithTag("chat-header-face", useUnmergedTree = true).getBoundsInRoot()
        assertEquals((header.left + header.right).value, (slot.left + slot.right).value, 1f)
        org.junit.Assert.assertTrue(role.top > slot.bottom)
        ui.onNodeWithTag("chat-header-face", useUnmergedTree = true).getBoundsInRoot().let { assertEquals(44f, (it.right - it.left).value, .5f) }
        ui.mainClock.autoAdvance = true
        ui.onNodeWithTag("chat-more").performClick()
        ui.waitForIdle()
        return menuItems()
    }

    @Test fun centeredIdentity() { header(gregal, "ca") }

    @Test fun tocarLaCaraObreElPerfil() {
        show { WindConversation(vmWith(xaloc, chat), "ca", xaloc, onBack = {}) }
        ui.mainClock.autoAdvance = true
        ui.onNodeWithTag("wind-presence").performClick()
        ui.waitForIdle()
        ui.onNode(isDialog()).assertExists()
    }

    @Test fun cadaEsdevenimentTeLaSevaReaccio() {
        assertEquals(WindReaction.NOD, windReaction(WindEvent.SENT))
        assertEquals(WindReaction.NOD, windReaction(WindEvent.APPROVED))
        assertEquals(WindReaction.LEAN, windReaction(WindEvent.REPLY))
        assertEquals(WindReaction.SHAKE, windReaction(WindEvent.FAILED))
        assertEquals(WindReaction.SHAKE, windReaction(WindEvent.DECLINED))
    }

    @Test fun elFinalDelTornDiuQueHaPassat() {
        val user = GregalViewModel.PetMsg("user", "Hola")
        assertEquals(WindEvent.REPLY, windTurnEvent(listOf(user, GregalViewModel.PetMsg("pet", "Fet"))))
        // «Ho recordaré» arriba després de la resposta: no canvia res.
        assertEquals(WindEvent.REPLY, windTurnEvent(listOf(user, GregalViewModel.PetMsg("pet", "Fet"), GregalViewModel.PetMsg("pet", "x", kind = "memory"))))
        assertEquals(WindEvent.FAILED, windTurnEvent(listOf(user, GregalViewModel.PetMsg("system", "Sense connexió", kind = "error"))))
        // Aturat per tu sense resposta: no és cap error ni cap resposta.
        assertNull(windTurnEvent(listOf(user)))
        assertNull(windTurnEvent(emptyList()))
    }

    private val failed = listOf(
        GregalViewModel.PetMsg("user", "Busca'm un concert per divendres"),
        GregalViewModel.PetMsg("system", "No s'ha pogut connectar amb el servidor.", kind = "error"),
    )

    @Test fun unTornQueFallaElDiuElVentAlFil() {
        show { WindConversation(vmWith(xaloc, failed), "ca", xaloc, onBack = {}) }
        val bubble = hasAnyAncestor(hasTestTag("wind-failed"))
        ui.onNode(hasText("No he pogut arribar-hi") and bubble, useUnmergedTree = true).assertExists()
        ui.onNode(hasText("No s'ha pogut connectar amb el servidor.") and bubble, useUnmergedTree = true).assertExists()
        ui.onNode(hasText("Torna-ho a provar") and hasClickAction()).assertExists()
        // El diu el vent: el seu nom al principi, com a les respostes, i dins del fil.
        ui.onNode(hasTestTag("wind-byline") and hasAnyAncestor(hasTestTag("chat-row")), useUnmergedTree = true).assertExists()
        ui.onNode(hasTestTag("wind-failed") and hasAnyAncestor(hasTestTag("chat-row")), useUnmergedTree = true).assertExists()
    }

    /** La finestra i, a sobre, els menús oberts (cada un és una finestra pròpia). */
    private fun save(name: String) {
        val view = ui.activity.window.decorView
        val bmp = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
        val global = Class.forName("android.view.WindowManagerGlobal")
        val roots = global.getDeclaredField("mViews").apply { isAccessible = true }
            .get(global.getMethod("getInstance").invoke(null)) as List<*>
        ui.runOnUiThread {
            val canvas = android.graphics.Canvas(bmp)
            view.draw(canvas)
            for (popup in roots.filterIsInstance<android.view.View>().filter { it !== view }) {
                val at = popup.layoutParams as? android.view.WindowManager.LayoutParams ?: continue
                canvas.save(); canvas.translate(at.x.toFloat(), at.y.toFloat()); popup.draw(canvas); canvas.restore()
            }
        }
        File("../../output/ui-review/129/$name.png").also { it.parentFile!!.mkdirs() }.outputStream().use {
            bmp.compress(Bitmap.CompressFormat.PNG, 100, it)
        }
    }
}
