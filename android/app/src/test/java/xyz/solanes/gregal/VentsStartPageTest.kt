package xyz.solanes.gregal

import android.graphics.Bitmap
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode
import java.io.File

/**
 * La portada d'inici de Vents (tasca 027): en lloc del fil etern amb Gregal,
 * salutació, compositor, les cares dels vents i les converses recents.
 * Captures a `build/vents-start/`.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h780dp-xhdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class VentsStartPageTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    private val gregal = Wind("gregal", "Gregal", "#8193FF", "Assistent")
    private val xaloc = Wind("xaloc", "Xaloc", "#EFA68F", "Música i concerts")
    private val now = java.time.OffsetDateTime.now()
    private val threads = listOf(
        WindThread("xaloc", "company-xaloc-s2", "Concerts de dissabte a Girona", now.truncatedTo(java.time.temporal.ChronoUnit.DAYS).toString(), 6),
        WindThread("gregal", "company-gregal", "Prepara'm el viatge de divendres", now.minusDays(1).toString(), 40),
    )

    @Test fun historyKeepsSeparateTopicsAndFindsThemByName() {
        val page = WindThread("gregal", "company-gregal-s2", "Web del forn", now.toString())
        val all = threads + page + page
        assertEquals(listOf(page, threads[1]), threadHistory(all, listOf(gregal), "Gregal"))
        assertEquals(listOf(page), threadHistory(all, listOf(gregal), "FORN"))
    }

    private fun show(pal: GregalPalette, onWind: (Wind) -> Unit = {}, onThread: (WindThread) -> Unit = {},
        team: List<VentsInboxRow> = emptyList(), onTeamRow: (VentsInboxRow) -> Unit = {}, news: Map<String, Int> = emptyMap(),
        today: List<TodayLine> = emptyList(), onToday: () -> Unit = {}) {
        ui.mainClock.autoAdvance = false
        ui.setContent {
            CompositionLocalProvider(LocalPal provides pal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = pal.scheme()) {
                    GregalBg {
                        VentsStartPage("ca", "Anna", listOf(gregal, xaloc), threads, "", {}, busy = false,
                            onSend = {}, onWind = { w, _ -> onWind(w) }, onThread = onThread,
                            team = team, onTeamRow = onTeamRow, news = news, today = today, onToday = onToday)
                    }
                }
            }
        }
        ui.mainClock.advanceTimeBy(600)
    }

    private fun save(name: String) {
        val view = ui.activity.window.decorView
        val bmp = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
        ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
        File("build/vents-start/$name.png").also { it.parentFile?.mkdirs() }.outputStream().use { bmp.compress(Bitmap.CompressFormat.PNG, 100, it) }
    }

    @Test fun `la portada ensenya els vents i les converses recents, no un fil`() {
        show(DarkPal)
        ui.onNodeWithTag("start-wind-gregal").assertExists()
        ui.onNodeWithTag("start-wind-xaloc").assertExists()
        ui.onNodeWithText("Concerts de dissabte a Girona").assertExists()
        ui.onNodeWithText("Prepara'm el viatge de divendres").assertExists()
        // De qui és i quan: «Xaloc · Avui 14:32», «Gregal · Ahir».
        ui.onNode(hasText("Xaloc · Avui", substring = true)).assertExists()
        ui.onNodeWithText("Gregal · Ahir").assertExists()
        save("dark")
    }

    @Test fun `tocar una cara obre aquell vent i tocar una conversa la repren`() {
        var wind: Wind? = null
        var thread: WindThread? = null
        show(LightPal, onWind = { wind = it }, onThread = { thread = it })
        save("light")
        ui.onNodeWithTag("start-wind-xaloc").performClick()
        assertEquals("xaloc", wind?.id)
        ui.onNodeWithText("Prepara'm el viatge de divendres").performClick()
        assertEquals("company-gregal", thread?.name)
    }

    private val nowMs = System.currentTimeMillis()
    private val team = listOf(
        VentsInboxRow("wind:xaloc", "Xaloc", "He trobat tres concerts per dissabte i te'ls he desat al calendari.", listOf(xaloc), nowMs - 600_000),
        VentsInboxRow("wind:gregal", "Gregal", "El viatge de divendres ja està reservat.", listOf(gregal), nowMs - 7_200_000),
    )

    @Test fun aQuestionAndTheDayFitTogetherAndWorkIsOneLine() {
        var opened = false
        ui.setContent {
            CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = LightPal.scheme()) {
                    GregalBg {
                        androidx.compose.foundation.layout.Column {
                            VentsStartPage("ca", "Anna", listOf(gregal, xaloc), threads, "", {}, false,
                                onSend = {}, onWind = { _, _ -> }, onThread = {},
                                modifier = androidx.compose.ui.Modifier.weight(1f),
                                team = team, working = setOf("gregal", "xaloc"), waiting = setOf("xaloc"),
                                progress = "Revisant el calendari", onWork = { opened = true },
                                today = listOf(TodayLine("event", "Reunió de projecte", "10:30"), TodayLine("weather", "14°, no plourà")))
                            GregalBottomBar("ca", NavDest.Home, {}, unread = 3, work = 1)
                        }
                    }
                }
            }
        }
        ui.waitForIdle()
        save("activity-light")
        ui.onNodeWithText("Reunió de projecte").assertIsDisplayed()
        // Qui t'espera no «treballa»: només es compta Gregal.
        ui.onNodeWithText("Gregal · Revisant el calendari").performClick()
        assertEquals(true, opened)
        ui.onNodeWithTag("nav-home").assertIsSelected()
    }

    @Test fun withTheDayAheadItShowsTheDayAndNoSuggestions() {
        var opened = false
        show(DarkPal, team = team, today = listOf(TodayLine("now", "Revisa la web")), onToday = { opened = true })
        save("today-dark")
        ui.onNodeWithTag("start-continue").assertDoesNotExist()
        ui.onNodeWithTag("today-lines").performClick()
        assertEquals(true, opened)
    }

    @Test fun aCalmHomeOffersToContinueAndKeepsIdeasOneTapAway() {
        var opened: VentsInboxRow? = null
        show(LightPal, team = team, onTeamRow = { opened = it })
        save("team-light")
        ui.onNodeWithText("Tot en ordre.").assertExists()
        // Les notícies són a Xats: la portada no repeteix la llista.
        ui.onNodeWithText(team.first().preview).assertDoesNotExist()
        ui.onNodeWithTag("start-action-tomorrow").assertExists()
        ui.onNodeWithTag("start-action-organize").assertDoesNotExist()
        ui.onNodeWithTag("start-continue").assertIsDisplayed().performClick()
        assertEquals("wind:xaloc", opened?.key)
        ui.mainClock.autoAdvance = true
        ui.onNodeWithTag("start-options").performClick()
        for (a in startActions("ca")) ui.onNodeWithTag("start-action-" + a.key).assertExists()
    }

    @Test fun `la portada tria les files amb missatges, de la més nova a la més vella`() {
        val empty = VentsInboxRow("wind:ponent", "Ponent", "Llibres", emptyList(), 0L)
        val old = team[1].copy(key = "wind:vell", timestamp = 1L)
        assertEquals(listOf("wind:xaloc", "wind:gregal", "wind:vell"), startFeed(listOf(old, empty) + team).map { it.key })
        assertEquals(1, startFeed(team, max = 1).size)
    }
}
