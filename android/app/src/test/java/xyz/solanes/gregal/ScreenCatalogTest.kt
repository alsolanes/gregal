package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.assertEquals
import org.junit.Test

/**
 * Guarda de l'inventari de pantalles (pla de refactor 2026-12-09, F0).
 *
 * Afegir una pantalla a [Screen] és un canvi de producte: obliga a decidir on
 * viu al calaix, a quina àrea pertany i com s'hi arriba. Si aquest test falla,
 * actualitza'l alhora que el pla de navegació
 * (`docs/design/gregal-android/pla-refactor-2026-12-09.md`), no només el codi.
 */
class ScreenCatalogTest {

    @Test
    fun `la llista de pantalles no creix sense decidir-ho`() {
        assertEquals(
            listOf(
                "Pairing", "Chat", "Sessions", "Goals", "Backlog", "Jobs", "Office",
                "Flows", "Automatitzacions", "Desat", "Notes", "Prefs", "Retro",
                "Company", "Work", "Ventet", "Carpeta", "Preview", "Webs", "Docs",
                "Activitat", "Settings", "Feina",
            ),
            Screen.values().map { it.name },
        )
    }

    /** Només les pantalles de primer nivell tenen àrea; la resta hereten l'activa. */
    @Test
    fun `les arees de navegacio son les sis de sempre`() {
        assertEquals(
            mapOf(
                "Company" to AppArea.Vents,
                "Ventet" to AppArea.Vents,
                "Chat" to AppArea.Code,
                "Sessions" to AppArea.Code,
                "Carpeta" to AppArea.Code,
                "Work" to AppArea.Code,
            ),
            Screen.values().mapNotNull { s -> s.appArea()?.let { s.name to it } }.toMap(),
        )
    }
}
