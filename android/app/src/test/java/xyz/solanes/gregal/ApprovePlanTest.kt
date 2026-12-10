package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.assertEquals
import org.junit.Test

/** La targeta de permís pregunta en pla què farà, on i si es pot desfer (els botons són Permet / No). */
class ApprovePlanTest {
    @Test fun deleteNamesTheFileTheFolderAndThatItCannotBeUndone() {
        val p = approvePlan("ca", "delete", "rm -f \"C:/Users/alsol/AppData/Local/Temp/gsbx/fora/esborrar.txt\"")
        assertEquals("Vols que esborri esborrar.txt?", p.question)
        assertEquals("És a gsbx/fora, fora del projecte. No es podrà desfer.", p.sub)
    }

    /** Un túnel o un servei a internet i una ordre amb sudo diuen què implica, no el títol genèric. */
    @Test fun publicAndSudoSayWhatTheyMean() {
        assertEquals("Vols que ho posi a internet?", approvePlan("ca", "public", "tunnel 3000").question)
        val sudo = approvePlan("en", "sudo", "sudo apt-get install -y ffmpeg")
        assertEquals("Shall I run it as administrator (sudo)?", sudo.question)
        assertEquals("It affects the whole computer, not just the project.", sudo.sub)
    }

    @Test fun writeInsideTheWindProjectsSaysProjects() {
        val p = approvePlan("ca", "", "write C:\\Users\\x\\gregal\\projectes\\zefir\\js\\game.js")
        assertEquals("Vols que escrigui game.js?", p.question)
        assertEquals("És a Projectes › zefir/js.", p.sub)
    }
}
