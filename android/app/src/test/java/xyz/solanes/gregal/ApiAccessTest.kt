package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import java.io.File
import org.junit.Assert.assertEquals
import org.junit.Test

class ApiAccessTest {

    @Test
    fun `apiDirecte respecta l'adreca escrita`() {
        assertEquals("https://gregal.solanes.xyz", apiDirecte("gregal.solanes.xyz", "443", "t").base)
        assertEquals("http://192.168.1.84:8097", apiDirecte("http://192.168.1.84", "8097", "t").base)
    }

    @Test
    fun `apiLocal sempre va al loopback`() {
        assertEquals("http://127.0.0.1:8123", apiLocal(8123, "t").base)
    }

    /**
     * La invariant de F1: cap fitxer de producció construeix l'API a mà. Així,
     * el dia que canviï com es tria l'adreça ([ServerPick]), no queda cap crida
     * que se'n salt la regla — com passava amb cancel·lar i fer steer d'un torn
     * fora de casa.
     */
    @Test
    fun `nomes les fabriques construeixen l'API`() {
        val dir = listOf(
            File("src/main/java/xyz/solanes/gregal"),
            File("app/src/main/java/xyz/solanes/gregal"),
        ).firstOrNull { it.isDirectory }
            ?: error("No trobo el codi font (CWD: ${File(".").absolutePath})")
        val offenders = dir.listFiles { f -> f.extension == "kt" }.orEmpty()
            .filterNot { it.name == "GregalApi.kt" || it.name == "ApiAccess.kt" }
            .filter { Regex("""\bGregalApi\(""").containsMatchIn(it.readText()) }
            .map { it.name }
        assertEquals("Construeix l'API amb apiDirecte, apiLocal o Conn.api()", emptyList<String>(), offenders)
    }
}
