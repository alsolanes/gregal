package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

/** El mode autònom recomana un model sense límits només quan l'actual es paga per crida. */
class UnlimitedModelTest {
    private val models = mapOf(
        "zen" to listOf("glm-5.3-flash", "deepseek-v4.1-flash"),
        "strix" to listOf("qwen3-embedding-8b", "halogen-qwen3.8-flash-next"),
    )

    @Test fun suggestsTheLocalChatModelNotTheEmbeddings() {
        assertEquals("strix/halogen-qwen3.8-flash-next", pickUnlimitedModel(models, "zen/glm-5.3-flash", listOf("strix")))
    }

    @Test fun nothingWhenAlreadyUnlimitedOrNoneAvailable() {
        assertNull(pickUnlimitedModel(models, "strix/halogen-qwen3.8-flash-next", listOf("strix")))
        assertNull(pickUnlimitedModel(models, "zen/glm-5.3-flash", emptyList()))
    }

    @Test fun usesOnlyChatModelsEvenWhenTheProviderIsLocal() {
        val choices = mapOf("local" to listOf("flux2-klein-4b", "qwen-voice", "team/model"))
        val kinds = mapOf("local/qwen-voice" to "audio", "local/team/model" to "chat")
        assertEquals("local/team/model", pickUnlimitedModel(choices, "zen/paid", listOf("local"), ModelMeta(kinds)))
        assertNull(pickUnlimitedModel(choices, "zen/paid", listOf("local"), ModelMeta(kinds + ("local/team/model" to "image"))))
    }
}
