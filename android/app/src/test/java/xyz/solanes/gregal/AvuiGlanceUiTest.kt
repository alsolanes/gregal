package xyz.solanes.gregal

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import java.time.OffsetDateTime
import java.time.ZoneId
import java.time.temporal.ChronoUnit
import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

/** La ullada de dalt d'«Avui»: el temps, el calendari i el que segueixes, amb dades d'exemple. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h1500dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class AvuiGlanceUiTest {
    @get:Rule val ui = createComposeRule()

    private val winds = listOf(Wind("gregal", "Gregal", "#4F5BE8", "notícies"), Wind("xaloc", "Xaloc", "#EFA68F", "agenda"))

    // Relatiu al rellotge: el compte enrere és el de veritat.
    private val inTwoHours = OffsetDateTime.now().plusHours(2).plusSeconds(30).truncatedTo(ChronoUnit.SECONDS).toString()
    private val today = java.time.LocalDate.now(ZoneId.systemDefault())

    private fun glance(weather: Boolean = true, events: Boolean = true, follows: Boolean = true) = AvuiGlance(
        weather = if (weather) AvuiWeather("Girona", 13.6, 8.2, 17.0, 3.4, listOf("16", "17", "18"), 61, "07:52", "17:21") else null,
        events = if (!events) emptyList() else listOf(
            AvuiEvent("${today}T23:30:00${OffsetDateTime.now().offset}", "", "Trucada amb en Pau", "Feina"),
            AvuiEvent(today.plusDays(1).atStartOfDay(ZoneId.systemDefault()).toOffsetDateTime().toString(),
                today.plusDays(2).atStartOfDay(ZoneId.systemDefault()).toOffsetDateTime().toString(), "Aniversari de la Marta", "Família"),
        ),
        follows = if (!follows) emptyList() else listOf(
            AvuiFollow("f1", "team", "Barça", title = "Barça – Madrid", at = inTwoHours, detail = "Lliga, jornada 14", url = "https://example.com/partit"),
            AvuiFollow("f2", "other", "Fórmula 1", wind = "xaloc", title = "GP d'Abu Dhabi", detail = "L'última del curs"),
            AvuiFollow("f3", "team", "Girona FC"),
        ),
    )

    private fun view(g: AvuiGlance, place: String = "Girona") = AvuiView(
        "2026-11-24", emptyList(), emptyList(), emptyList(), emptyList(), 0,
        AvuiSettings(place = place, follows = g.follows.map { AvuiFollow(it.id, it.kind, it.name, it.wind) }), g,
    )

    private val follows = mutableListOf<Pair<String, String>>()
    private val unfollows = mutableListOf<String>()
    private val places = mutableListOf<String>()

    private fun show(v: AvuiView, pal: GregalPalette = DarkPal, motion: Boolean = false) {
        ui.setContent {
            CompositionLocalProvider(LocalWindMotion provides motion, LocalPal provides pal) {
                MaterialTheme(colorScheme = pal.scheme()) {
                    Box(Modifier.fillMaxSize().background(pal.surface).testTag("shot")) {
                        AvuiTray("ca", v, winds, false, { _, _ -> }, { _, _ -> }, { _, _ -> }, {},
                            onFollow = { k, n -> follows += k to n }, onUnfollow = { unfollows += it }, onPlace = { places += it })
                    }
                }
            }
        }
    }

    @Test fun localFollowsAreOptIn() {
        show(view(glance()))
        assertTrue(follows.isEmpty())
        ui.onNodeWithTag("nearby-local_news").performScrollTo().performClick()
        ui.onNodeWithTag("nearby-local_events").performScrollTo().performClick()
        assertEquals(listOf("local_news" to "Notícies locals · Girona", "local_events" to "Activitats · Girona"), follows)
    }

    @Test fun activeLocalNewsShowsSourceWithoutDuplicateButton() {
        val news = glanceFollow(AvuiFollowDto("local", "local_news", "Notícies locals · Girona",
            title = "Exemple", url = "https://example.org/article"))
        show(view(glance().copy(follows = listOf(news))))
        ui.onNodeWithTag("nearby-local_news").assertDoesNotExist()
        ui.onNodeWithText("example.org").assertExists()
        ui.onNodeWithTag("nearby-local_events").assertExists()
    }

    @Test fun segueixUnaCosaNovaDesDeLaPantalla() {
        show(view(glance()))
        ui.onNodeWithTag("glance-add").performScrollTo().performClick()
        ui.onNodeWithTag("glance-follow-name").performTextInput("Girona FC")
        ui.onNodeWithText("Un equip").performClick()
        ui.onNodeWithTag("glance-follow-ok").performClick()
        assertEquals(listOf("team" to "Girona FC"), follows)
    }

    @Test fun senseResultatsOAmbErrorHoDiu() {
        val g = AvuiGlance(follows = listOf(
            AvuiFollow("f1", "team", "Barça", none = true),
            AvuiFollow("f2", "other", "Eclipsi", none = true),
            AvuiFollow("f3", "team", "Girona FC", error = "No ho he pogut buscar: sense xarxa"),
        ), weatherError = "no he trobat el temps de «Xyz»")
        show(view(g, place = "Xyz"))
        ui.onNodeWithText("No he trobat partits per a Barça.").assertExists()
        ui.onNodeWithText("No he trobat res sobre Eclipsi.").assertExists()
        ui.onNodeWithText("⚠ No ho he pogut buscar: sense xarxa").assertExists()
        ui.onNodeWithText("⚠ no he trobat el temps de «Xyz»").assertExists()
    }

    @Test fun unErrorEnDesarEsVeu() {
        ui.setContent {
            CompositionLocalProvider(LocalWindMotion provides false, LocalPal provides DarkPal) {
                MaterialTheme(colorScheme = DarkPal.scheme()) {
                    AvuiTray("ca", view(glance()), winds, false, { _, _ -> }, { _, _ -> }, { _, _ -> }, {},
                        glanceMessage = "digues què vols seguir")
                }
            }
        }
        ui.onNodeWithText("⚠ digues què vols seguir").assertExists()
    }

    /** Tasca 140: un seguiment amb partit, un sense, un que ha fallat i el temps, a output/ui-review/140/. */
    private val glance140 get() = glance(events = false).let { it.copy(follows = listOf(it.follows[0],
        AvuiFollow("f4", "team", "Girona FC", none = true), AvuiFollow("f5", "other", "Eclipsi", error = "No ho he pogut buscar: sense xarxa"))) }
}
