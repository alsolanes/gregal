package xyz.solanes.gregal

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

/** Torn que ha perdut el flux (has sortit de l'app): quan hi ha la resposta al fil del servidor. */
class DetachedTurnTest {
    private fun u(t: String) = GregalViewModel.PetMsg("user", t)
    private fun p(t: String, id: String = "") = GregalViewModel.PetMsg("pet", t, id = id)

    @Test fun losingTheStreamDuringAHandoffDoesNotAnnounceCompletion() {
        val known = listOf(u("fes-ho"))
        val waiting = known + p("Continua en segon pla", "m2").copy(kind = "pending")
        val result = DetachedTurn.result(waiting, known, "fes-ho")!!
        assertFalse(result.failed || result.answered)
        assertFalse(DetachedTurn.answered(waiting, known, "fes-ho"))
        val consultation = waiting + p("Opinió", "m3").copy(kind = "consult")
        assertFalse(DetachedTurn.answered(consultation, waiting, ""))
        assertTrue(DetachedTurn.answered(consultation + p("Fet", "m4"), waiting, ""))
    }

    @Test fun progressAndMemoryCannotFinishTheTurn() {
        val known = listOf(u("fes-ho"))
        for (m in listOf(p("encara", "m2").copy(kind = "progress"), p("après").copy(kind = "memory"),
            p("document").copy(kind = "doc"), p("escrivint").copy(streaming = true), p("avís", "id").copy(relatedRunId = 12L))) {
            assertTrue(DetachedTurn.result(known + m, known, "fes-ho") == null)
        }
        val failed = known + p("no ha anat bé", "error1").copy(kind = "error") + p("memòria").copy(kind = "memory")
        val result = DetachedTurn.result(failed, known, "fes-ho")!!
        assertTrue(result.failed && result.message.id == "error1")
        assertFalse(DetachedTurn.answered(failed, known, "fes-ho"))
    }

    @Test fun firstPageAndRepeatedTextDoNotConfuseContinue() {
        val last = p("igual", "m1")
        val older = listOf(u("antic"), p("antic", "m0"))
        val known = listOf(u("explica"), last)
        assertFalse(DetachedTurn.answered(older + known, known, ""))
        assertTrue(DetachedTurn.answered(older + known + p("igual", "m2"), known, ""))
        assertFalse(DetachedTurn.answered(older + known, listOf(u("explica"), p("igual")), ""))
    }

    @Test fun detachedRequestsAreNeverQueuedAsUnsent() {
        val eof = java.io.EOFException("unexpected end of stream")
        assertTrue(isUnreachable(eof))
        assertFalse(isUnreachable(StreamLost(eof)))
        assertFalse(retrySubmit(StreamLost(java.net.ConnectException("connection reset")), 0))
        assertTrue(DetachedTurn.delayMs(0, 0) < DetachedTurn.delayMs(30, 0))
        assertTrue(DetachedTurn.delayMs(0, 0) < DetachedTurn.delayMs(0, 4))
    }

    @Test fun streamedWindReplyUsesItsOwnIdAndDoesNotAnnounceAWaitingTurnAsFinished() {
        val api = GregalApi("http://127.0.0.1", "test")
        fun done(json: String) = (api.parseWindStreamEvent("done", json) as GregalApi.WindStreamEvent.DoneWind).reply
        val old = """{"reply":"fet","history":[{"from":"pet","text":"fet","id":"m1"},{"from":"pet","text":"fet","id":"m2"}]}"""
        assertTrue(done(old).messageId == "m2")
        assertTrue(done(old.replace("m2\"", "m2\",\"kind\":\"progress\"")).messageId.isEmpty())
        val live = done("""{"messageId":"m3","reply":"fet"}""")
        assertTrue(live.messageId == "m3" && !live.pending)
        val waiting = done("""{"reply":"esperant","waiting":{"messageId":"wait1"}}""")
        assertTrue(waiting.pending && waiting.messageId == "wait1")
        assertTrue(done("""{"reply":"treballant","background":{"id":"enc-1"}}""").pending)
    }

    @Test fun shortRepliesCanRepeatWhenTheOldLocalCopyHadNoId() {
        val old = listOf(u("primera"), p("fet"))
        val known = old + u("segona")
        assertTrue(DetachedTurn.answered(known + p("fet", "m2"), known, "segona"))
        val repeated = old + u("primera")
        assertFalse(DetachedTurn.answered(old, repeated, "primera"))
        assertTrue(DetachedTurn.answered(repeated + p("fet", "m2"), repeated, "primera"))
    }

    @Test fun laRespostaNovaDespresDelMissatge() {
        val known = listOf(u("hola"), p("bon dia", "m1"), u("quin temps fa?"))
        assertFalse("encara no ha respost", DetachedTurn.answered(listOf(u("hola"), p("bon dia", "m1")), known, "quin temps fa?"))
        assertTrue(DetachedTurn.answered(listOf(u("hola"), p("bon dia", "m1"), u("quin temps fa?"), p("Sol, 18 °C", "m2")), known, "quin temps fa?"))
    }

    @Test fun elMateixTextDuesVegadesNoEnganya() {
        val known = listOf(u("i ara?"), p("primera", "m1"), u("i ara?"))
        // Al servidor només hi ha la primera vegada: la resposta vella no compta.
        assertFalse(DetachedTurn.answered(listOf(u("i ara?"), p("primera", "m1")), known, "i ara?"))
    }

    @Test fun continuaAllargaElMateixMissatge() {
        val known = listOf(u("explica-ho"), p("Primer punt", "m1"))
        assertFalse(DetachedTurn.answered(listOf(u("explica-ho"), p("Primer punt", "m1")), known, ""))
        assertTrue(DetachedTurn.answered(listOf(u("explica-ho"), p("Primer punt. I el segon.", "m1")), known, ""))
    }
}
