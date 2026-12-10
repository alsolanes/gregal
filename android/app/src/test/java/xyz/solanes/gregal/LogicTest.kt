package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class SseParserTest {
    @Test
    fun eventComplet() {
        val (evs, rest) = SseParser.feed("event: token\ndata: {\"text\":\"hola\"}\n\n", "")
        assertEquals(1, evs.size)
        assertEquals("token", evs[0].name)
        assertEquals("{\"text\":\"hola\"}", evs[0].data)
        assertEquals("", rest)
    }

    @Test
    fun trosPartit() {
        val (e1, carry) = SseParser.feed("event: tok", "")
        assertTrue(e1.isEmpty())
        val (e2, rest) = SseParser.feed("en\ndata: x\n\n", carry)
        assertEquals(1, e2.size)
        assertEquals("token", e2[0].name)
        assertEquals("", rest)
    }

    @Test
    fun multiplesEvents() {
        val raw = "event: a\ndata: 1\n\nevent: b\ndata: 2\n\n"
        val (evs, _) = SseParser.feed(raw, "")
        assertEquals(listOf("a", "b"), evs.map { it.name })
    }
}

class BaseUrlTest {
    @Test
    fun normalitza() {
        assertEquals("http://192.168.1.84:8097", baseUrlOf("192.168.1.84", "8097"))
        assertEquals("http://192.168.1.84:8097", baseUrlOf("http://192.168.1.84/", "8097"))
        assertEquals("http://127.0.0.1:8097", baseUrlOf("", ""))
    }

    @Test
    fun dominiPublicVaPerHttpsSensePort() {
        assertEquals("https://vents.exemple.cat", baseUrlOf("https://vents.exemple.cat/", "8097"))
        assertEquals("https://vents.exemple.cat", baseUrlOf("vents.exemple.cat", ""))
        assertEquals("https://vents.exemple.cat:8443", baseUrlOf("vents.exemple.cat", "8443"))
        assertEquals("https://vents.exemple.cat:9000", baseUrlOf("https://vents.exemple.cat:9000", "8097"))
        assertEquals("http://casa.lan:8097", baseUrlOf("casa.lan", "8097"))
        assertEquals("http://pc.local:8097", baseUrlOf("pc.local", ""))
        assertEquals("http://10.0.2.2:8098", baseUrlOf("10.0.2.2", "8098"))
    }
}

class ProtocolV2Test {
    @Test
    fun requiresRunsAndEventsCapabilities() {
        assertTrue(ServiceHealth(status = "ok", capabilities = mapOf("runs" to true, "events" to true))
            .supportsV2RunsEvents())
        assertTrue(!ServiceHealth(status = "ok", capabilities = mapOf("events" to true))
            .supportsV2RunsEvents())
        assertTrue(!ServiceHealth(status = "ok", capabilities = mapOf("runs" to true))
            .supportsV2RunsEvents())
        assertTrue(!ServiceHealth(status = "offline", capabilities = mapOf("runs" to true, "events" to true))
            .supportsV2RunsEvents())
    }

    @Test
    fun durableEventCarriesRunAndCursorData() {
        val e = DurableEvent(id = 12, sessionId = "mobil", runId = 7, kind = "assistant", text = "fet")
        assertEquals(12L, e.id)
        assertEquals(7L, e.runId)
        assertEquals("fet", e.text)
    }

    @Test
    fun interactiveRequiresStructuredCapability() {
        val base = mapOf(
            "runs" to true, "events" to true, "durable_events" to true,
        )
        assertTrue(!ServiceHealth(status = "ok", capabilities = base).supportsV2Interactive())
        assertTrue(ServiceHealth(
            status = "ok", capabilities = base + ("interactive_events" to true),
        ).supportsV2Interactive())
    }
}

class MdTest {
    @Test
    fun negretaICodi() {
        val segs = splitMd("hola **món** i `codi`")
        assertEquals(
            listOf(Seg.Text("hola "), Seg.Bold("món"), Seg.Text(" i "), Seg.Code("codi")),
            segs,
        )
    }

    @Test
    fun blocAmbLlenguatge() {
        val segs = splitMd("abans\n```python\nprint(1)\n```\ndesprés")
        assertTrue(segs.any { it is Seg.Block && (it as Seg.Block).lang == "python" })
        assertTrue(segs.any { it is Seg.Text && it.t.contains("després") })
    }

    @Test
    fun enllacosIClicables() {
        val segs = splitMd("mira [la doc](https://example.com/a) si us plau")
        val link = segs.filterIsInstance<Seg.Link>().firstOrNull()
        assertTrue(link != null && link.label == "la doc" && link.url == "https://example.com/a")
        assertEquals("la doc", stripMdForTitle("[la doc](https://example.com/a)"))
        val img = splitMd("![logo](https://example.com/l.png)").filterIsInstance<Seg.Image>().firstOrNull()
        assertTrue(img != null && img.alt == "logo" && img.url == "https://example.com/l.png")
    }

    @Test
    fun taulesAgrupades() {
        val segs = splitMd("| A | B |\n|---|---|\n| 1 | 2 |\n| 3 | 4 |")
        val t = segs.filterIsInstance<Seg.Table>().firstOrNull()
        assertTrue(t != null)
        assertEquals(listOf("A", "B"), t!!.headers)
        assertEquals(listOf(listOf("1", "2"), listOf("3", "4")), t.rows)
        val rich = groupRich(segs)
        assertTrue(rich.any { it is Rich.Table })
    }

    @Test
    fun graficBarresParsejat() {
        val md = "mira\n```chart\n{\"type\":\"bar\",\"title\":\"Calçots\",\"labels\":[\"2024\",\"2025\"],\"series\":[{\"name\":\"Llevant\",\"values\":[3,5]}]}\n```\nfi"
        val segs = splitMd(md)
        val c = segs.filterIsInstance<Seg.Chart>().firstOrNull()
        assertTrue(c != null)
        assertEquals("bar", c!!.spec.type)
        assertEquals("Calçots", c.spec.title)
        assertEquals(listOf("2024", "2025"), c.spec.labels)
        assertEquals(5f, chartMax(c.spec))
        val rich = groupRich(segs)
        assertTrue(rich.any { it is Rich.Chart })
    }

    @Test
    fun graficInvalidEsCodi() {
        val segs = splitMd("```chart\nno és json\n```")
        assertTrue(segs.filterIsInstance<Seg.Chart>().isEmpty())
        assertTrue(segs.any { it is Seg.Block && (it as Seg.Block).lang == "chart" })
    }
}

class AgoTest {
    // Migdia local del 2026-09-13, calculat al mateix fus que ago().
    private val zone = java.time.ZoneId.systemDefault()
    private val ara = java.time.LocalDate.of(2026, 9, 13).atTime(12, 0)
        .atZone(java.time.ZoneId.systemDefault()).toInstant().toEpochMilli()

    @Test
    fun minutsIHoresIAhir() {
        assertEquals("fa 5 min", ago("13-09 11:55", ara))
        assertEquals("fa 2 h", ago("13-09 10:00", ara))
        assertEquals("ahir", ago("12-09 12:00", ara))
        assertEquals("ara mateix", ago("13-09 12:00", ara))
        assertEquals("5 min ago", ago("13-09 11:55", ara, "en"))
        assertEquals("Yesterday", dayLabel(
            java.time.LocalDate.of(2026, 9, 12).atStartOfDay()
                .atZone(zone).toInstant().toEpochMilli(), ara, "en",
        ))
    }

    @Test
    fun anticIRot() {
        assertEquals("01-09 08:00", ago("01-09 08:00", ara))
        assertEquals("nonsense", ago("nonsense", ara))
    }
}

class ToolTextTest {
    @Test
    fun englishTranslationsAndKeyParity() {
        assertTrue(appStringsOk())
        assertEquals("Run command", toolTitle("bash", "en"))
        assertEquals("Will read: main.go", toolSummary("read", """{"path":"main.go"}""", "en"))
        assertEquals("(no arguments)", prettyArgs("{}", "en"))
        assertEquals("for coding", roleLabel("code", "en"))
        assertEquals("Today", tr("en", "app.sess.today"))
        assertEquals("⚠️ Maximum 25 MB (this file is 30 MB)",
            tr("en", "app.off.fileTooLarge", 25, 30))
    }

    @Test
    fun argsNet() {
        val p = prettyArgs("""{"command":"git status","path":"x"}""")
        assertTrue(p.contains("command: git status") && p.contains("\n"))
        assertEquals("(sense arguments)", prettyArgs("{}"))
        assertEquals("(sense arguments)", prettyArgs("  "))
    }

    @Test
    fun caselles() {
        val segs = splitMd("- [ ] pendent\n- [x] fet\n- normal")
        val texts = segs.filterIsInstance<Seg.Text>().map { it.t }
        // Les caselles són elements propis (es poden marcar: RichCards.kt).
        val tasks = segs.filterIsInstance<Seg.Task>()
        assertEquals(listOf(false, true), tasks.map { it.done })
        assertEquals(1, segs.filterIsInstance<Seg.Item>().size)
        assertTrue(segs.none { it is Seg.Text && (it as Seg.Text).t.contains("[ ]") })
    }

    @Test
    fun fotoPendentNoEsVeu() {
        val segs = splitMd("Gaudí.\n\n![Sagrada Família](image: Sagrada Familia)\n\nVes-hi. ![Park](image: Park Gu")
        assertTrue(segs.none { it is Seg.Image })
        assertTrue(segs.none { it is Seg.Text && (it as Seg.Text).t.contains("image:") })
        assertTrue(segs.any { it is Seg.Text && (it as Seg.Text).t.contains("Ves-hi.") })
    }
}

class ChatRowsTest {
    private val zone = java.time.ZoneId.systemDefault()
    private val today = java.time.LocalDate.now()
    private fun ms(date: java.time.LocalDate, hour: Int, min: Int) =
        date.atTime(hour, min).atZone(zone).toInstant().toEpochMilli()

    @Test
    fun agrupacio() {
        val msgs = listOf(
            ChatMsg("user", "hola", at = ms(today, 9, 0)),
            ChatMsg("assistant", "ei", at = ms(today, 9, 1)),
            ChatMsg("user", "ahir deia", at = ms(today.minusDays(1), 20, 0)),
        )
        val rows = chatRows(msgs)
        assertTrue(rows[0] is UiRow.Day && (rows[0] as UiRow.Day).label == "Avui")
        assertTrue(rows[3] is UiRow.Day && (rows[3] as UiRow.Day).label == "Ahir")
        assertEquals(5, rows.size)
        val idx = rows.filterIsInstance<UiRow.Msg>().map { it.index }
        assertEquals(listOf(0, 1, 2), idx)
    }
}

class JobsTest {
    @Test
    fun etiquetes() {
        assertEquals("Cada dia 08:00", kindLabel("daily", "08:00", 0.0))
        assertEquals("Cada 6 h", kindLabel("interval", "", 6.0))
        assertEquals("Cada 1.5 h", kindLabel("interval", "", 1.5))
        assertEquals("Manual", kindLabel("manual", "", 0.0))
        assertEquals("Every day 08:00", kindLabel("daily", "08:00", 0.0, "en"))
        assertEquals("Every 6 h", kindLabel("interval", "", 6.0, "en"))
        assertEquals("24 h", fmtHours(24.0))
        assertEquals("1.5 h", fmtHours(1.5))
    }
}

class CheckpointsTest {
    @Test
    fun parsejaLlista() {
        val cps = parseCheckpoints("""[{"seq":1,"op":"write","path":"a.txt","at":"t"}]""")
        assertEquals(1, cps.size)
        assertEquals(CheckpointInfo(1, "write", "a.txt", "t"), cps[0])
    }
}

class OfficePayloadTest {
    @Test
    fun editSetCell() {
        val p = officeEditPayload("abc", "set_cell", "Dades", "B2", "42", "", "")
        assert(p["op"] == "set_cell" && p["cell"] == "B2" && p["value"] == "42" && p["id"] == "abc")
    }

    @Test
    fun editReplace() {
        val p = officeEditPayload("abc", "replace", "", "", "", "hola", "adeu")
        assert(p["find"] == "hola" && p["replace"] == "adeu" && p["op"] == "replace")
    }
}

class ProvidersTest {
    private val sample = """{"providers":[{"name":"zen","url":"https://x/v1","key":"(buida)","used_by":[]},{"name":"local","url":"http://127.0.0.1:8089/v1","key":"sí","used_by":["code/qwen"]}],"roles":{"chat":{"provider":"zen","model":"m"}}}"""

    @Test
    fun llistaIEstat() {
        val ps = parseProviders(sample)
        assert(ps.size == 2)
        assert(!ps[0].hasKey() && ps[0].name == "zen")
        assert(ps[1].hasKey() && ps[1].usedBy == "code/qwen")
    }

    @Test
    fun buitISoroll() {
        assert(parseProviders("{}").isEmpty())
        assert(parseProviders("").isEmpty())
    }
}

class OfficeNameTest {
    @Test
    fun extensionsSuportades() {
        assertTrue(isOfficeName("informe.docx"))
        assertTrue(isOfficeName("dades.XLSX"))
        assertTrue(isOfficeName("slides.pptx"))
        assert(!isOfficeName("foto.png"))
        assert(!isOfficeName("sense-extensio"))
        assertTrue(isOfficeName("contracte.PDF"))
        assert(!isOfficeName("doc.doc"))
    }
}

class PdfDocTest {
    @Test
    fun esPdfPelTipusOPelNom() {
        assertTrue(isPdfDoc("pdf", "x"))
        assertTrue(isPdfDoc("", "factura.Pdf"))
        assert(!isPdfDoc("docx", "informe.docx"))
    }

    @Test
    fun mencioDelDocumentAlCompositor() {
        assertEquals("@/tmp/a.pdf ", appendDocMention("", "/tmp/a.pdf"))
        assertEquals("resumeix @/tmp/a.pdf ", appendDocMention("resumeix  ", "/tmp/a.pdf"))
        assertEquals("@/tmp/a.pdf @/tmp/b.pdf ", appendDocMention("@/tmp/a.pdf ", "/tmp/b.pdf"))
        assertEquals("hola", appendDocMention("hola", "  "))
    }

    @Test
    fun enllacosDeDocumentsDeGregal() {
        assertTrue(isServerDocLink("/api/winds/doc?name=Pressupost+obra.pdf"))
        assertTrue(isServerDocLink("/api/office/download?id=ab12"))
        assert(!isServerDocLink("https://exemple.cat/a.pdf"))
        assert(!isServerDocLink("/api/file?path=a"))
        assertEquals("Pressupost obra.pdf", serverDocName("/api/winds/doc?name=Pressupost+obra.pdf"))
        assertEquals("informe.docx", serverDocName("/api/office/download?id=ab12", "informe.docx"))
    }

    @Test
    fun fitxersQueEnviaUnVent() {
        val key = "ab".repeat(12)
        val hosts = setOf("192.168.1.10", "gregal.exemple.cat")
        assertEquals("/f/$key/passos.apk", serverFilePath("http://192.168.1.10:8080/f/$key/passos.apk", hosts))
        assertEquals("/f/$key/passos.apk", serverFilePath("https://GREGAL.exemple.cat/f/$key/passos.apk", hosts))
        assertEquals("/f/$key/web.zip", serverFilePath("/f/$key/web.zip", emptySet()))
        assertEquals(null, serverFilePath("https://altra.web/f/$key/passos.apk", hosts))
        assertEquals(null, serverFilePath("http://192.168.1.10/f/curta/passos.apk", hosts))
        assertEquals(null, serverFilePath("http://192.168.1.10/f/$key/../x", hosts))
        assertEquals("passos app.apk", serverDocName("/f/$key/passos%20app.apk"))
    }
}

class TranscriptTextTest {
    @Test
    fun stringNormal() {
        assertEquals("hola", transcriptText("{\"role\":\"user\",\"content\":\"hola\"}"))
    }

    @Test
    fun escapats() {
        assertEquals("línia1\nlínia2 \u00e9",
            transcriptText("{\"content\":\"línia1\\nlínia2 \\u00e9\"}"))
    }

    @Test
    fun partsAmbImatge() {
        val m = "{\"role\":\"user\",\"content\":[{\"type\":\"text\",\"text\":\"mira \"}," +
            "{\"type\":\"image_url\",\"image_url\":{\"url\":\"data:x\"}}]}"
        assertEquals("mira 🖼️", transcriptText(m))
    }
}

class ConvsTest {
    @Test
    fun grupsPerData() {
        val now = 1_786_000_000_000L
        val iso = java.time.Instant.ofEpochMilli(now).toString()
        assertEquals("today", convGroup(iso, now))
        assertEquals("yesterday", convGroup(java.time.Instant.ofEpochMilli(now - 86400000L).toString(), now))
        assertEquals("week", convGroup(java.time.Instant.ofEpochMilli(now - 3 * 86400000L).toString(), now))
        assertEquals("month", convGroup(java.time.Instant.ofEpochMilli(now - 10 * 86400000L).toString(), now))
        assertEquals("older", convGroup(java.time.Instant.ofEpochMilli(now - 60 * 86400000L).toString(), now))
        assertEquals("older", convGroup("no-data", now))
        assertEquals("Avui", convGroupLabel("today", "ca"))
        assertEquals("Today", convGroupLabel("today", "en"))
    }

    @Test
    fun nodesDeGraf() {
        val n = FlowNode("p1", "agent", "", "Fes tests", "", "")
        assertEquals("p1", n.label())
        assertEquals("Fes tests", n.detail())
        assertEquals("ls", FlowNode("p2", "tool", "Llista", "", "ls", "").detail())
    }
}
