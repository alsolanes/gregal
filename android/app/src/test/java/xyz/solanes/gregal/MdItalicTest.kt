package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.*
import org.junit.Test

/** Cursiva simple *text*: títols d'obres que els models escriuen així. */
class MdItalicTest {
    @Test fun `cursiva simple es parseja`() {
        val segs = splitMd("llegeix *He Who Fights With Monsters* de ShirtAloon")
        assertEquals(
            listOf(Seg.Text("llegeix "), Seg.Italic("He Who Fights With Monsters"), Seg.Text(" de ShirtAloon")),
            segs,
        )
    }
    @Test fun `estel dins paraula no es cursiva`() {
        val segs = splitMd("2*3 són 6")
        assertTrue(segs.none { it is Seg.Italic })
    }
    @Test fun `el directe neteja la cursiva`() {
        assertEquals("llegeix Dune avui", stripMdInline("llegeix *Dune* avui"))
        assertEquals("hola món fi", stripMdInline("hola **món** fi"))
    }
}
