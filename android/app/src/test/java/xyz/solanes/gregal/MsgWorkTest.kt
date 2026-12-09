package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

/** La feina que el servidor desa amb una resposta (winds_work.go): «Ha treballat 12s · 3 passos». */
class MsgWorkTest {
    private fun decode(json: String) = GregalJson.decodeFromString(HistoryDto.serializer(), json).history.map { it.toPetMsg() }

    @Test fun `la resposta porta la feina i un missatge sense eines no`() {
        val msgs = decode("""{"history":[
            {"from":"user","text":"Fes-ho"},
            {"from":"pet","text":"Fet","work":{"ms":12400,"total":3,"steps":[
                {"tool":"bash","args":"{\"command\":\"ls\"}","result":"a.txt"},
                {"tool":"write","args":"{\"path\":\"a.txt\"}","result":"ERROR: exists","failed":true},
                {"tool":"read","args":"{\"path\":\"a.txt\"}","result":"x"}]}},
            {"from":"pet","text":"Hola","work":{"ms":0,"total":0}}]}""")
        assertNull(msgs[0].work)
        val w = msgs[1].work!!
        assertEquals(12400L, w.ms)
        assertEquals(3, w.total)
        assertEquals(listOf("bash", "write", "read"), w.steps.map { it.tool })
        assertEquals(true, w.steps[1].failed)
        assertNull("sense eines no hi ha feina", msgs[2].work)
    }

    @Test fun `la feina es veu com un rastre acabat`() {
        val t = TurnTraceLogic.fromWork("k", MsgWork(500, 2, listOf(MsgWorkStep("bash", "{\"command\":\"ls\"}", "a.txt"), MsgWorkStep("edit", failed = true))))
        assertEquals(2, t.steps)
        assertNull("no hi ha res en marxa", t.running)
        assertEquals(listOf(StepState.Ok, StepState.Failed), t.items.map { it.state })
        assertEquals("a.txt", t.items[0].text)
        assertEquals(TurnTraceLogic.fromWork("k", MsgWork(0, 0)).id, t.id)
    }

    @Test fun `quant ha treballat, com a la web`() {
        assertEquals("Ha treballat 12s · 3 passos", TurnTraceLogic.workedLabel("ca", 12400, 3))
        assertEquals("Worked for 1m 05s · 1 step", TurnTraceLogic.workedLabel("en", 65000, 1))
        assertEquals("Ha treballat · 2 passos", TurnTraceLogic.workedLabel("ca", 400, 2))
        assertEquals("1h 02m", TurnTraceLogic.elapsed(3_720_000))
    }
}
