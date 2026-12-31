package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

/** Tipus i capacitats dels models (/api/models) i d'on surten les imatges (/api/providers). */
class ModelCapsTest {
    private val modelsJson = """
        {"models":{"cloud":["gpt-5","gpt-image-1","text-embedding-3"],"local":["qwen3-vl","flux-schnell","bge-reranker"]},
         "current":"cloud/gpt-5",
         "kinds":{"cloud/gpt-image-1":"image","cloud/text-embedding-3":"embedding","local/flux-schnell":"image",
                  "local/bge-reranker":"rerank","cloud/gpt-5":"chat"},
         "caps":{"cloud/gpt-5":{"vision":true,"reasoning":true,"context":400000},
                 "local/qwen3-vl":{"vision":true,"context":131072},
                 "local/broken":"no és un objecte"}}
    """.trimIndent()

    private val models = mapOf(
        "cloud" to listOf("gpt-5", "gpt-image-1", "text-embedding-3"),
        "local" to listOf("qwen3-vl", "flux-schnell", "bge-reranker"),
    )

    @Test fun readsKindsAndCaps() {
        val meta = parseModelMeta(modelsJson)
        assertEquals("image", meta.kind("cloud", "gpt-image-1"))
        assertEquals("embedding", meta.kind("cloud", "text-embedding-3"))
        // Sense tipus = xat.
        assertEquals("chat", meta.kind("local", "qwen3-vl"))
        assertEquals(ModelCaps(vision = true, reasoning = true, context = 400000), meta.capsOf("cloud", "gpt-5"))
        assertEquals(ModelCaps(vision = true, reasoning = false, context = 131072), meta.capsOf("local", "qwen3-vl"))
        assertNull(meta.capsOf("local", "broken"))
        assertNull(meta.capsOf("cloud", "gpt-image-1"))
    }

    @Test fun anOlderServerWithoutKindsOrCapsIsAllChat() {
        val meta = parseModelMeta("""{"models":{"cloud":["gpt-5"]},"current":"cloud/gpt-5"}""")
        assertEquals(ModelMeta(), meta)
        assertTrue(meta.isChat("cloud", "gpt-5"))
        assertEquals(models, chatModelsOnly(models, meta))
        assertEquals(ModelMeta(), parseModelMeta("no és json"))
    }

    @Test fun capsTolerateQuotedValues() {
        val meta = parseModelMeta("""{"caps":{"a/b":{"vision":"true","reasoning":1,"context":"32768"}}}""")
        assertEquals(ModelCaps(vision = true, reasoning = true, context = 32768), meta.capsOf("a", "b"))
    }

    @Test fun theChatPickerOnlyOffersChatModels() {
        val meta = parseModelMeta(modelsJson)
        assertEquals(mapOf("cloud" to listOf("gpt-5"), "local" to listOf("qwen3-vl")), chatModelsOnly(models, meta))
        val providers = listOf(ProviderInfo(name = "cloud", key = "sí"), ProviderInfo(name = "local", hasApiKey = true))
        val groups = configuredModelChoices(providers, models, meta = meta)
        assertEquals(listOf("cloud/gpt-5"), groups["cloud"]!!.map { it.ref })
        assertEquals(listOf("local/qwen3-vl"), groups["local"]!!.map { it.ref })
        // La cerca continua funcionant sobre els de xat.
        assertEquals(setOf("local"), configuredModelChoices(providers, models, "qwen", meta).keys)
        assertTrue(configuredModelChoices(providers, models, "flux", meta).isEmpty())
    }

    @Test fun imageModelsAreGroupedByProvider() {
        val meta = parseModelMeta(modelsJson)
        val groups = imageModelChoices(models, meta)
        assertEquals(listOf("cloud", "local"), groups.keys.toList())
        assertEquals(listOf(ModelChoice("cloud", "gpt-image-1")), groups["cloud"])
        assertEquals(listOf(ModelChoice("local", "flux-schnell")), groups["local"])
        assertTrue(imageModelChoices(models, ModelMeta()).isEmpty())
    }

    @Test fun contextLabelsAreShort() {
        assertEquals("128k", contextLabel(131072))
        assertEquals("200k", contextLabel(200000))
        assertEquals("400k", contextLabel(400000))
        assertEquals("32k", contextLabel(32768))
        assertEquals("1M", contextLabel(1048576))
        assertEquals("1M", contextLabel(1_000_000))
        assertEquals("2M", contextLabel(2_000_000))
        assertEquals("1M", contextLabel(999_800))
        assertNull(contextLabel(0))
        assertNull(contextLabel(-5))
    }

    @Test fun hintsSayReasoningAndContext() {
        assertEquals(listOf("raona", "400k"), modelHints("ca", ModelCaps(vision = true, reasoning = true, context = 400000)))
        assertEquals(listOf("reasons"), modelHints("en", ModelCaps(reasoning = true)))
        assertEquals(emptyList<String>(), modelHints("ca", ModelCaps(vision = true)))
        assertEquals(emptyList<String>(), modelHints("ca", null))
    }

    @Test fun modelNamesComeFromTheProviderNameField() {
        val meta = parseModelMeta("""{"names":{"hy4-flash":"Hy4.1 Flash","cloud/other":"Provider Name"}}""")
        assertEquals("Hy4.1 Flash", meta.names["hy4-flash"])
        assertEquals("Hy4.1 Flash", meta.name("cloud", "hy4-flash"))
        assertEquals("Provider Name", meta.name("cloud", "other"))
        assertEquals("Hy4.1 Flash", modelDisplayName(meta, "cloud/hy4-flash"))
        val providers = listOf(ProviderInfo(name = "cloud", key = "sí"))
        val models = mapOf("cloud" to listOf("hy4-flash"))
        assertEquals(setOf("cloud"), configuredModelChoices(providers, models, "hy4.1 flash", meta).keys)
    }

    @Test fun readsWherePicturesComeFrom() {
        assertEquals(ImagesSetting("model", "cloud", "gpt-image-1"),
            parseImagesSetting("""{"providers":[],"images":{"mode":"model","provider":"cloud","model":"gpt-image-1"}}"""))
        assertEquals(ImagesSetting("off"), parseImagesSetting("""{"images":{"mode":"off"}}"""))
        // Un mode desconegut es llegeix com l'automàtic.
        assertEquals(ImagesSetting("auto"), parseImagesSetting("""{"images":{"mode":"rar"}}"""))
        // Servidor antic: no en diu res.
        assertNull(parseImagesSetting("""{"providers":[{"name":"cloud"}]}"""))
        assertNull(parseImagesSetting(""))
    }

    @Test fun theImagesRowSaysTheSource() {
        assertEquals("Automàtic — servei gratuït", imagesSourceLabel("ca", ImagesSetting("auto")))
        assertEquals("Desactivades", imagesSourceLabel("ca", ImagesSetting("off")))
        assertEquals("cloud · GPT Image 1", imagesSourceLabel("ca", ImagesSetting("model", "cloud", "gpt-image-1")))
        assertEquals("", imagesSelection(ImagesSetting("auto")))
        assertEquals("off", imagesSelection(ImagesSetting("off")))
        assertEquals("cloud/gpt-image-1", imagesSelection(ImagesSetting("model", "cloud", "gpt-image-1")))
        assertFalse(imagesSelection(ImagesSetting("model")).isNotEmpty())
    }
}
