package xyz.solanes.gregal

import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyListState
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.lazy.rememberLazyListState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.test.junit4.createComposeRule
import androidx.compose.ui.test.assertIsDisplayed
import androidx.compose.ui.test.onNodeWithTag
import androidx.compose.ui.test.performTouchInput
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

/**
 * El final del fil com a qualsevol missatgeria: en enviar, la vista hi va; i
 * mentre la resposta creix, baixa amb ella fins que el dit la mou. El fil és el
 * de qualsevol xat (missatges amb clau, la targeta de feina i la resposta en
 * directe), amb alçades fixes perquè la posició sigui exacta.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class ChatPinTest {
    @get:Rule val ui = createComposeRule()

    private lateinit var list: LazyListState
    private lateinit var follow: ChatFollowState
    /** Clau i alçada (dp) de cada element; les claus «u…» són missatges teus. */
    private var rows by mutableStateOf((0 until 30).map { (if (it % 2 == 0) "u$it" else "a$it") to 80 })
    private var composer by mutableIntStateOf(80)
    private var viewport by mutableIntStateOf(851)

    private fun host() {
        ui.setContent {
            list = rememberLazyListState()
            follow = rememberChatFollow(list, "fixture", rows.lastOrNull { it.first.startsWith("u") }?.first)
            LazyColumn(Modifier.fillMaxWidth().height(viewport.dp).keepChatEnd(follow).testTag("list"), state = list,
                contentPadding = PaddingValues(top = 56.dp, bottom = composer.dp)) {
                items(rows, key = { it.first }) { Box(Modifier.fillMaxWidth().height(it.second.dp).testTag(it.first)) }
            }
        }
        ui.waitForIdle()
        runBlocking { list.scrollToLatest() }
        ui.waitForIdle()
    }

    private fun set(key: String, height: Int) {
        rows = if (rows.any { it.first == key }) rows.map { if (it.first == key) key to height else it } else rows + (key to height)
    }

    private fun send(height: Int = 60) {
        ui.runOnIdle { follow.send(); set("u-sent", height) }
        ui.waitForIdle()
    }

    private fun offsetOf(key: String) = list.layoutInfo.visibleItemsInfo.first { it.key == key }.offset
    private fun position() = list.firstVisibleItemIndex to list.firstVisibleItemScrollOffset
    private fun px(dp: Int) = dp * ui.density.density

    @Test fun `enviar despres d'haver pujat a llegir porta al final`() {
        host()
        runBlocking { list.scrollToItem(5) }
        ui.waitForIdle()
        send()
        ui.runOnIdle {
            assertFalse("el final a la vista", list.canScrollForward)
            ui.onNodeWithTag("u-sent").assertIsDisplayed()
        }
    }

    @Test fun `si el teclat encongeix la llista al final, el final continua a la vista`() {
        viewport = 700
        host()
        ui.runOnIdle { assertFalse(list.canScrollForward) }
        viewport = 400
        ui.runOnIdle { assertFalse("l'últim missatge sencer a la vista", list.canScrollForward) }
    }

    @Test fun `el final segueix el teclat en el mateix mesurament`() {
        // Sense l'observador de després del layout: només la regla de dins del mesurament.
        viewport = 700
        ui.setContent {
            list = rememberLazyListState()
            follow = androidx.compose.runtime.remember { ChatFollowState(list) }
            LazyColumn(Modifier.fillMaxWidth().height(viewport.dp).keepChatEnd(follow), state = list,
                contentPadding = PaddingValues(top = 56.dp, bottom = composer.dp)) {
                items(rows, key = { it.first }) { Box(Modifier.fillMaxWidth().height(it.second.dp).testTag(it.first)) }
            }
        }
        ui.waitForIdle()
        runBlocking { list.scrollToLatest() }
        ui.waitForIdle()
        // El teclat puja a trossos, un per fotograma.
        for (h in 660 downTo 400 step 40) {
            viewport = h
            ui.runOnIdle { assertFalse("a $h dp l'últim missatge continua sencer", list.canScrollForward) }
        }
        // Si havies pujat a llegir, la llista no es mou sola.
        runBlocking { list.scrollToItem(5) }
        ui.waitForIdle()
        viewport = 300
        ui.runOnIdle { assertEquals(5 to 0, position()) }
    }

    @Test fun `en enviar des del final la bombolla nova entra lliscant, no d'un salt`() {
        host()
        ui.mainClock.autoAdvance = false
        ui.runOnIdle { follow.send(); set("u-sent", 60) }
        val seen = mutableListOf<Int>()
        repeat(40) {
            ui.mainClock.advanceTimeByFrame()
            ui.runOnIdle {
                list.layoutInfo.visibleItemsInfo.firstOrNull { it.key == "u-sent" }?.let { seen += it.offset }
                assertFalse("«Ves al final» no parpelleja mentre llisca", follow.behind)
            }
        }
        ui.mainClock.autoAdvance = true
        ui.waitForIdle()
        ui.runOnIdle { assertFalse("acaba al final", list.canScrollForward) }
        assertTrue("passa per posicions intermèdies: $seen", seen.distinct().size > 4)
        assertEquals("sempre cap amunt: $seen", seen.sortedDescending(), seen)
    }

    @Test fun `en enviar des del final no es mou res`() {
        host()
        val before = ui.runOnIdle { position() }
        send()
        ui.runOnIdle {
            assertFalse("el final a la vista", list.canScrollForward)
            assertTrue("la llista no ha saltat", position().first >= before.first)
        }
    }

    @Test fun `mentre la resposta creix la vista baixa amb ella`() {
        host()
        send()
        ui.mainClock.autoAdvance = false
        for (h in 20..1600 step 20) {
            ui.runOnIdle { set("a-reply", h) }
            ui.mainClock.advanceTimeByFrame()
            ui.mainClock.advanceTimeByFrame()
            ui.runOnIdle { assertFalse("alçada $h: el final a la vista", list.canScrollForward) }
        }
        ui.mainClock.autoAdvance = true
        ui.waitForIdle()
        ui.runOnIdle { assertFalse("el final continua a la vista", list.canScrollForward) }
    }

    @Test fun `si el dit puja, surt el boto per tornar al final`() {
        host()
        send()
        set("a-reply", 1500)
        ui.waitForIdle()
        ui.onNodeWithTag("list").performTouchInput {
            down(center)
            repeat(10) { moveBy(Offset(0f, 20f)) }
            up()
        }
        ui.waitForIdle()
        ui.runOnIdle { assertTrue("surt «↓»", follow.behind) }
    }

    @Test fun `en passar a definitiva el final no salta`() {
        host()
        send()
        set("w-work", 96)
        set("a-reply", 300)
        // La definitiva és més baixa (el directe duia el cursor) i la targeta de
        // feina perd la línia d'activitat: el final s'hi queda enganxat.
        ui.runOnIdle { set("a-reply", 270); set("w-work", 94) }
        ui.waitForIdle()
        ui.runOnIdle {
            assertFalse("el final a la vista", list.canScrollForward)
            ui.onNodeWithTag("a-reply").assertIsDisplayed()
        }
    }

    @Test fun `si arrossegues mentre s'escriu la llista ja no es mou sola`() {
        host()
        send()
        set("a-reply", 300)
        // Un dit que baixa una mica la llista, a poc a poc (sense inèrcia).
        ui.onNodeWithTag("list").performTouchInput {
            down(center)
            repeat(10) { moveBy(Offset(0f, 20f)) }
            up()
        }
        ui.waitForIdle()
        val read = ui.runOnIdle { position() }
        ui.runOnIdle { assertTrue("has pujat a llegir", follow.behind) }
        ui.runOnIdle { set("a-reply", 100) }
        ui.waitForIdle()
        ui.runOnIdle { set("a-reply", 900) }
        ui.waitForIdle()
        ui.runOnIdle { assertEquals("on l'has deixat", read, position()) }
    }

    @Test fun `ves al final hi arriba i s'hi queda mentre la resposta creix`() {
        host()
        send()
        set("a-reply", 1500)
        ui.waitForIdle()
        // El dit puja a llegir: des d'aleshores la llista ja no el segueix.
        ui.onNodeWithTag("list").performTouchInput {
            down(center)
            repeat(10) { moveBy(Offset(0f, 20f)) }
            up()
        }
        ui.waitForIdle()
        ui.runOnIdle { assertTrue(follow.behind) }
        runBlocking { follow.toEnd(animate = false) }
        ui.waitForIdle()
        ui.runOnIdle { assertFalse("al final", list.canScrollForward) }
        ui.mainClock.autoAdvance = false
        for (h in 1520..3000 step 40) {
            ui.runOnIdle { set("a-reply", h) }
            ui.mainClock.advanceTimeByFrame()
            ui.mainClock.advanceTimeByFrame()
            ui.runOnIdle { assertFalse("alçada $h: encara al final", list.canScrollForward) }
        }
        ui.mainClock.autoAdvance = true
        // El que hi ha al final s'encongeix (la resposta passa a definitiva): no salta amunt.
        ui.runOnIdle { set("a-reply", 2900) }
        ui.waitForIdle()
        ui.runOnIdle { assertFalse(list.canScrollForward) }
    }

    @Test fun `despres de ves al final, el dit el deixa anar`() {
        host()
        send()
        set("a-reply", 1500)
        runBlocking { follow.toEnd(animate = false) }
        ui.waitForIdle()
        ui.onNodeWithTag("list").performTouchInput {
            down(center)
            repeat(10) { moveBy(Offset(0f, 20f)) }
            up()
        }
        ui.waitForIdle()
        val read = ui.runOnIdle { position() }
        ui.runOnIdle { set("a-reply", 2200) }
        ui.waitForIdle()
        ui.runOnIdle {
            assertEquals("on l'has deixat", read, position())
            assertTrue(follow.behind)
        }
    }
}
