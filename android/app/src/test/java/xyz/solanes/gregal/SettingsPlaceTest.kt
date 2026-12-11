package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

/** On treballa Gregal (SettingsPlace.kt): les mateixes frases que Configuració › Compte i connexió a la web. */
class SettingsPlaceTest {
    @Test fun `on this device it says so, and that conversations stay where they were created`() {
        val (where, help) = placeLines(Conn("127.0.0.1", "8097", "t", local = true), "ca")
        assertEquals("Treballes en aquest dispositiu", where)
        assertTrue(help, help.contains("es queden on es creen"))
        assertEquals("You are working on this device", placeLines(Conn("", "", "", local = true), "en").first)
    }

    @Test fun `on a server it names the server and the account`() {
        assertEquals("Treballes al servidor gregal.example.org com a carla",
            placeLines(Conn("https://gregal.example.org", "443", "t", user = "carla"), "ca").first)
        assertEquals("You are working on the server gregal.example.org",
            placeLines(Conn("gregal.example.org", "443", "t"), "en").first)
        // Una IP no té nom: es diu tal qual.
        assertEquals("Treballes al servidor 10.0.0.5", placeLines(Conn("10.0.0.5", "8097", "t"), "ca").first)
    }

    @Test fun `the texts exist in Catalan and English`() {
        for (key in listOf("app.settings.accountSection", "app.settings.connected", "app.place.local", "app.place.server",
            "app.place.as", "app.place.help", "app.server.add")) {
            assertTrue(key, STR_APP_CA.containsKey(key) && STR_APP_EN.containsKey(key))
        }
    }
}
