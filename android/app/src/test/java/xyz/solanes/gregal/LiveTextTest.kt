package xyz.solanes.gregal

import org.junit.Assert.*
import org.junit.Test

/** El text en directe i els blocs estables: el que fa que el xat no es
 *  repinti sencer a cada tros que arriba del servidor. */
class LiveTextTest {
    @Test fun cachedLinesMatchFreshParsingAtEveryCut() {
        val parser = LiveBlocksMemo()
        for (src in listOf(
            "Hola **Ona**\n\n- primer\n- segon\n\n# Títol\nText",
            "Canvi\n\n1. A\n2. B\n[lloc](https://example.org)",
            "Taula\n| Dia | Valor |\n|---|---|\n| dl | 3 |",
            "Exemple\n```kotlin\nval a = 1\n```\nFi", "\n\n👋\n\nAdeu"
        )) {
            for (end in 0..src.length) {
                val cut = src.take(end)
                assertEquals(cut, richBlocksLive(cut), parser.parse(cut))
            }
        }
        assertEquals(richBlocksLive("A\nC"), parser.parse("A\nC"))
        assertEquals(richBlocksLive("B\nC"), parser.parse("B\nC"))
    }

    @Test fun historyChangesOnlyWhenATailIsFinalizedOrEdited() {
        val sent = GregalViewModel.PetMsg("user", "Pregunta")
        val partial = GregalViewModel.PetMsg("pet", "A", streaming = true)
        val more = partial.copy(text = "ABC")
        val first = historyBeforeLiveTail(listOf(sent, partial))
        assertEquals(first, historyBeforeLiveTail(listOf(sent, more)))
        assertNotEquals(first, historyBeforeLiveTail(listOf(sent.copy(text = "Edit"), more)))
        assertEquals(2, historyBeforeLiveTail(listOf(sent, more.copy(streaming = false))).size)
        assertTrue(historyBeforeLiveTail(emptyList()).isEmpty())
    }

    @Test fun manyLinesKeepParagraphsAndInlineStyles() {
        val lines = List(2000) { "Line $it" }
        val chunks = lines.flatMap { listOf(Seg.Text(it), Seg.Text("\n")) } +
            listOf(Seg.Text("\n"), Seg.Bold("Final"))
        assertEquals(listOf(listOf(Seg.Text(lines.joinToString("\n"))), listOf(Seg.Bold("Final"))), mdParagraphs(chunks))
    }

    @Test fun liveTableNeverFlashesRawPipesOrIncompleteFigures() {
        val first = "| Canal | Taxa |\n|---|---:|\n| Web | 8,00 % |"
        val table = first + "\n| Fires | 0,00 % |"
        for (i in 1..table.length) {
            val blocks = richBlocksLive(table.take(i))
            assertFalse("prefix $i: $blocks", blocks.any { it is Rich.Inline && it.toString().contains('|') })
            val rows = blocks.filterIsInstance<Rich.Table>().singleOrNull()?.rows.orEmpty()
            val count = if (i < first.length) 0 else if (i == table.length) 2 else 1
            assertEquals("prefix $i", count, rows.size)
            assertTrue(rows.all { it.size == 2 && it[1].endsWith('%') })
        }
        assertEquals(richBlocks(table), richBlocksLive(table))
        assertTrue(richBlocksLive("```sh\n| grep").any { it is Rich.Code && it.code.contains("| grep") })
        assertEquals(richBlocks("A | B"), richBlocksLive("A | B"))
        assertTrue(richBlocks("| Hola").isNotEmpty())
    }

    @Test fun `els blocs acabats no es refan quan creix l'ultim`() {
        // Una línia en blanc de debò: cada paràgraf és un bloc Inline.
        val first = "Primer paràgraf.\n\nSegon paràgraf.\n"
        val a = liveBlocks(emptyList(), first)
        assertEquals(2, a.size)
        // Arriba més text al segon paràgraf: el primer ha de ser el mateix objecte.
        val b = liveBlocks(a, first + " I encara més.")
        assertEquals(2, b.size)
        assertSame(a[0], b[0])
        assertNotSame(a[1], b[1])
    }

    @Test fun `un bloc de codi tancat es queda quiet`() {
        val a = liveBlocks(emptyList(), "Mira:\n\n```py\nx = 1\n```\n\nI després")
        assertTrue(a.any { it is Rich.Code })
        val b = liveBlocks(a, "Mira:\n\n```py\nx = 1\n```\n\nI després, més text")
        assertEquals(a.size, b.size)
        assertSame(a[0], b[0])
        assertSame(a[1], b[1])
    }

    @Test fun `si el text es escurça es refa tot`() {
        val a = liveBlocks(emptyList(), "Un.\n\nDos.")
        val b = liveBlocks(a, "Un.")
        assertEquals(1, b.size)
        assertEquals(Rich.Inline(listOf(Seg.Text("Un."))), b[0])
    }

    @Test fun `sense res previ torna el parse sencer`() {
        assertEquals(richBlocksLive("Hola"), liveBlocks(emptyList(), "Hola"))
    }

    @Test fun `acabat, els paragrafs son els mateixos que en directe`() {
        // En tancar-se el torn la bombolla no canvia de forma: els mateixos blocs.
        val src = "## Títol\nText de sota.\n\nPrimera línia\n**negreta** segona.\n\n- un\n- dos\n\nFi."
        assertEquals(liveBlocksFresh(src), paragraphBlocks(richBlocks(src)))
        // I el salt de línia que toca una negreta o un títol no es perd.
        val texts = liveBlocksFresh(src).filterIsInstance<Rich.Inline>()
            .map { renderSegs(it.segs, androidx.compose.ui.graphics.Color.Unspecified).text }
        assertEquals(listOf("Títol\nText de sota.", "Primera línia\nnegreta segona.", "Fi."), texts)
    }

    @Test fun `sense partir paragrafs, els blocs vistos tampoc es refan`() {
        // La resposta de Codi pinta cada Inline sencer (rememberLiveBlocks).
        val a = stableBlocks(emptyList(), richBlocksLive("Un.\n\n```py\nx = 1\n```\n\nDos"))
        val b = stableBlocks(a, richBlocksLive("Un.\n\n```py\nx = 1\n```\n\nDos i tres"))
        assertEquals(3, b.size)
        assertSame(a[0], b[0])
        assertSame(a[1], b[1])
        assertNotSame(a[2], b[2])
    }

    @Test fun `una negreta a mig escriure no ensenya els asteriscs`() {
        assertEquals("Hola Ass", liveHideOpenBold("Hola **Ass"))
        assertEquals("Hola **Assolible** i ", liveHideOpenBold("Hola **Assolible** i "))
        assertEquals("**a** i b", liveHideOpenBold("**a** i **b"))
        // Dins d'un bloc de codi, «**» és codi.
        assertEquals("```\nx ** y", liveHideOpenBold("```\nx ** y"))
        assertEquals("```\nx ** y\n```\nz", liveHideOpenBold("```\nx ** y\n```\n**z"))
    }
}
