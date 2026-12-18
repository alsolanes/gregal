package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

/** El que els models escriuen malament no ha d'arribar en cru a la conversa. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
class XatNetTest {
    private val want = listOf("Sí, fes-ho", "Ara no")

    @Test fun choicesInAnyShapeBecomePlainOptions() {
        for (body in listOf(
            "Sí, fes-ho\nAra no",
            "- Sí, fes-ho\n- Ara no",
            "[Sí, fes-ho](si)\n[Ara no](no)",
            "[Sí, fes-ho]\n[Ara no]",
            "[\"Sí, fes-ho\", \"Ara no\"]",
            "[{\"label\":\"Sí, fes-ho\",\"value\":\"si\"},\n {\"label\":\"Ara no\",\"value\":\"no\"}]",
        )) assertEquals(body, want, extractChoices("Final.\n\n```choices\n$body\n```"))
    }

    @Test fun keepProposalOnSeveralLinesIsNotShownRaw() {
        val md = "Aquí tens el pla.\n\n```gregal-keep\n{\n  \"title\": \"Pla de la setmana\",\n  \"kind\": \"plan\"\n}\n```"
        assertEquals("Aquí tens el pla.", withoutKeep(md).trim())
    }

    @Test fun brokenCardShowsItsTextNotJson() {
        val segs = splitMd("```gregal-recipe\n{\"title\":\"Truita de patates\",\"steps\":\"no és una llista\"}\n```")
        assertTrue(segs.toString(), segs.none { it is Seg.Block })
        assertTrue(segs.toString(), segs.toString().contains("Truita de patates"))
        assertTrue(splitMd("```gregal-plan\n{tallat\n```").none { it is Seg.Block })
    }
}
