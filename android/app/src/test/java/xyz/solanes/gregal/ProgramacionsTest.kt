package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.assertEquals
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class ProgramacionsTest {
    @Test fun parsesTaughtRoutineAndFullText() {
        val raw = """{"items":[{"id":"rutina-x-1","kind":"routine","wind":"x","wind_name":"Xaloc","title":"Vols",
            "detail":"Mira vols","repeat":"daily","time":"08:00","enabled":false,"can_pause":true,
            "text":"Mira vols barats","howto":"- Sense emojis","refs":2}],"counts":{"total":1,"paused":1}}"""
        val a = VentActivityJson.automations(raw).items.single()
        assertEquals("Mira vols barats", a.text)
        assertEquals("- Sense emojis", a.howto)
        assertEquals(2, a.refs)
    }

    @Test fun oldServerWithoutNewFieldsStillParses() {
        val raw = """{"items":[{"id":"remind-x-1","kind":"reminder","wind":"x","title":"ITV","repeat":"once","enabled":true}]}"""
        val a = VentActivityJson.automations(raw).items.single()
        assertEquals("", a.text)
        assertEquals("", a.howto)
        assertEquals(0, a.refs)
    }
}
