package xyz.solanes.gregal

import org.junit.Assert.*
import org.junit.Test

class PacedTextTest {
    @Test fun cutNeverLeavesHalfAWord() {
        val t = "Bon dia, com estàs avui?"
        // Dins de «estàs»: recula fins al principi de la paraula.
        assertEquals("Bon dia, com ", t.take(wordSafeCut(t, 15)))
        // Just després d'una paraula sencera (ve un espai): es queda.
        assertEquals("Bon dia, com estàs", t.take(wordSafeCut(t, 18)))
        assertEquals(t.length, wordSafeCut(t + " ", t.length))
    }

    @Test fun chunkEndingMidWordWaitsForTheRest() {
        // El tros del servidor acaba a mitja paraula: no s'ensenya fins que arribi la resta.
        assertEquals("Bon dia, com ", "Bon dia, com est".take(wordSafeCut("Bon dia, com est", 16)))
        assertEquals(0, wordSafeCut("Bon", 3))
    }

    @Test fun longTokensStillStream() {
        val url = "Mira https://exemple.cat/una/ruta/molt/llarga/de/veritat"
        assertEquals(40, wordSafeCut(url, 40))
    }

    @Test fun cutGrowsMonotonicallyAsTextArrives() {
        val full = "El prefix del prompt es manté igual d'un torn a l'altre, així el proveïdor el reaprofita."
        // Amb el text que creix i el comptador que avança, el tall mai no recula.
        var shown = 0
        for (len in 1..full.length) {
            val c = wordSafeCut(full.take(len), len)
            assertTrue("no recula a len=$len", c >= shown)
            shown = c
        }
    }
}

/**
 * El text en directe es revela lletra a lletra (com WhatsApp): abans el tall
 * només avançava en un espai i, amb paraules llargues o codi, el text quedava
 * quiet i saltava de cop.
 */
class LiveTextRevealTest {
    @Test fun `el tall avanca cada lletra, tambe a dins d'una paraula`() {
        // La regla del tall (liveCut) és la que fa servir rememberLiveText: el
        // comptador no s'atura a mitja paraula.
        val t = "supercalifragilistic"
        var shown = 0
        for (n in 1..t.length) {
            val cut = liveCut(t, n)
            assertTrue("el tall ha d'avançar a n=$n", cut > shown)
            shown = cut
        }
        assertEquals(t.length, shown)
    }

    @Test fun `no es parteix un emoji pel mig`() {
        val t = "hola 😀 adeu"
        val n = t.indexOf("😀") + 1 // a mig del parell de substitució
        assertEquals(t.indexOf("😀"), liveCut(t, n))
        // Sencer quan ja hi cap, i mai més enllà del text.
        assertEquals(n + 1, liveCut(t, n + 1))
        assertEquals(t.length, liveCut(t, t.length + 9))
        assertEquals(0, liveCut(t, -1))
    }
}
