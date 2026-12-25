package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.rules.TemporaryFolder
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.net.ConnectException
import java.net.SocketTimeoutException

@RunWith(RobolectricTestRunner::class)
class VentsOfflineTest {
    @Test fun anErrorReportedByTheServerNeverProvesNonDelivery() {
        assertFalse(neverSent(ApiException("failed to connect to the provider")))
        assertFalse(neverSent(StreamLost(ConnectException("ECONNREFUSED"))))
        assertFalse(neverSent(ApiException("HTTP 502: failed to connect")))
        assertTrue(neverSent(ConnectException("ECONNREFUSED")))
    }

    @Test fun offlineMessagesAndPagesKeepTheirOriginalSession() {
        val one = OutboxItem("xaloc", "first", 20, "company-xaloc-s1")
        val two = one.copy(text = "second", session = "company-xaloc-s2")
        val queue = OfflineLogic.decodeOutbox(OfflineLogic.encodeOutbox(OfflineLogic.enqueue(listOf(one), two)))
        assertEquals(listOf(one, two), queue)
        assertEquals(listOf("second"), OfflineLogic.withQueued(emptyList(), queue, two.wind, two.session).map { it.text })
        val page = OfflineLogic.decodePage(OfflineLogic.encodeChat(listOf(msg("pet", "done")), two.session))
        assertEquals(two.session, page?.first)
        assertEquals("done", page?.second?.single()?.text)
        assertEquals("", OfflineLogic.decodePage("""[{"from":"pet","text":"old"}]""")?.first)
        val legacy = OfflineLogic.decodeOutbox("""[{"wind":"xaloc","text":"old","ts":20}]""")
        assertEquals("", legacy.single().session)
        assertTrue(OfflineLogic.withQueued(emptyList(), legacy, one.wind, two.session).isEmpty())
    }

    @Test fun oneFailedCallDoesNotMeanOffline() {
        val now = 1_000_000L
        // El servidor respon: l'error era d'un moment i no es passa a la còpia del mòbil.
        assertTrue(OfflineLogic.staysOnline(true, listOf(now), now))
        // No respon: ara sí.
        assertFalse(OfflineLogic.staysOnline(false, listOf(now), now))
        // Respon però les crides fallen una vegada i una altra: no s'insisteix a cegues.
        assertFalse(OfflineLogic.staysOnline(true, listOf(now - 30_000, now - 20_000, now - 10_000, now), now))
        // Les alarmes velles no compten.
        assertTrue(OfflineLogic.staysOnline(true, listOf(now - 300_000, now - 200_000, now - 100_000, now), now))
    }

    @get:Rule val tmp = TemporaryFolder()

    private fun msg(from: String, text: String, ts: Long = 0L, kind: String = "", streaming: Boolean = false) =
        GregalViewModel.PetMsg(from, text, ts = ts, kind = kind, streaming = streaming)

    @Test fun laCopiaDelXatGuardaElsUltimsSenseLesBombollesEnDirecte() {
        val msgs = (1..80).map { msg(if (it % 2 == 0) "pet" else "user", "m$it", ts = it.toLong()) } +
            msg("pet", "a mig escriure", streaming = true) + msg("user", "a la cua", 99, kind = "queued")
        val got = OfflineLogic.decodeChat(OfflineLogic.encodeChat(msgs))!!
        assertEquals(OfflineLogic.CHAT_KEEP, got.size)
        assertEquals("m80", got.last().text)
        assertTrue(got.none { it.streaming || it.kind == "queued" })
        assertNull(OfflineLogic.decodeChat("no és json"))
    }

    @Test fun elPopupDeTornadaNomesSurtSiLEpisodiHaDuratDeDebo() {
        // Un tall de dos segons no és cap notícia.
        assertFalse(OfflineLogic.announceBack(waiting = 0, awayMs = 2_000))
        assertFalse(OfflineLogic.announceBack(waiting = 0, awayMs = OfflineLogic.QUIET_MS - 1))
        assertTrue(OfflineLogic.announceBack(waiting = 0, awayMs = OfflineLogic.QUIET_MS))
        // Amb missatges que surten ara, es diu sempre: has de saber que s'envien.
        assertTrue(OfflineLogic.announceBack(waiting = 2, awayMs = 0))
    }

    private val carta = DocRef("w1", "Carta", "doc", "mine")
    private fun card() = GregalViewModel.PetMsg("pet", "Carta", kind = "doc", doc = carta)

    @Test fun laCopiaDelXatGuardaLaTargetaDelDocument() {
        val got = OfflineLogic.decodeChat(OfflineLogic.encodeChat(listOf(msg("user", "Escriu-la"), card())))!!
        assertEquals(carta, got[1].doc)
    }

    @Test fun lHistorialDelServidorConservaLesTargetesDarrereDelSeuMissatge() {
        val before = listOf(msg("user", "Escriu-la"), card(), msg("pet", "Feta"))
        val server = listOf(msg("user", "Escriu-la"), msg("pet", "Feta"), msg("user", "Gràcies"))
        assertEquals(listOf("Escriu-la", "Carta", "Feta", "Gràcies"), OfflineLogic.withDocCards(before, server).map { it.text })
        // Si el missatge d'abans de la targeta ja no hi és (una altra sessió), la targeta no s'hi cola.
        assertEquals(listOf("Una altra"), OfflineLogic.withDocCards(before, listOf(msg("user", "Una altra"))).map { it.text })
        // Una targeta que ja hi és no es repeteix.
        assertEquals(1, OfflineLogic.withDocCards(before, before).count { it.kind == "doc" })
    }

    @Test fun laCuaVaEnOrdreIUnPerVent() {
        var q = emptyList<OutboxItem>()
        q = OfflineLogic.enqueue(q, OutboxItem("xaloc", "segon", 20))
        q = OfflineLogic.enqueue(q, OutboxItem("xaloc", "primer", 10))
        q = OfflineLogic.enqueue(q, OutboxItem("marinada", "hola", 15))
        // Un reintent amb la mateixa hora torna al seu lloc, no es duplica.
        q = OfflineLogic.enqueue(q, OutboxItem("xaloc", "primer", 10))
        assertEquals(listOf("primer", "hola", "segon"), q.map { it.text })
        assertEquals(q, OfflineLogic.decodeOutbox(OfflineLogic.encodeOutbox(q)))
        val next = OfflineLogic.nextToSend(q, busy = emptySet())
        assertEquals(setOf("primer", "hola"), next.map { it.text }.toSet())
        assertEquals(listOf("hola"), OfflineLogic.nextToSend(q, busy = setOf("xaloc")).map { it.text })
    }

    @Test fun elXatMostraElQueEsperaAlFinal() {
        val hist = listOf(msg("user", "hola", 1), msg("pet", "ei", 2), msg("user", "vell", 3, kind = "queued"))
        val q = listOf(OutboxItem("xaloc", "nou", 50), OutboxItem("altre", "no", 40))
        val got = OfflineLogic.withQueued(hist, q, "xaloc")
        assertEquals(listOf("hola", "ei", "nou"), got.map { it.text })
        assertEquals("queued", got.last().kind)
    }

    @Test fun recordatorisSenseServidorSonenUnCop() {
        val now = 1_000_000_000L
        val list = listOf(
            MirroredReminder("remind-xaloc-1", "xaloc", "Xaloc", now - 60_000, "Truca al dentista"),
            MirroredReminder("remind-xaloc-2", "xaloc", "Xaloc", now + 60_000, "Encara no"),
            MirroredReminder("remind-xaloc-0", "xaloc", "Xaloc", now - OfflineLogic.STALE_MS - 1, "Massa vell"),
        )
        val due = OfflineLogic.dueOffline(list, emptyMap(), now)
        assertEquals(listOf("remind-xaloc-1"), due.map { it.id })
        val shown = mapOf("remind-xaloc-1" to now)
        assertTrue(OfflineLogic.dueOffline(list, shown, now).isEmpty())
        // Quan el servidor torna i el dispara, la seva veu no torna a sonar.
        val noves = listOf(
            WindNovetat(1, "xaloc", "Xaloc", "remind", "Truca al dentista", "remind-xaloc-1"),
            WindNovetat(2, "xaloc", "Xaloc", "heartbeat", "Ei!"),
        )
        assertEquals(listOf("Ei!"), OfflineLogic.notYetShown(noves, shown).map { it.text })
        assertEquals(listOf("remind-xaloc-2"), OfflineLogic.pruneOnline(list, now).map { it.id })
        assertEquals(shown, OfflineLogic.decodeShown(OfflineLogic.encodeShown(shown)))
        assertTrue(OfflineLogic.pruneShown(shown, now + OfflineLogic.SHOWN_KEEP_MS + 1).isEmpty())
    }

    @Test fun laLlistaDelServidorSubstitueixIUnTornAfegeix() {
        val a = MirroredReminder("a", "xaloc", "Xaloc", 10, "a")
        val b = MirroredReminder("b", "marinada", "Marinada", 20, "b")
        val c = MirroredReminder("c", "xaloc", "Xaloc", 30, "c")
        assertEquals(listOf("c"), OfflineLogic.mergeReminders(listOf(a, b), listOf(c), "").map { it.id })
        assertEquals(listOf("b", "c"), OfflineLogic.mergeReminders(listOf(a, b), listOf(c), "xaloc").map { it.id })
        assertEquals(listOf("a", "b", "c"), OfflineLogic.mergeReminders(listOf(a, b), listOf(c), null).map { it.id })
        assertEquals(OfflineLogic.decodeReminders(OfflineLogic.encodeReminders(listOf(a, b))), listOf(a, b))
    }

    @Test fun nomesElsAvisosDunSolTretEsVigilen() {
        fun item(id: String, kind: String, repeat: String, next: String, enabled: Boolean = true) = WindAutomation(
            id = id, kind = kind, wind = "xaloc", windName = "Xaloc", windColor = "", windStyle = "pso",
            title = "t-$id", detail = "", repeat = repeat, time = "", intervalH = 0.0,
            enabled = enabled, nextAt = next, lastStatus = "", canPause = false,
        )
        val got = OfflineLogic.remindersOf(listOf(
            item("r", "reminder", "once", "2026-11-07T09:00:00+01:00"),
            item("f", "followup", "once", "2026-11-08T21:30:00+01:00"),
            item("d", "routine", "daily", "2026-11-07T08:00:00+01:00"),
            item("p", "reminder", "once", "2026-11-07T09:00:00+01:00", enabled = false),
            item("x", "reminder", "once", ""),
        ))
        assertEquals(listOf("r", "f"), got.map { it.id })
        assertEquals("t-r", got[0].text)
    }

    @Test fun nomesEsCuaSiElServidorNoHaRebutRes() {
        assertTrue(isUnreachable(ConnectException("Failed to connect to /10.0.2.2:8240")))
        assertTrue(isUnreachable(RuntimeException("wrap", ConnectException("refused"))))
        assertTrue(isUnreachable(SocketTimeoutException("failed to connect to host (port 8240) after 15000ms")))
        assertTrue(isUnreachable(ApiException("HTTP 502: bad gateway")))
        // Un torn que ja corria i s'ha tallat per temps de lectura: el servidor el té.
        assertFalse(isUnreachable(SocketTimeoutException("Read timed out")))
        assertFalse(isUnreachable(ApiException("HTTP 500: model error")))
        assertFalse(isUnreachable(ApiException("HTTP 401: server requires a valid token")))
    }

    @Test fun laCopiaEsPerServidor() {
        val a = VentsOfflineStore(tmp.newFolder("a"))
        val b = VentsOfflineStore(tmp.newFolder("b"))
        a.saveWinds("""{"winds":[{"id":"xaloc","name":"Xaloc"}]}""")
        a.saveChat("xaloc", listOf(msg("user", "hola", 1), msg("pet", "ei", 2)))
        a.saveOutbox(listOf(OutboxItem("xaloc", "després", 3)))
        assertEquals("xaloc", Wind.parse(a.windsRaw()!!).single().id)
        assertEquals(listOf("hola", "ei"), a.chat("xaloc")!!.map { it.text })
        assertEquals(1, a.outbox().size)
        assertTrue(a.savedAt() > 0)
        assertNull(b.windsRaw())
        assertNull(b.chat("xaloc"))
        assertTrue(b.outbox().isEmpty())
    }

    @Test fun ambMoltsRecordatorisEsVigilenElsMesPropers() {
        val now = 1_000_000L
        val times = (1..60).map { now + it * 60_000L }.reversed() + listOf(now - 3_600_000L)
        val keep = WindWatchLogic.keepDue(times, now)
        assertEquals(32, keep.size)
        assertEquals(now + 60_000L, keep.first())
        assertTrue(keep.none { it < now })
    }

    @Test fun unTornFallitDiuElMotiuQuanEsConegut() {
        assertTrue(turnFailureText("ca", "provider [url] HTTP 401: You didn't provide an API key").contains("clau d'API"))
        assertTrue(turnFailureText("ca", "provider [url] HTTP 402: limit is used up").contains("tria'n un altre"))
        assertTrue(turnFailureText("en", "HTTP 429 rate limit").contains("limiting"))
        assertEquals("", turnFailureText("ca", "context deadline exceeded"))
        // 409: el motiu del servidor i que el missatge no ha sortit, no «torn interromput».
        assertEquals("La colla ja està treballant en aquest fil; espera que acabi o atura-la. El teu missatge no s'ha enviat: torna'l a enviar quan acabi.",
            turnFailureText("ca", "HTTP 409: La colla ja està treballant en aquest fil; espera que acabi o atura-la."))
        assertTrue(turnFailureText("en", "HTTP 409: ").startsWith("This conversation is already working."))
    }

    @Test fun lExcepcioDeXarxaCruaNoEsMostraTalQual() {
        assertTrue(rawNetworkError("Error: failed to connect to /10.0.2.2 (port 18097) from /10.0.2.16 (port 56522) after 15000ms"))
        assertTrue(rawNetworkError("Unable to resolve host \"gregal.example\": No address associated with hostname"))
        assertTrue(rawNetworkError("java.net.ConnectException: Connection refused"))
        assertTrue(rawNetworkError("Error: timeout"))
        assertFalse(rawNetworkError("No s'ha pogut desar el vent: el nom ja existeix"))
        assertFalse(rawNetworkError("HTTP 404: not found"))
        // El servidor ha contestat (només ha caigut el model): no és «no arribo al servidor».
        assertFalse(rawNetworkError("HTTP 500: dial tcp 127.0.0.1:11434: connect: connection refused"))
        assertFalse(rawNetworkError("No s'ha pogut carregar: HTTP 502: Post \"http://127.0.0.1:8080/v1\": read: connection reset by peer"))
        assertFalse(rawNetworkError("HTTP 504: gateway timeout"))
    }

    @Test fun nomesUnHttp401EsLaClauRebutjada() {
        assertTrue(isUnauthorized("HTTP 401: server requires a valid token"))
        // El port 8401 d'un servidor que no respon no és cap 401.
        assertFalse(isUnauthorized("Failed to connect to /192.168.1.42:8401"))
        assertFalse(isUnauthorized("failed to connect to /10.0.2.2 (port 8401) from /10.0.2.16 (port 40112) after 15000ms"))
        assertFalse(isUnauthorized("HTTP 500: provider returned HTTP 401: invalid api key"))
        assertFalse(isUnauthorized(null))
    }

    @Test fun elMissatgeNomesTornaAlCampSiNoHaSortitDelMobil() {
        assertTrue(neverSent(ConnectException("Failed to connect to /10.0.2.2:8240")))
        assertTrue(neverSent(RuntimeException("wrap", ConnectException("refused"))))
        assertTrue(neverSent(java.net.UnknownHostException("Unable to resolve host \"casa.example.net\"")))
        assertTrue(neverSent(SocketTimeoutException("failed to connect to host (port 8240) after 15000ms")))
        // Després d'enviar: el servidor pot haver acceptat el torn.
        assertFalse(neverSent(java.io.EOFException()))
        assertFalse(neverSent(java.io.IOException("unexpected end of stream on http://10.0.2.2:8240/...")))
        assertFalse(neverSent(java.net.SocketException("Connection reset")))
        assertFalse(neverSent(SocketTimeoutException("Read timed out")))
        assertFalse(neverSent(ApiException("HTTP 502: bad gateway")))
        assertFalse(neverSent(ApiException("HTTP 500: dial tcp: failed to connect: ECONNREFUSED")))
        assertFalse(neverSent(null))
    }

    @Test
    fun aTurnCutByTheNetworkIsSentAgainWithItsKeyAtMostThreeTimes() {
        // Una connexió reaprofitada que el túnel ja havia tancat: el servidor és viu.
        val cut = java.io.IOException("unexpected end of stream on https://casa.example.net/...")
        assertTrue(retrySubmit(cut, 1))
        assertTrue(retrySubmit(java.net.SocketException("Connection reset"), 2))
        assertTrue(retrySubmit(ConnectException("Failed to connect"), 1))
        assertFalse(retrySubmit(cut, 3))
        // Una resposta del servidor no és un tall: no es repeteix.
        assertFalse(retrySubmit(ApiException("HTTP 400: bad mode"), 1))
        assertFalse(retrySubmit(ApiException("HTTP 500: boom"), 1))
    }

    @Test fun elMotiuDelServidorSurtSenseElJson() {
        assertEquals("No s'ha pogut obrir: there is no document",
            serverReasonText("No s'ha pogut obrir: HTTP 404: {\"error\":\"there is no document\"}"))
        assertEquals("HTTP 500: boom", serverReasonText("HTTP 500: boom"))
    }

    @Test fun unTornQueElServidorRebutjaDiuPerQue() {
        val t = turnFailureText("ca", "HTTP 400: model: provider desconegut")
        assertTrue(t, t.contains("provider desconegut"))
        // Sense resposta del servidor (xarxa): el text genèric.
        assertEquals("", turnFailureText("ca", "stream closed"))
    }
}
