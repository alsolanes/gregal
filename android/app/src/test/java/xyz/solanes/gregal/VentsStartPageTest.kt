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
        team: List<VentsInboxRow> = emptyList(), onTeamRow: (VentsInboxRow) -> Unit = {}, news: Map<String, Int> = emptyMap()) {
        ui.mainClock.autoAdvance = false
        ui.setContent {
            CompositionLocalProvider(LocalPal provides pal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = pal.scheme()) {
                    GregalBg {
                        VentsStartPage("ca", "Anna", listOf(gregal, xaloc), threads, "", {}, busy = false,
                            onSend = {}, onWind = { w, _ -> onWind(w) }, onThread = onThread,
                            team = team, onTeamRow = onTeamRow, news = news)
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

    @Test fun waitingTakesPriorityAndOldThreadsStayIdle() {
        var opened = false
        val old = team.last().copy(key = "topic:old", history = WindThread("gregal", "old"))
        ui.setContent {
            CompositionLocalProvider(LocalPal provides DarkPal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = DarkPal.scheme()) {
                    GregalBg {
                        androidx.compose.foundation.layout.Column {
                            VentsStartPage("ca", "Anna", listOf(gregal, xaloc), threads, "", {}, false,
                                onSend = {}, onWind = { _, _ -> }, onThread = {},
                                modifier = androidx.compose.ui.Modifier.weight(1f),
                                team = listOf(team.first(), old), working = setOf("gregal", "xaloc"),
                                waiting = setOf("xaloc"), news = mapOf("xaloc" to 3, "gregal" to 2),
                                progress = "Revisant el calendari", onWork = { opened = true })
                            GregalBottomBar("ca", NavDest.Home, {}, unread = 3, work = 1)
                        }
                    }
                }
            }
        }
        ui.waitForIdle()
        save("activity-dark")
        ui.onNodeWithText("Cal la teva resposta").assertExists()
        ui.onNodeWithTag("start-news-xaloc").assertDoesNotExist()
        ui.onNodeWithText(old.preview).assertExists()
        ui.onNodeWithText("Revisant el calendari").performClick()
        assertEquals(true, opened)
        ui.onNodeWithTag("nav-home").assertIsSelected()
    }

    @Test fun `amb notícies, la portada diu què ha fet cada vent, una fila per vent`() {
        var opened: VentsInboxRow? = null
        show(LightPal, team = team, onTeamRow = { opened = it }, news = mapOf("xaloc" to 2))
        save("team-light")
        ui.onNodeWithTag("start-wind-gregal").assertDoesNotExist()
        ui.mainClock.autoAdvance = true
        ui.onNodeWithTag("start-options").performClick()
        ui.onNodeWithTag("start-wind-gregal").assertExists()
        ui.mainClock.autoAdvance = true
        ui.onNodeWithTag("start-options").performClick()
        ui.onNodeWithTag("start-news").assertExists()
        ui.onNodeWithText("He trobat tres concerts per dissabte i te'ls he desat al calendari.").assertExists()
        // Les converses per títol ja no hi surten: la portada és de l'equip.
        ui.onNodeWithText("Concerts de dissabte a Girona").assertDoesNotExist()
        ui.onNodeWithTag("start-news-xaloc").performScrollTo().performClick()
        assertEquals("wind:xaloc", opened?.key)
    }

    @Test fun `els començaments són pastilles i omplen el camp`() {
        show(DarkPal, team = team)
        save("team-dark")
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
