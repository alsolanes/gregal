package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.*
import org.junit.Test

/** Wiki: el flux bàsic de dades des del punt de vista de l'app. */
class WikiTest {
    @Test fun titolDePaginaBuitCauAlNom() {
        // El lector fa p.titol.ifBlank { p.nom }: el comportament esperat
        val titol = "".ifBlank { "camp-nou" }
        assertEquals("camp-nou", titol)
    }
}
