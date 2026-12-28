package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Test

/** La targeta de permís pregunta en pla què farà, on i si es pot desfer (els botons són Permet / No). */
class ApprovePlanTest {
    @Test fun skillPreviewIncludesEveryStepEvenAfterALink() {
        val ask = GregalApi.WindAsk("wa-2", "approve", name = "skill", kind = "skill_save",
            what = "Desa la skill «resum» · Ada", detail = "https://example.org\n" + "instrucció\n".repeat(34))
        assertEquals(AskPreview("skill", ask.what, ask.detail), askPreview("ca", ask))
        assertEquals(ask.what, approvePlan("en", ask.kind, ask.what, ask.name).sub)
    }

    @Test fun anEmbeddedUrlNeverReplacesTheCommandOrRecipient() {
        val ask = GregalApi.WindAsk("wa-1", "approve", name = "connector", what = "gmail_draft · personal",
            detail = """{"to":"anna@example.org","body":"https://example.org"}""")
        assertEquals(ask.what, approvePlan("ca", ask.kind, ask.what, ask.name).sub)
        assertEquals(null, askPreview("ca", ask))
        assertEquals(null, askPreview("ca", ask.copy(name = "bash", detail = "curl https://example.org -o out")))
        assertEquals(null, askPreview("ca", ask.copy(name = "gh_pr_create")))
        val browser = ask.copy(name = "browser", kind = "browser", what = "Envia el formulari a example.org")
        assertEquals(null, askPreview("ca", browser))
        assertEquals(browser.what, approvePlan("ca", browser.kind, browser.what, browser.name).sub)
        assertEquals("Vols executar aquesta acció externa?", approvePlan("ca", "external", "gh pr create").question)
    }

    @Test fun deleteNamesTheFileTheFolderAndThatItCannotBeUndone() {
        val p = approvePlan("ca", "delete", "rm -f \"C:/Users/demo/AppData/Local/Temp/gsbx/fora/esborrar.txt\"")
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
