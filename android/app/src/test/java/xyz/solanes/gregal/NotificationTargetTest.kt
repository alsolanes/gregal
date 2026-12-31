package xyz.solanes.gregal

import android.app.Application
import android.app.NotificationManager
import android.content.Context
import androidx.test.core.app.ApplicationProvider
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.Shadows.shadowOf
import org.robolectric.annotation.Config

/**
 * Tocar un avís ha d'obrir la conversa que l'ha provocat. Abans, un torn de
 * Codi acabat o el permís que demanava un altre vent arribaven del servidor com
 * a novetat del vent Gregal, i el toc obria el xat de Gregal.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
class NotificationTargetTest {
    @Test fun finishingOneTurnDoesNotSilenceOtherTasksOrAnApproval() {
        val recent = RecentReplies()
        val reply = novetat().copy(text = "L’anàlisi ja està feta", session = "company-gregal-s1")
        recent.mark("one", "wind:gregal", reply.session, reply.text, 500L)
        assertTrue(recent.alreadySent("one", reply, 510L))
        assertFalse(recent.alreadySent("one", reply.copy(text = "Espero el teu permís"), 520L))
        assertFalse(recent.alreadySent("one", reply.copy(wind = "xaloc"), 520L))
        assertFalse(recent.alreadySent("one", reply.copy(session = "company-gregal-s2"), 520L))
        assertFalse(recent.alreadySent("two", reply, 520L))
        assertFalse(recent.alreadySent("one", reply.copy(messageId = "new"), 520L))
        assertFalse(recent.alreadySent("one", reply, 120_500L))
        val prefix = "🌊".repeat(400)
        recent.mark("one", "code:work", "", prefix + " fi", 530L)
        assertTrue(recent.alreadySent("one", novetat(conversation = "work").copy(text = prefix + "…"), 540L))
        assertTrue(recent.alreadySent("one", reply, 541L))
    }

    @Test fun ongoingWorkNamesGregalOnceAndKeepsTheExactThread() {
        val ctx = ApplicationProvider.getApplicationContext<Application>()
        val origin = NotificationOrigins.local().id
        val thread = "company-gregal-s7"
        GregalNotifications.workStarted(ctx, "wind:gregal", "Gregal", origin, thread)
        try {
            val n = GregalNotifications.working(ctx)
            val title = n.extras.getCharSequence(android.app.Notification.EXTRA_TITLE).toString()
            assertEquals(1, Regex("Gregal").findAll(title).count())
            val target = NotificationNavigation.consume(shadowOf(n.contentIntent).savedIntent)
            assertEquals(thread, target?.session)
            assertEquals("wind:gregal", target?.target)
        } finally {
            GregalNotifications.workFinished(ctx, false, target = "wind:gregal", origin = origin)
            GregalNotifications.serviceGone()
        }
    }

    @Test fun tasksOpenTheirOwnChatAndReadingOneCannotDismissAnother() {
        val ctx = ApplicationProvider.getApplicationContext<Application>()
        shadowOf(ctx).grantPermissions(android.Manifest.permission.POST_NOTIFICATIONS)
        val origin = NotificationOrigins.local().id
        val nm = ctx.getSystemService(NotificationManager::class.java)
        val a = novetat(source = "feina:encarrec").copy(session = "company-gregal-s1", messageId = "m1")
        val b = a.copy(id = "n-other", session = "company-gregal-s2", source = "job", messageId = "m2")
        for (n in listOf(a, b)) WindNotifications.veu(ctx, n, origin)
        val first = nm.activeNotifications.single { it.tag?.endsWith(a.session) == true }
        val destination = NotificationNavigation.consume(shadowOf(first.notification.contentIntent).savedIntent)
        assertEquals(NotificationDestination(origin, "wind:gregal", "m1", a.session), destination)
        assertEquals(a.text, first.notification.extras.getCharSequence(android.app.Notification.EXTRA_TEXT).toString())
        NotificationNavigation.cancelRead(ctx, "another-phone", listOf(a.id))
        assertEquals(2, nm.activeNotifications.size)
        NotificationNavigation.cancelRead(ctx, origin, listOf(a.id))
        assertTrue(nm.activeNotifications.single().tag!!.endsWith(b.session))
        WindNotifications.veu(ctx, b.copy(id = "newer"), origin)
        NotificationNavigation.cancelRead(ctx, origin, listOf(b.id))
        assertEquals(1, nm.activeNotifications.size)
    }

    @Test fun taskPendingBeforeUpdateCanStillOpen() {
        val intent = android.content.Intent().putExtra(NotificationNavigation.EXTRA_TARGET, "rot:encarrec")
            .putExtra(NotificationNavigation.EXTRA_SESSION, "company-vent-del-sud-s12345")
        assertEquals("wind:vent-del-sud", NotificationNavigation.consume(intent)?.target)
    }

    @Test fun projectsKeepDistinctAlertTargets() {
        val a = novetat(source="project:named:forn").copy(ts=40,text="a")
        val b = novetat(source="project:app:abc").copy(ts=40,text="b")
        assertEquals(a.source,WindNotifications.targetOf(a))
        assertEquals("app:abc",monitoredKey(b.source))
        assertEquals(2,WindWatchLogic.noves(listOf(a,b),0L).first.size)
        assertEquals(null,monitoredKey("project:app:"))
        assertEquals(null,monitoredKey("project:other:x"))
    }

    private fun novetat(wind: String = "gregal", source: String = "torn", conversation: String = "") =
        WindNovetat(100, wind, "Gregal", source, "Espero el teu permís", id = "n-abcd1", conversation = conversation)

    @Test fun `un torn de Codi porta a la seva conversa`() {
        assertEquals("code:2026-12-03-app", WindNotifications.targetOf(novetat(conversation = "2026-12-03-app")))
    }

    @Test fun `el permis d'un vent porta al seu xat i una rotllana a la seva`() {
        assertEquals("wind:xaloc", WindNotifications.targetOf(novetat(wind = "xaloc")))
        assertEquals("rot:colla1", WindNotifications.targetOf(novetat(wind = "xaloc", source = "feina:colla1")))
        // La resposta d'un permís aparcat d'un xat 1:1 torna al xat del vent.
        assertEquals("wind:xaloc", WindNotifications.targetOf(novetat(wind = "xaloc", source = "feina:decisio")))
    }

    @Test fun `la novetat del servidor porta la conversa`() {
        val n = AvuiJson.novetat("""{"novetat":{"ts":1,"wind":"gregal","name":"Gregal","source":"torn","text":"Fet","id":"n-abcd1","conversation":"2026-12-03-app"}}""")
        assertEquals("2026-12-03-app", n?.conversation)
        // Servidor antic: sense camp, cap conversa (porta al vent, com abans).
        val old = AvuiJson.novetat("""{"novetat":{"ts":1,"wind":"xaloc","name":"Xaloc","source":"remind","text":"Hola","id":"n-abcd2"}}""")
        assertEquals("", old?.conversation)
    }

    @Test fun `l'avis publicat obre la conversa de Codi exacta`() {
        val ctx = ApplicationProvider.getApplicationContext<Application>()
        shadowOf(ctx).grantPermissions(android.Manifest.permission.POST_NOTIFICATIONS)
        val origin = NotificationOrigins.local().id
        WindNotifications.veu(ctx, novetat(conversation = "2026-12-03-app"), origin)
        val nm = ctx.getSystemService(NotificationManager::class.java)
        val posted = nm.activeNotifications.single { it.tag?.contains("code:2026-12-03-app") == true }
        // L'avís diu «Codi», no el nom del vent Gregal.
        assertEquals(tr(Prefs(ctx).idioma, "app.mode.code"),
            posted.notification.extras.getCharSequence(android.app.Notification.EXTRA_TITLE)?.toString())
        val intent = shadowOf(posted.notification.contentIntent).savedIntent
        val dest = NotificationNavigation.consume(intent)
        assertNotNull(dest)
        assertEquals("code:2026-12-03-app", dest!!.target)
        assertEquals(origin, dest.originId)
    }

    @Test fun `l'avis d'un vent porta el fil on es el missatge`() {
        val n = AvuiJson.novetat("""{"novetat":{"ts":1,"wind":"xaloc","name":"Xaloc","source":"remind","text":"Hola","id":"n-abcd3","message_id":"m1","session":"company-xaloc-s1765400000"}}""")
        assertEquals("company-xaloc-s1765400000", n?.session)
        val ctx = ApplicationProvider.getApplicationContext<Application>()
        shadowOf(ctx).grantPermissions(android.Manifest.permission.POST_NOTIFICATIONS)
        WindNotifications.veu(ctx, n!!, NotificationOrigins.local().id)
        val nm = ctx.getSystemService(NotificationManager::class.java)
        val posted = nm.activeNotifications.single { it.tag?.contains("wind:xaloc") == true }
        val dest = NotificationNavigation.consume(shadowOf(posted.notification.contentIntent).savedIntent)
        assertEquals("wind:xaloc", dest?.target)
        assertEquals("company-xaloc-s1765400000", dest?.session)
        assertEquals("m1", dest?.messageId)
    }

    @Test fun `dos avisos de converses diferents no es trepitgen`() {
        val ctx = ApplicationProvider.getApplicationContext<Application>()
        shadowOf(ctx).grantPermissions(android.Manifest.permission.POST_NOTIFICATIONS)
        val origin = NotificationOrigins.local().id
        WindNotifications.veu(ctx, novetat(conversation = "conv-a"), origin)
        WindNotifications.veu(ctx, novetat(wind = "xaloc"), origin)
        val nm = ctx.getSystemService(NotificationManager::class.java)
        val targets = nm.activeNotifications.map { NotificationNavigation.consume(shadowOf(it.notification.contentIntent).savedIntent)?.target }
        assertTrue(targets.containsAll(listOf("code:conv-a", "wind:xaloc")))
    }

    @Test fun twoLocalRepliesFromOneWindKeepTheirOwnSessions() {
        val ctx = ApplicationProvider.getApplicationContext<Application>()
        shadowOf(ctx).grantPermissions(android.Manifest.permission.POST_NOTIFICATIONS)
        AppVisibility.foreground = false
        val origin = NotificationOrigins.local().id
        val nm = ctx.getSystemService(NotificationManager::class.java)
        for (i in 1..2) GregalNotifications.workFinished(ctx, true, answer = "**Fet** $i",
            origin = origin, target = "wind:gregal", session = "company-gregal-s$i")
        val replies = nm.activeNotifications.filter { it.tag?.contains("wind:gregal") == true }
        assertEquals(2, replies.size)
        val sessions = replies.map {
            val intent = android.content.Intent(shadowOf(it.notification.contentIntent).savedIntent)
            NotificationNavigation.consume(intent)?.session
        }.toSet()
        assertEquals(setOf("company-gregal-s1", "company-gregal-s2"), sessions)
        NotificationNavigation.cancel(ctx, origin, "wind:gregal", "company-gregal-s1")
        assertEquals(setOf("company-gregal-s2"), nm.activeNotifications.mapNotNull {
            NotificationNavigation.consume(shadowOf(it.notification.contentIntent).savedIntent)?.session
        }.toSet())
    }

    @Test fun `el permis de Codi en segon pla obre la conversa que espera`() {
        val ctx = ApplicationProvider.getApplicationContext<Application>()
        shadowOf(ctx).grantPermissions(android.Manifest.permission.POST_NOTIFICATIONS)
        AppVisibility.foreground = false
        val origin = NotificationOrigins.local().id
        GregalNotifications.needsYou(ctx, origin, target = "code:conv-b")
        val nm = ctx.getSystemService(NotificationManager::class.java)
        val posted = nm.activeNotifications.single { it.tag == "gregal-needs:$origin" }
        assertEquals("code:conv-b", NotificationNavigation.consume(shadowOf(posted.notification.contentIntent).savedIntent)?.target)
        // Contestada (aquí o a l'escriptori): l'avís se'n va.
        GregalNotifications.needsYouDone(ctx, origin)
        assertFalse(nm.activeNotifications.any { it.tag == "gregal-needs:$origin" })
    }

    @Test fun `el torn de Codi acabat obre la conversa i aparella el servei pel target`() {
        val ctx = ApplicationProvider.getApplicationContext<Application>()
        shadowOf(ctx).grantPermissions(android.Manifest.permission.POST_NOTIFICATIONS)
        AppVisibility.foreground = false
        val origin = NotificationOrigins.local().id
        GregalNotifications.workFinished(ctx, hasAnswer = true, userText = "fes", answer = "Fet", origin = origin,
            openTarget = "code:conv-c")
        val nm = ctx.getSystemService(NotificationManager::class.java)
        val posted = nm.activeNotifications.single { it.tag?.contains("code:conv-c") == true }
        assertEquals("code:conv-c", NotificationNavigation.consume(shadowOf(posted.notification.contentIntent).savedIntent)?.target)
    }
}

/** «Sempre en aquest projecte» només quan el servidor el deixa recordar. */
class ApproveLogicTest {
    @Test fun `forcada o autonoma no es recorda`() {
        assertTrue(ApproveLogic.canRemember(null, forced = false))
        assertTrue(ApproveLogic.canRemember(true, forced = false))
        assertFalse(ApproveLogic.canRemember(false, forced = false))
        assertFalse(ApproveLogic.canRemember(true, forced = true))
    }
}
