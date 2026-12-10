package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

/**
 * L'ofici de la pastilla (`windRoleLabel`): mana el rol que escriu la gent;
 * si el vent no en té (els del paquet que només porten l'especialitat),
 * es tradueix l'especialitat o, si no, el kit.
 */
class VentRoleLabelTest {
    @Test fun rolManaSobreLEspecialitat() {
        val w = Vent("w-1", "Garbí", "#29BCA3", "Compres i preus", specialty = "shopping")
        assertEquals("Compres i preus", windRoleLabel("ca", w))
        assertEquals("Compres i preus", windRoleLabel("en", w))
    }

    @Test fun rolEsRetalla() {
        val w = Vent("w-2", "Xaloc", "#29BCA3", "  música i cançons  ")
        assertEquals("música i cançons", windRoleLabel("ca", w))
    }

    @Test fun senseRolTradueixLEspecialitat() {
        val w = Vent("w-3", "Oreig", "#4F5BE8", "", specialty = "weather")
        assertEquals("el temps", windRoleLabel("ca", w))
        assertEquals("weather", windRoleLabel("en", w))
    }

    @Test fun especialitatDesconegudaEsQuedaLaClau() {
        val w = Vent("w-4", "Llevant", "#29BCA3", "", specialty = "cartografia")
        assertEquals("cartografia", windRoleLabel("ca", w))
    }

    @Test fun elKitFallaDarrereDeLEspecialitat() {
        val w = Vent("w-5", "Migjorn", "#29BCA3", "", kit = "cooking")
        assertEquals("cuina", windRoleLabel("ca", w))
        assertEquals("cooking", windRoleLabel("en", w))
    }

    @Test fun senseResNoDiuRes() {
        assertEquals("", windRoleLabel("ca", Vent("w-6", "Brisa", "#29BCA3", "")))
        assertEquals("", windRoleLabel("en", Vent("w-7", "Brisa", "#29BCA3", "   ")))
    }

    @Test fun totsElsKitsTenenEtiqueta() {
        // Cada ofici del paquet (VentFace.windKits) ha de tenir paraula pròpia:
        // si n'entra un de nou, aquest test el troba a faltar.
        for (k in windKits.keys) {
            val w = Vent("w-$k", "V", "#29BCA3", "", specialty = k)
            assertTrue("$k sense etiqueta en català", windRoleLabel("ca", w).isNotBlank())
            assertTrue("$k sense etiqueta en anglès", windRoleLabel("en", w).isNotBlank())
        }
    }
}
