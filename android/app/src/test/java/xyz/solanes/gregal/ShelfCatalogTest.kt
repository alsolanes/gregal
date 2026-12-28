package xyz.solanes.gregal

import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
class ShelfCatalogTest {
    @Test fun importedSkillHasAnIdentityAndIsSeparateFromNotes() {
        val catalog = ShelfCatalog(JSONObject("""{
          "Notes":[
              {"ID":"1","Kind":"pending","Text":"Verifica els últims rebuts",
               "Card":{"Nom":"conciliacio-bancaria","Titol":"","Descripcio":"Revisa nòmines"}},
              {"ID":"2","Text":"Hora del cafè","Kind":"stable"}],
          "Archive":[{"ID":"3","Card":{"Nom":"personal","Titol":"Arxiu"}}],
          "Learning":{"Drafts":[{"ID":"4","Name":"torns"}]}
        }"""), "ca")
        for (q in listOf("", "CONCILIACIÓ BANCÀRIA", "conciliacio-bancaria", "ultims", "NOMINES")) {
            assertEquals("conciliacio-bancaria", shelfTitle(catalog.find("Skills", q).single()))
        }
        assertEquals("2", catalog.find("Notes", "cafe", "stable").single().getString("ID"))
        assertTrue(catalog.find("Skills", "cafe").isEmpty())
        assertTrue(catalog.find("Notes", "", "temporary").isEmpty())
        assertEquals("Arxiu", shelfTitle(catalog.find("Archive", "personal").single()))
        fun label(id: String) = catalog.event(JSONObject().put("ID", id).put("Action", "skill-use"))
        assertEquals("Skill consultada · conciliacio-bancaria", label("1"))
        assertEquals("Skill consultada · Arxiu", label("3"))
        assertEquals("Skill consultada · torns", label("4"))
        assertEquals("Skill consultada", label("missing-id"))
    }

    @Test fun manualSkillValidationMatchesTheImportContract() {
        assertEquals("resum-mensual", windSkillSlug("  RÉSUM  mensual  "))
        assertTrue(validWindSkill("Resum mensual", "A finals de mes", "Compara els totals"))
        for (invalid in listOf("", "   ", "../../notes", "abc: title", "a".repeat(161))) {
            assertFalse(validWindSkill(invalid, "use", "body"))
        }
        assertFalse(validWindSkill("tesi", "bad\nname: duplicate", "steps"))
        assertFalse(validWindSkill("tesi", "", "steps"))
        assertFalse(validWindSkill("tesi", "use", "  "))
    }
}
