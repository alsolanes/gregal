package xyz.solanes.gregal

import org.junit.Assert.*
import org.junit.Test

class PushRegistrationsTest {
    @Test fun coalescesDisabledRepliesOnlyForTheCurrentLaunchAndRegistration() {
        val q = PushRegistrations()
        assertFalse(q.justAcknowledged(10, 20))
        q.acknowledged(false, 10)
        assertTrue(q.justAcknowledged(10, 20))
        assertFalse(q.justAcknowledged(9, 20))
        assertFalse(q.justAcknowledged(10, 9))
        assertFalse(q.justAcknowledged(10, 30_010))
        assertFalse(PushRegistrations().justAcknowledged(10, 1000))
        q.acknowledged(true, 10)
        assertFalse(q.justAcknowledged(10, 20))
    }

    @Test fun startupCoalescesAndTokenRotationIsNotLost() {
        val q = PushRegistrations()
        assertNotNull(q.begin("a", null))
        assertNull(q.begin("a", null))
        assertNull(q.begin("a", null))
        assertNull(q.next())
        assertNotNull(q.begin("a", null))
        assertNull(q.begin("a", "new"))
        assertNull(q.begin("a", "newest"))
        assertNull(q.begin("a", null))
        assertEquals("newest", q.next()?.fresh)
        assertNull(q.next())
    }

    @Test fun onlyLatestServerIsRegisteredAfterASwitch() {
        val q = PushRegistrations()
        assertNotNull(q.begin("a", "first"))
        assertNull(q.begin("a", "first"))
        assertNull(q.begin("b", null))
        assertNull(q.begin("c", "latest"))
        assertNull(q.begin("c", null))
        val next = q.next()
        assertEquals("c", next?.origin)
        assertEquals("latest", next?.fresh)
        assertNull(q.next())
        assertNotNull(q.begin("c", null))
    }
}
