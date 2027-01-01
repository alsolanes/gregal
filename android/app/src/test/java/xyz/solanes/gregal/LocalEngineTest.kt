package xyz.solanes.gregal

import org.junit.Assert.*
import org.junit.Test
import java.nio.file.Files

class LocalEngineTest {
    private val url = "https://github.com/alsolanes/gregal/releases/download/v2.1.118/"
    private val hash = "a".repeat(64)
    private fun entry(name: String) = """{"downloadUrl":"$url$name.apk","sizeBytes":123,"sha256":"$hash"}"""
    private val json = """{"versionCode":424,"versionName":"2.1.118-vents","downloadUrl":"${url}full.apk",
        "apks":{"x86_64":${entry("full-x86")}},"client":${entry("client")},
        "engines":{"x86_64":${entry("Gregal-engine-x86_64")}}}"""
    private val abis = listOf("x86_64")

    @Test fun otaPreservesInstalledCapabilities() {
        assertEquals(url + "full-x86.apk", parseUpdateText(json, abis).downloadUrl)
        assertEquals(url + "full-x86.apk", parseGregalUpdate(json, abis, false).downloadUrl)
        assertEquals(url + "client.apk", parseGregalUpdate(json, abis, true).downloadUrl)
        assertEquals(url + "full.apk", parseGregalUpdate(json.replace("424", "423"), abis, true).downloadUrl)
        assertTrue(runCatching { parseGregalUpdate(json.replace("client", "missing"), abis, true) }.isFailure)
        val cache = Files.createTempDirectory("gregal").toFile()
        try {
            desaCache(cache, json, 1000)
            assertEquals(url + "client.apk", llegeixCache(cache, 2000, abis, true)?.downloadUrl)
            assertEquals(url + "full-x86.apk", llegeixCache(cache, 2000, abis, false)?.downloadUrl)
        } finally { cache.deleteRecursively() }
    }

    @Test fun engineMustMatchInstalledBuild() {
        fun read(data: String) = engineAsset(data, "2.1.118-vents", 424, "x86_64")
        assertEquals(hash, read(json).sha256)
        for (invalid in listOf(json.replace("424", "425"), json.replace("118", "119"),
            json.replace(hash, "bad"), json.replace("github.com", "other.example"),
            json.replace("x86_64", "arm64-v8a"), json.replace("123", "-1"))) {
            assertTrue(runCatching { read(invalid) }.isFailure)
        }
    }
}
