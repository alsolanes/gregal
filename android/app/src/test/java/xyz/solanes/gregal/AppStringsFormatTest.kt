package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Test
import java.util.Locale

/**
 * Els strings amb arguments passen per String.format: cap patró de format
 * pot ser il·legal (un "%" solt petava l'app en obrir Programats).
 * Aquest test valida tots els strings de tots dos idiomes amb els arguments
 * que realment hi passen les pantalles.
 */
class AppStringsFormatTest {
    // (clau, nombre d'arguments que li passen les pantalles)
    private val usos = listOf(
        "app.programats.next" to 1,
        "app.programats.statLine" to 4,
    )

    @Test fun capStringAmbPercentIlLegal() {
        val errors = mutableListOf<String>()
        for ((key, argc) in usos) {
            for (lang in listOf("ca", "en")) {
                val raw = tr(lang, key, *Array(argc) { "0" })
                // tr ja fa el format; si peta, arriba aquí com a excepció.
                if (raw.isBlank()) errors.add("$lang:$key buit")
            }
        }
        if (errors.isNotEmpty()) throw AssertionError(errors.joinToString())
    }

    @Test fun capClauPortaElNomDelsVents() {
        // «{vents}» va al text, no a la clau: amb la clau canviada la targeta d'expert ensenyava «app.vents.expertTitle».
        val keys = (STR_APP_CA.keys + STR_APP_EN.keys).filter { '{' in it }
        org.junit.Assert.assertEquals(emptyList<String>(), keys)
        for (lang in listOf("ca", "en")) org.junit.Assert.assertNotEquals("app.vents.expertTitle", tr(lang, "app.vents.expertTitle"))
    }

    @Test fun elPercentatgeEsLiteral() {
        // "parla el 33%" amb %% escapat surt amb UN sol %.
        val ca = tr("ca", "app.programats.statLine", "3", "1", "2", "33")
        org.junit.Assert.assertTrue("cal acabat amb % però és: $ca", ca.endsWith("%"))
        org.junit.Assert.assertTrue("no hi ha d'haver %% doblat: $ca", !ca.contains("%%"))
    }
}
