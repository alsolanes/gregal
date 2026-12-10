package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.getValue
import androidx.compose.runtime.setValue
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

/** «Avui» comença amb el resum del dia: una targeta per vent que ha fet o proposa alguna cosa. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h1500dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class AvuiBriefUiTest {
    @get:Rule val ui = createComposeRule()

    private val winds = listOf(
        Wind("garbi", "Garbí", "#29BCA3", "casa"),
        Wind("xaloc", "Xaloc", "#EFA68F", "futbol"),
        Wind("oratge", "Oratge", "#4F5BE8", "temps", kit = "weather"),
        Wind("mestral", "Mestral", "#B07CE8", "lectura"),
    )

    private fun sample() = AvuiView(
        date = "2026-11-10",
        now = listOf(
            AvuiCard("c1", "garbi", "Garbí", "feina:r1", "now", "La comparativa de neveres és a punt",
                actions = listOf(AvuiAction("Explica'm el resultat", "Explica'm"))),
            AvuiCard("c2", "garbi", "Garbí", "brief", "now", "Compra la nevera abans de divendres",
                actions = listOf(AvuiAction("Més detalls", "Més sobre la nevera"))),
        ),
        fyi = listOf(
            AvuiCard("c3", "oratge", "Oratge", "heart", "fyi", "Plourà a partir de les 17 h",
                actions = listOf(AvuiAction("Més detalls", "Més sobre la pluja"))),
            // Ja descartada: el Mestral no té res avui.
            AvuiCard("c5", "mestral", "Mestral", "heart", "fyi", "Un llibre nou", state = "dismissed"),
        ),
        ahead = emptyList(),
        done = listOf(AvuiCard("c4", "xaloc", "Xaloc", "feina:r2", "now", "La crònica del partit, feta", state = "done")),
        held = 0,
        settings = AvuiSettings(follows = listOf(AvuiFollow("barca", "team", "Barça", wind = "xaloc"))),
        glance = AvuiGlance(weather = AvuiWeather("Girona", 14.0, 9.0, 17.0, 3.0, listOf("17", "18"), 61, "07:40", "17:30")),
    )

    @Test fun elResumTriaPerVentISaltaElsQuiets() {
        val b = AvuiBriefLogic.briefs(sample(), winds)
        assertEquals(listOf("garbi", "oratge", "xaloc"), b.map { it.wind.id })
        assertEquals("c1", b[0].did?.id)
        assertEquals("c2", b[0].proposes?.id)
        assertNull(b[1].did); assertEquals("c3", b[1].proposes?.id)
        assertEquals("c4", b[2].did?.id); assertNull(b[2].proposes)
        assertTrue(AvuiBriefLogic.briefs(sample().copy(now = emptyList(), fyi = emptyList(), done = emptyList()), winds).isEmpty())
    }

    @Test fun senseResDeCapVentNoHiHaResum() {
        ui.setContent {
            CompositionLocalProvider(LocalWindMotion provides false, LocalPal provides DarkPal) {
                AvuiTray("ca", sample().copy(now = emptyList(), fyi = emptyList(), done = emptyList()), winds, false,
                    { _, _ -> }, { _, _ -> }, { _, _ -> }, {})
            }
        }
        ui.onNodeWithTag("glance-weather").assertExists()
        ui.onNodeWithTag("avui-brief").assertDoesNotExist()
    }
}
