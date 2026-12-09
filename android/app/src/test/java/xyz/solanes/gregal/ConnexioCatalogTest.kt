package xyz.solanes.gregal

import android.graphics.Bitmap
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.Modifier
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createAndroidComposeRule
import androidx.compose.ui.unit.dp
import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode
import java.io.File

/**
 * El catàleg de connexions (com el de Grok o els dots): cercador, destacats,
 * categories i «Afegeix». Dades del contracte, sense servidor. Captures a
 * `build/connexions-catalog/`.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h800dp-xhdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class ConnexioCatalogTest {
    @get:Rule val ui = createAndroidComposeRule<androidx.activity.ComponentActivity>()

    private val sample = JSONObject("""
        {"connexions":[],"catalogue":[],
         "directory":[
          {"id":"notion","name":"Notion","ca":"Llegeix i escriu pàgines i bases de dades","en":"Read and write pages and databases","category":"productivity","featured":true,"color":"#191919","host":"mcp.notion.com","configured":true,"provider":"notion","added":true,"canAdd":true},
          {"id":"todoist","name":"Todoist","ca":"Tasques, projectes i terminis","en":"Tasks, projects and due dates","category":"productivity","featured":true,"color":"#E44332","host":"ai.todoist.net","configured":false,"provider":"","added":false,"canAdd":true},
          {"id":"figma","name":"Figma","ca":"Fitxers, marcs i comentaris de disseny","en":"Design files","category":"design","featured":true,"color":"#A259FF","host":"mcp.figma.com","configured":false,"provider":"","added":false,"canAdd":true},
          {"id":"miro","name":"Miro","ca":"Taulers i notes adhesives","en":"Boards and sticky notes","category":"productivity","featured":false,"color":"#FFD02F","host":"mcp.miro.com","configured":false,"provider":"","added":false,"canAdd":true},
          {"id":"stripe","name":"Stripe","ca":"Pagaments, clients i factures","en":"Payments","category":"business","featured":false,"color":"#635BFF","host":"mcp.stripe.com","configured":false,"provider":"","added":false,"canAdd":false},
          {"id":"sentry","name":"Sentry","ca":"Errors i incidències de producció","en":"Production errors","category":"dev","featured":false,"color":"#362D59","host":"mcp.sentry.dev","configured":false,"provider":"","added":false,"canAdd":true}
         ]}
    """.trimIndent())

    private fun show(pal: GregalPalette, onAdd: (ConnexioService) -> Unit = {}) {
        val dir = parseConnexions(sample).directory
        ui.mainClock.autoAdvance = false
        ui.setContent {
            CompositionLocalProvider(LocalPal provides pal, LocalWindMotion provides false) {
                MaterialTheme(colorScheme = pal.scheme()) {
                    Column(Modifier.fillMaxSize().background(SuperficieOpaca).verticalScroll(rememberScrollState()).padding(16.dp)) {
                        ConnexioCatalog("ca", dir, onAdd)
                    }
                }
            }
        }
        ui.mainClock.advanceTimeBy(600)
    }

    private fun save(name: String) {
        val view = ui.activity.window.decorView
        val bmp = Bitmap.createBitmap(view.width, view.height, Bitmap.Config.ARGB_8888)
        ui.runOnUiThread { view.draw(android.graphics.Canvas(bmp)) }
        File("build/connexions-catalog/$name.png").also { it.parentFile?.mkdirs() }.outputStream().use { bmp.compress(Bitmap.CompressFormat.PNG, 100, it) }
    }

    @Test fun elCatalegLlegeixElDirectoriDelServidor() {
        val dir = parseConnexions(sample).directory
        assertEquals(6, dir.size)
        val notion = dir.first()
        assertEquals("Notion", notion.name)
        assertEquals(true, notion.added)
        assertEquals("Read and write pages and databases", notion.description("en"))
        assertEquals("Llegeix i escriu pàgines i bases de dades", notion.description("ca"))
        assertEquals(false, dir.first { it.id == "stripe" }.canAdd)
    }

    @Test fun senseCercaDestacatsIDespresCategoriesAmbCercaSenseAccents() {
        val dir = parseConnexions(sample).directory
        val sections = connexioSections(dir, "")
        // Disseny no hi surt: el seu únic servei ja és als destacats.
        assertEquals(listOf("featured", "cat.productivity", "cat.dev", "cat.business"), sections.map { it.first })
        assertEquals(listOf("notion", "todoist", "figma"), sections.first().second.map { it.id })
        // Sense accents ni majúscules, pel nom, la descripció o el domini.
        assertEquals(listOf("figma"), connexioSections(dir, "DISSENY").single().second.map { it.id })
        assertEquals(listOf("stripe"), connexioSections(dir, "factures").single().second.map { it.id })
        assertEquals(listOf("sentry"), connexioSections(dir, "sentry.dev").single().second.map { it.id })
        assertEquals(emptyList<String>(), connexioSections(dir, "no hi és").single().second)
    }

    @Test fun afegeixAfegitIDemanaHo() {
        var added: ConnexioService? = null
        show(LightPal) { added = it }
        save("clar")
        ui.onNodeWithTag("connexio-added-notion").assertExists()
        ui.onNodeWithTag("connexio-add-notion").assertDoesNotExist()
        ui.onNodeWithTag("connexio-ask-stripe").performScrollTo().assertExists()
        ui.mainClock.autoAdvance = true
        ui.onNodeWithTag("connexio-add-todoist").performScrollTo().performClick()
        assertEquals("todoist", added?.id)
    }

    @Test fun laCercaFiltra() {
        show(DarkPal)
        save("fosc")
        ui.mainClock.autoAdvance = true
        ui.onNodeWithTag("connexio-search").performTextInput("taulers")
        ui.waitForIdle()
        ui.onNodeWithTag("connexio-service-miro").assertExists()
        ui.onNodeWithTag("connexio-service-notion").assertDoesNotExist()
        ui.onNodeWithText(connexioCopy("ca", "featured")).assertDoesNotExist()
        ui.onNodeWithTag("connexio-search").performTextClearance()
        ui.onNodeWithTag("connexio-search").performTextInput("res de res")
        ui.onNodeWithText(connexioCopy("ca", "noResults")).assertExists()
    }

    @Test fun lErrorDeAdministradorEsDiuEnParaules() {
        assertEquals(connexioCopy("ca", "needsAdmin"), connexioConnectError("ca", "HTTP 403: {\"code\":\"needs_admin\"}"))
    }
}
