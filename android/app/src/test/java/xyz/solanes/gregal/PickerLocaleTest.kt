package xyz.solanes.gregal

import org.junit.Assert.*
import org.junit.Test

class PickerLocaleTest {
    @Test fun onlyServerConfirmedKeylessConnectionsAreListed() {
        val providers = parseProviders("""{"providers":[
          {"name":"halogen","has_api_key":false,"keyless_local":true},
          {"name":"other","has_api_key":false}
        ]}""")
        assertTrue(providers.none { it.hasKey() })
        val models = mapOf("halogen" to listOf("qwen", "flux"), "other" to listOf("qwen"))
        val meta = ModelMeta(kinds = mapOf("halogen/flux" to "image"))
        val choices = configuredModelChoices(providers, models, meta = meta)
        assertEquals(listOf("halogen/qwen"), choices.values.flatten().map { it.ref })
    }

    @Test fun authoritativeCredentialStatusWinsAndUnresolvedReferencesAreNotKeys() {
        val providers = parseProviders("""{"providers":[
          {"name":"disabled","key":"sí","has_api_key":false},
          {"name":"resolved","key":"${'$'}{DUMMY_TEST_ENV}","has_api_key":true},
          {"name":"unresolved","key":"${'$'}{DUMMY_TEST_ENV}"},
          {"name":"empty","key":""},
          {"name":"blank","key":"  "},
          {"name":"legacy","key":"sí"},
          {"name":"local","url":"http://localhost:8080","key":"(buida)"}
        ]}""")
        assertEquals(listOf("resolved", "legacy"), providers.filter { it.hasKey() }.map { it.name })
    }
}
