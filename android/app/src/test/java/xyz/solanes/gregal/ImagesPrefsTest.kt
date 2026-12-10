package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.material3.MaterialTheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.Modifier
import androidx.compose.ui.test.*
import androidx.compose.ui.test.junit4.createComposeRule
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Rule
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import org.robolectric.annotation.LooperMode

/** Configuració › Imatges i les pistes del selector de models, amb el contracte de l'API. */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w393dp-h851dp")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
@LooperMode(LooperMode.Mode.PAUSED)
class ImagesPrefsTest {
    @get:Rule val ui = createComposeRule()

    @Composable private fun HostTheme(content: @Composable () -> Unit) {
        CompositionLocalProvider(LocalPal provides LightPal) {
            MaterialTheme(colorScheme = LightPal.scheme()) {
                androidx.compose.material3.Surface(Modifier.fillMaxSize(), content = content)
            }
        }
    }

    private val choices = mapOf(
        "cloud" to listOf(ModelChoice("cloud", "gpt-image-1")),
        "local" to listOf(ModelChoice("local", "flux-schnell")),
    )

    @Test fun picksAutomaticAModelOrOff() {
        val picked = mutableListOf<String>()
        ui.setContent { HostTheme { ImagesPrefsContent("ca", ImagesSetting("auto"), choices, canEdit = true) { picked += it } } }
        ui.onNodeWithText("cloud").assertExists()
        ui.onNodeWithText("local").assertExists()
        ui.onNodeWithTag("images-auto").assertIsSelected()
        ui.onNodeWithTag("images-model-local/flux-schnell").performClick()
        ui.onNodeWithTag("images-off").performClick()
        assertEquals(listOf("local/flux-schnell", "off"), picked)
        ui.onNodeWithTag("images-none").assertDoesNotExist()
    }

    @Test fun withoutImageModelsItSaysSoAndKeepsAutoAndOff() {
        val picked = mutableListOf<String>()
        ui.setContent { HostTheme { ImagesPrefsContent("en", ImagesSetting("off"), emptyMap(), canEdit = true) { picked += it } } }
        ui.onNodeWithTag("images-none").assertExists()
        ui.onNodeWithTag("images-off").assertIsSelected()
        ui.onNodeWithTag("images-auto").performClick()
        assertEquals(listOf(""), picked)
    }

    @Test fun aChosenModelThatIsNoLongerListedStillShows() {
        ui.setContent {
            HostTheme { ImagesPrefsContent("ca", ImagesSetting("model", "other", "dall-e-3"), choices, canEdit = true) {} }
        }
        ui.onNodeWithTag("images-model-other/dall-e-3").assertIsSelected()
    }

    @Test fun onlyAnAdministratorCanChangeIt() {
        val picked = mutableListOf<String>()
        ui.setContent { HostTheme { ImagesPrefsContent("ca", ImagesSetting("auto"), choices, canEdit = false) { picked += it } } }
        ui.onNodeWithTag("images-off").assertIsNotEnabled().performClick()
        assertTrue(picked.isEmpty())
        ui.onNodeWithText(tr("ca", "app.images.adminOnly")).assertExists()
    }

    @Test fun thePickerHidesNonChatModelsAndShowsHints() {
        val meta = ModelMeta(
            kinds = mapOf("cloud/gpt-image-1" to "image", "cloud/text-embedding-3" to "embedding"),
            caps = mapOf("cloud/gpt-5" to ModelCaps(vision = true, reasoning = true, context = 400000)),
        )
        ui.setContent {
            HostTheme {
                ModelPickerContent("ca", listOf(ProviderInfo(name = "cloud", key = "sí")),
                    mapOf("cloud" to listOf("gpt-5", "gpt-image-1", "text-embedding-3")),
                    ServerState(provider = "cloud", model = "gpt-5"), onSelect = {}, onSettings = {}, meta = meta)
            }
        }
        ui.onNodeWithText(prettyModelName("gpt-5")).assertExists()
        ui.onNodeWithText(prettyModelName("gpt-image-1")).assertDoesNotExist()
        ui.onNodeWithText(prettyModelName("text-embedding-3")).assertDoesNotExist()
        ui.onNodeWithText("raona · 400k").assertExists()
        ui.onNodeWithTag("model-hint-vision", useUnmergedTree = true).assertExists()
    }

    @Test fun theApiReadsTheNewFieldsAndSetsTheImageRole() {
        FakeGregal { path ->
            when {
                path.startsWith("/api/models") -> """{"models":{"cloud":["gpt-5","gpt-image-1"]},"current":"cloud/gpt-5",
                    "kinds":{"cloud/gpt-image-1":"image"},"caps":{"cloud/gpt-5":{"vision":true,"context":131072}}}"""
                path.startsWith("/api/providers") -> """{"providers":[{"name":"cloud","has_api_key":true}],
                    "images":{"mode":"model","provider":"cloud","model":"gpt-image-1"},"msg":"fet"}"""
                else -> "{}"
            }
        }.use { server ->
            val api = GregalApi("http://127.0.0.1:${server.port}", "t")
            val info = api.getModels()
            assertEquals(listOf("gpt-5", "gpt-image-1"), info.models["cloud"])
            assertEquals("image", info.meta.kind("cloud", "gpt-image-1"))
            assertEquals(ModelCaps(vision = true, context = 131072), info.meta.capsOf("cloud", "gpt-5"))
            val (providers, images) = api.getProvidersAndImages()
            assertEquals(listOf("cloud"), providers.map { it.name })
            assertEquals(ImagesSetting("model", "cloud", "gpt-image-1"), images)
            api.setImageModel("cloud", "gpt-image-1")
            api.setImageModel("", "")
            fun json(s: String) = kotlinx.serialization.json.Json.parseToJsonElement(s)
            val posts = server.requests.filter { it.startsWith("POST /api/providers") }.map {
                json(it.substringAfter("POST /api/providers "))
            }
            assertEquals(listOf(
                json("""{"action":"rol","role":"image","provider":"cloud","model":"gpt-image-1"}"""),
                json("""{"action":"rol","role":"image","provider":"","model":""}"""),
            ), posts)
        }
    }

    @Test fun anOlderServerKeepsWorkingWithoutTheNewFields() {
        FakeGregal { path ->
            when {
                path.startsWith("/api/models") -> """{"models":{"cloud":["gpt-5"]},"current":"cloud/gpt-5"}"""
                path.startsWith("/api/providers") -> """{"providers":[{"name":"cloud","has_api_key":true}]}"""
                else -> "{}"
            }
        }.use { server ->
            val api = GregalApi("http://127.0.0.1:${server.port}", "t")
            assertEquals(ModelMeta(), api.getModels().meta)
            assertEquals(null, api.getProvidersAndImages().second)
        }
    }
}
