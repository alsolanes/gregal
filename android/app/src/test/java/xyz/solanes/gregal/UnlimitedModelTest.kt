package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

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
}
