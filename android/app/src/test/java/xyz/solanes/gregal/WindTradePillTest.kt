package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.*
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule

/**
 * La paraula de l'especialitat de les pastilles de les llistes
 * (`WindTradePill`): mana el rol, després l'especialitat del paquet.
 */
class WindTradePillTest {
    @Test fun rolManaSobreLEspecialitat() {
        val w = Wind("w-1", "Garbí", "#29BCA3", "Compress i preus", specialty = "shopping")
        assertEquals("Compress i preus", windTradeLabel("ca", w))
        assertEquals("Compress i preus", windTradeLabel("en", w))
    }

    @Test fun rolEsRetalla() {
        val w = Wind("w-2", "Xaloc", "#29BCA3", "  música i cançons  ")
        assertEquals("música i cançons", windTradeLabel("ca", w))
    }

    @Test fun senseRolTradueixLEspecialitat() {
        val w = Wind("w-3", "Oreig", "#4F5BE8", "", specialty = "weather")
        assertEquals("el temps", windTradeLabel("ca", w))
        assertEquals("weather", windTradeLabel("en", w))
    }

    @Test fun especialitatDesconegudaEsQuedaLaClau() {
        val w = Wind("w-4", "Llevant", "#29BCA3", "", specialty = "cartografia")
        assertEquals("cartografia", windTradeLabel("ca", w))
    }

    @Test fun elKitFallaDarrereDeLEspecialitat() {
        val w = Wind("w-5", "Migjorn", "#29BCA3", "", kit = "cooking")
        assertEquals("cuina", windTradeLabel("ca", w))
        assertEquals("cooking", windTradeLabel("en", w))
    }

    @Test fun senseResNoDiuRes() {
        assertEquals("", windTradeLabel("ca", Wind("w-6", "Brisa", "#29BCA3", "")))
        assertEquals("", windTradeLabel("en", Wind("w-7", "Brisa", "#29BCA3", "   ")))
    }

    @Test fun totsElsKitsTenenEtiqueta() {
        // Cada ofici del paquet (WindFace.windKits) ha de tenir paraula pròpia.
        val kits = listOf("shopping", "books", "sports", "music", "organisation", "quality",
            "regression", "ml", "timeseries", "research", "tech", "review", "ux", "frontend",
            "backend", "testing", "security", "delivery", "cooking", "weather", "travel",
            "fitness", "finance", "movies")
        for (k in kits) {
            val w = Wind("w-$k", "V", "#29BCA3", "", specialty = k)
            assertTrue("$k sense etiqueta en català", windTradeLabel("ca", w).isNotBlank())
            assertTrue("$k sense etiqueta en anglès", windTradeLabel("en", w).isNotBlank())
        }
    }
}

/** La pastilla pintada: mai buida, i diu l'etiqueta quan n'hi ha. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
class WindTradePillUiTest {
    @get:Rule val ui = createComposeRule()

    private fun pill(w: Wind) = ui.setContent { WindTradePill("ca", w) }

    @Test fun senseFeinaNoPintaCapPastilla() {
        pill(Wind("w-8", "Brisa", "#29BCA3", ""))
        var buides = -1
        ui.runOnIdle { buides = ui.onAllNodes(hasText("")).fetchSemanticsNodes().size }
        assertEquals(0, buides)
    }

    @Test fun pintaLaFeinaDelVent() {
        pill(Wind("w-9", "Garbí", "#29BCA3", "Compres i preus"))
        ui.runOnIdle { ui.onNodeWithText("Compres i preus").assertExists() }
    }
}
