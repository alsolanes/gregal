package xyz.solanes.gregal

import android.graphics.Bitmap
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.mutableStateOf
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.text.input.TextFieldValue
import androidx.compose.ui.unit.dp
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode
import java.io.File

/**
 * La portada nova (salutació, començaments, equip i recents), la barra de baix
 * i el fil amb la memòria plegada, en el tema Atmosfera i en el de sempre.
 * Captures a `build/redisseny/`.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h800dp-xhdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class RedissenyLookTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    private val winds = listOf(
        Wind("gregal", "Gregal", "#8193FF", "Assistent"), Wind("llam", "Llam", "#E0A26B", "Recerca"),
        Wind("marinada", "Marinada", "#7FC8A9", "Cuina"), Wind("brisa", "Brisa", "#C792EA", "Casa"),
        Wind("garbi", "Garbí", "#F2C14E", "Viatges"), Wind("mestral", "Mestral", "#6EA8FE", "Esport"),
    )
    private val threads = listOf(
        WindThread(wind = "gregal", name = "a", title = "Comparativa d'auriculars", at = java.time.OffsetDateTime.now().minusHours(1).toString()),
        WindThread(wind = "llam", name = "b", title = "Novetats dels models LLM", at = java.time.OffsetDateTime.now().minusHours(3).toString()),
        WindThread(wind = "marinada", name = "c", title = "Menú de la setmana", at = "2026-12-02T10:00:00Z"),
    )

    private val team = System.currentTimeMillis().let { now ->
        listOf(
            VentsInboxRow("wind:llam", "Llam", "Han sortit tres models nous: te'n deixo la comparativa.", listOf(winds[1]), now - 1_800_000),
            VentsInboxRow("wind:gregal", "Gregal", "Auriculars: et recomano els que pesen menys.", listOf(winds[0]), now - 5_400_000),
            VentsInboxRow("wind:marinada", "Marinada", "Menú de la setmana fet i llista de la compra a punt.", listOf(winds[2]), now - 90_000_000),
        )
    }

    private fun save(name: String) {
        val view = ui.activity.window.decorView
        val bmp = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
        ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
        File("build/redisseny/$name.png").also { it.parentFile?.mkdirs() }.outputStream().use { bmp.compress(Bitmap.CompressFormat.PNG, 100, it) }
    }

    @Test fun topicRowsKeepThreadIdentity() {
        val live = listOf(VentsInboxRow("wind:gregal", "Gregal", "preview", winds.take(1), 10))
        val old = WindThread("gregal", "one", "Portada del refugi", "2026-12-10T09:00:00Z")
        val current = WindThread("gregal", "two", "App de reserves", "2026-12-11T09:00:00Z")
        val rows = topicInbox(live, listOf(old, current, old), winds, "") { "two" }
        assertEquals(listOf(current.title, old.title), rows.map { it.title })
        assertEquals(null, rows.first().history)
        assertEquals(old, rows.last().history)
        assertEquals(old, topicInbox(emptyList(), listOf(old, current), winds, "refugi") { "two" }.single().history)
    }

    @Test fun studioInbox() {
        val names = listOf("Gregal", "Tramuntana", "Gregal", "Mestral", "Xaloc")
        val topics = listOf("Portada del refugi", "Textos de la portada", "App de reserves", "Aprendre Python", "Música per al vídeo")
        val filter = mutableStateOf("all")
        ui.setContent {
            CompositionLocalProvider(LocalPal provides LightPal, LocalWindMotion provides false, LocalAvatarTheme provides "pelut") {
                MaterialTheme(colorScheme = LightPal.scheme()) {
                    Column(Modifier.fillMaxSize().background(StudioPaper)) {
                        StudioHeader("Xats", "ca", {}, "Anna")
                        StudioSearch("ca", "") {}
                        VentsInboxFilters("ca", filter.value) { filter.value = it }
                        Column(Modifier.weight(1f)) {
                            names.forEachIndexed { index, name ->
                                val w = Wind(name.lowercase(), name, "#8193FF", "Assistent")
                                ConversationRow(topics[index], name, Color(w.argb), w.faceStyle,
                                    mood = if (index == 0) WindMood.NEWS else null, unreadCount = if (index == 0) 2 else 0,
                                    timestamp = System.currentTimeMillis() - index * 3600000L, onClick = {})
                            }
                        }
                        GregalBottomBar("ca", NavDest.Chats, {})
                    }
                }
            }
        }
        ui.waitForIdle()
        save("studio-inbox")
        ui.onNodeWithText("Fixats").performClick()
        ui.runOnIdle { assertEquals("pinned", filter.value) }
    }

    private fun home(pal: GregalPalette, text: androidx.compose.runtime.MutableState<String> = mutableStateOf("")) {
        ui.mainClock.autoAdvance = false
        ui.setContent {
            CompositionLocalProvider(LocalPal provides pal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = pal.scheme()) {
                    Column(Modifier.fillMaxSize().background(pal.page)) {
                        GregalFloatingHeader("ca", Color(0xFF8193FF), WindStyle(), WindMood.IDLE, false, {}, {}, {})
                        VentsStartPage("ca", "Anna", winds, threads, text.value, { text.value = it }, busy = false,
                            onSend = {}, onWind = { _, _ -> }, onThread = {}, onAllWinds = {}, onAllThreads = {},
                            modifier = Modifier.weight(1f), news = mapOf("llam" to 2), team = team)
                        GregalBottomBar("ca", NavDest.Home, {}, unread = 2, today = 1)
                    }
                }
            }
        }
        ui.mainClock.advanceTimeBy(600)
    }

    @Test fun portadaAtmosfera() { home(AtmosferaFosc); save("portada-atmosfera") }
    @Test fun portadaDeSempre() { home(DarkPal); save("portada-gregal-fosc") }
    @Test fun portadaClara() { home(AtmosferaClar); save("portada-atmosfera-clar") }

    @Test fun unComencamentOmpleElCamp() {
        val text = mutableStateOf("")
        home(AtmosferaFosc, text)
        ui.onNodeWithTag("start-action-research").performClick()
        ui.mainClock.advanceTimeBy(100)
        assertEquals(startActions("ca")[1].prefill, text.value)
    }

    @Test fun laBarraTriaIDiuQuinEs() {
        var got = ""
        ui.setContent {
            CompositionLocalProvider(LocalPal provides AtmosferaFosc) {
                GregalBottomBar("ca", NavDest.Chats, { got = it }, unread = 3)
            }
        }
        ui.onNodeWithTag("nav-chats").assertIsSelected()
        ui.onNodeWithTag("nav-home").assertDoesNotExist()
        ui.onNodeWithTag("nav-projects").assertIsNotSelected()
        assertEquals(listOf("chats", "projects", "winds"), NavDest.phone)
        ui.onNodeWithTag("nav-badge-chats", useUnmergedTree = true).assertExists()
        // Codi ja no és una pestanya: les seves converses són a Xats.
        ui.onNodeWithTag("nav-code").assertDoesNotExist()
        ui.onNodeWithTag("nav-winds").performClick()
        assertEquals(NavDest.Winds, got)
        for (d in NavDest.phone) {
            val b = ui.onNodeWithTag("nav-$d").getBoundsInRoot()
            assertTrue("$d massa petit", b.bottom - b.top >= 48.dp)
        }
    }

    @Test fun xatAtmosfera() {
        ui.mainClock.autoAdvance = false
        val pal = AtmosferaFosc
        ui.setContent {
            CompositionLocalProvider(LocalPal provides pal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = pal.scheme()) {
                    Column(Modifier.fillMaxSize().background(pal.page)) {
                        VentsChatHeader("ca", "Llam", "", Color(0xFFE0A26B), WindStyle(), WindMood.IDLE, onBack = {}, onProfile = {},
                            onSessions = {}, wind = winds[1])
                        Column(Modifier.weight(1f).padding(horizontal = 12.dp, vertical = 10.dp)) {
                            WindBubble(GregalViewModel.PetMsg("user", "Quins models LLM han sortit aquesta setmana?"), Color(0xFFE0A26B), tail = true, showMeta = false)
                            Spacer(Modifier.height(GregalChat.gapBetween))
                            WindBubble(GregalViewModel.PetMsg("pet", "Aquesta setmana n'hi ha tres de destacats:\n\n- **Un model obert** de 70B amb llicència permissiva.\n- **Una versió petita** pensada per al mòbil.\n- **Una actualització** amb context més llarg.\n\nSi vols, te'n faig una comparativa."),
                                Color(0xFFE0A26B), tail = true, showMeta = true)
                            MemoryNotice("ca", listOf("Li interessen els models oberts", "Prefereix respostes curtes")) {}
                        }
                        VentsComposer("ca", TextFieldValue(""), {}, "Escriu a Llam…", canSend = false, accent = Color(0xFFE0A26B)) {}
                    }
                }
            }
        }
        ui.mainClock.advanceTimeBy(600)
        save("xat-atmosfera")
        ui.mainClock.autoAdvance = true
        ui.onNodeWithTag("memory-toggle").performClick()
        ui.waitForIdle()
        save("xat-memoria-oberta")
    }
}
