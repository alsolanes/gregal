package xyz.solanes.gregal

import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class WindTurnTransportTest {
    @Test fun languageTravelsWithTheTurnAndFallback() {
        GregalTestServer(status = { path, _ -> if ("/stream" in path) 404 else 200 }) { _, _ ->
            """{"reply":"Fet"}"""
        }.use { server ->
            server.conn().api("ca").windChatStream("gregal", "Sí") {}
            assertEquals("ca", server.replyLanguage)
            server.conn().api("en").windChatStream("gregal", "OK") {}
            assertEquals("en", server.replyLanguage)
        }
    }

    @Test fun lostStreamRecoversFromTheSameThreadWithoutRepeatingThePost() {
        val prompt = "No cal, mira quan juga el Barça"
        val sent = GregalViewModel.PetMsg("user", prompt)
        val waiting = listOf(sent, GregalViewModel.PetMsg("pet", "Buscant", kind = "progress"))
        assertEquals(sent, DetachedTurn.unanswered(waiting))
        assertNull(DetachedTurn.unanswered(listOf(sent.copy(kind = "queued"))))
        assertNull(DetachedTurn.unanswered(waiting + sent.copy(from = "pet", kind = "error")))
        var reads = 0
        GregalTestServer { path, _ ->
            when {
                "/stream" in path -> ""
                ++reads == 1 -> """{"session":"one","busy":false,"inflight":true,"history":[]}"""
                else -> """{"session":"one","history":[{"from":"user","text":"$prompt"},{"from":"pet","text":"Resposta","id":"r"}]}"""
            }
        }.use { server ->
            val api = server.conn().api()
            assertTrue(runCatching { api.windChatStream("gregal", prompt, session = "one") {} }.exceptionOrNull() is StreamLost)
            assertTrue(api.windTurnState("gregal", "one").second)
            val (hist, busy) = api.windTurnState("gregal", "one")
            assertFalse(busy)
            assertEquals("r", DetachedTurn.result(hist, waiting, prompt)?.message?.id)
            assertNull(DetachedTurn.unanswered(hist))
            assertEquals(1, server.requests.count { "/stream" in it.first })
            assertTrue(server.requests.all { "session=one" in it.first })
        }
    }

    @Test fun onlyExplicitRedirectionInterruptsTheCurrentProposal() {
        GregalTestServer { _, _ -> """{"ok":true}""" }.use { server ->
            val api = server.conn().api()
            assertTrue(api.steerTurn("xaloc", text = "more", session = "one"))
            assertTrue(api.steerTurn("xaloc", text = "instead", session = "one", interrupt = true))
            assertFalse(org.json.JSONObject(server.requests.first().second).optBoolean("interrupt"))
            assertTrue(org.json.JSONObject(server.requests.last().second).getBoolean("interrupt"))
            assertTrue(server.requests.all { it.first.contains("session=one") })
        }
    }

    @Test fun recoveryReadsOnePageAndRejectsADifferentThread() {
        GregalTestServer { _, _ ->
            """{"session":"one","start":101,"busy":true,"history":[{"from":"pet","text":"old","id":"m102"}]}"""
        }.use { server ->
            val api = server.conn().api()
            val (items, busy) = api.windTurnState("xaloc", "one")
            assertTrue(busy)
            assertEquals(101, items.single().pageStart)
            assertTrue(server.requests.single().first.contains("limit=$ChatPageSize"))
            assertTrue(runCatching { api.windTurnState("xaloc", "other") }.exceptionOrNull() is java.io.IOException)
        }
    }

    @Test fun approvalSendsTheVersionShownOnTheCard() {
        GregalTestServer { _, _ -> """{"ok":true}""" }.use { server ->
            val api = server.conn().api()
            val event = api.parseWindStreamEvent("approve_request", """{"key":"wa-1","revision":4,"type":"approve","name":"connector"}""")
            val ask = (event as GregalApi.WindStreamEvent.Ask).ask
            assertEquals(4, ask.revision)
            api.answerWindAsk(ask.key, approve = true, revision = ask.revision)
            assertEquals(4, org.json.JSONObject(server.requests.single().second).getInt("revision"))
        }
    }

    @Test fun connectionLostBeforeHeadersIsNotReplayed() {
        GregalTestServer { _, _ -> "" }.use { server ->
            server.dropAfterBody = true
            val api = server.conn().api()
            val error = runCatching { api.windChatStream("xaloc", "fes-ho") {} }.exceptionOrNull()
            assertTrue(error.toString(), error is StreamLost)
            assertFalse(retrySubmit(error, 0))
            assertEquals(1, server.requests.size)
            assertTrue(server.requests.single().second.contains("fes-ho"))
        }
    }

    @Test fun transientGatewayResponseIsNotASecondSubmission() {
        for (code in listOf(408, 502, 503, 504)) {
            GregalTestServer(status = { _, _ -> code }) { _, _ -> "" }.use { server ->
                server.retryImmediately = true
                val error = runCatching { server.conn().api().windChatStream("xaloc", "fes-ho") {} }.exceptionOrNull()
                assertTrue(error.toString(), error is StreamLost)
                assertFalse(isUnreachable(error))
                assertEquals(1, server.requests.size)
            }
        }
    }

    @Test fun thinkingAndThreadSurviveStreamFallback() {
        GregalTestServer(status = { path, _ -> if ("/stream" in path) 404 else 200 }) { _, _ ->
            """{"reply":"fet"}"""
        }.use { server ->
            val api = server.conn().api()
            api.windChatStream("gregal", "hola", session = "fil3", think = "low") {}
            assertEquals(2, server.requests.size)
            assertTrue(server.requests.all { "think=low&session=fil3" in it.first })
            api.windChatStream("gregal", "hola", session = "fil4") {}
            assertTrue(server.requests.takeLast(2).all { "think=" !in it.first })
        }
    }

    @Test fun onlyAnUnsupportedStreamUsesClassicChatWithTheSameThreadAndRequest() {
        GregalTestServer(status = { path, _ -> if ("/stream" in path) 404 else 200 }) { _, _ ->
            """{"reply":"fet","messageId":"m3"}"""
        }.use { server ->
            val answer = server.conn().api().windChatStream("xaloc", "fes-ho", session = "fil3") {}
            assertEquals("m3", answer.messageId)
            assertEquals(2, server.requests.size)
            assertEquals(server.requests.first().second, server.requests.last().second)
            assertTrue(server.requests.all { "session=fil3" in it.first })
        }
    }

    @Test fun sameMessageCannotAnnounceAgainViaDetachedClient() {
        val context = org.robolectric.RuntimeEnvironment.getApplication()
        val origin = "fixture"
        NoticeLedger.save(context, origin, emptyMap())
        assertTrue(NoticeLedger.claimMessage(context, origin, "m1"))
        assertFalse(NoticeLedger.claimMessage(context, origin, "m1"))
        assertTrue(NoticeLedger.claimMessage(context, origin, "m2"))
        assertTrue(NoticeLedger.claimMessage(context, "different", "m1"))
    }
}
