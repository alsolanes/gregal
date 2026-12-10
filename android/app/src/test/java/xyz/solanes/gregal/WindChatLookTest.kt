package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.app.Application
import androidx.compose.ui.unit.IntRect
import androidx.compose.ui.unit.dp
import androidx.test.core.app.ApplicationProvider
import org.json.JSONObject
import org.junit.Assert.*
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import java.io.File

/** Fons, bombolles i text dels xats dels vents; la foto retallada; «Treballa sol». */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
class WindChatLookTest {

    @Test fun elFonsDelVentManaSobreElDeTots() {
        val look = ChatLook(wallpaper = "marea", perWind = mapOf("xaloc" to "nit"))
        assertEquals("nit", ChatLooks.wallpaperFor(look, "xaloc"))
        assertEquals("marea", ChatLooks.wallpaperFor(look, "garbi"))
        assertEquals("marea", ChatLooks.wallpaperFor(look, null))
        // Un id desconegut (d'una versió més nova, o tocat a mà) no pinta res estrany.
        assertEquals("marea", ChatLooks.wallpaperFor(look.copy(perWind = mapOf("xaloc" to "llamps")), "xaloc"))
        assertEquals("none", ChatLooks.wallpaperFor(ChatLook(wallpaper = "llamps"), "xaloc"))
    }

    @Test fun posarITreureElFonsDUnVent() {
        val base = ChatLook(wallpaper = "alba")
        val own = ChatLooks.withWindWallpaper(base, "xaloc", "photo")
        assertEquals("photo", ChatLooks.wallpaperFor(own, "xaloc"))
        assertTrue(ChatLooks.photoIsOwn(own, "xaloc"))
        assertFalse(ChatLooks.photoIsOwn(own, "garbi"))
        val back = ChatLooks.withWindWallpaper(own, "xaloc", "")
        assertEquals("alba", ChatLooks.wallpaperFor(back, "xaloc"))
        assertTrue(back.perWind.isEmpty())
        // «Cap» per a un sol vent és una tria seva, no tornar al de tots.
        assertEquals("none", ChatLooks.wallpaperFor(ChatLooks.withWindWallpaper(base, "xaloc", "none"), "xaloc"))
    }

    @Test fun elsFonsPerVentViatgenEnJsonIElsDolentsEsDescarten() {
        val map = mapOf("xaloc" to "nit", "garbi" to "photo")
        assertEquals(map, ChatLooks.decodePerWind(ChatLooks.encodePerWind(map)))
        assertEquals(mapOf("a" to "sorra"), ChatLooks.decodePerWind("""{"a":"sorra","b":"llamps","c":3}"""))
        assertTrue(ChatLooks.decodePerWind("no és json").isEmpty())
        assertTrue(ChatLooks.decodePerWind(null).isEmpty())
    }

    @Test fun sanitizeDeixaValorsConeguts() {
        val s = ChatLooks.sanitize(ChatLook("llamps", veil = 3f, bubbles = "neó", text = "enorme", perWind = mapOf("x" to "?", "y" to "nit")))
        assertEquals(ChatLook("none", 0.9f, "suau", "normal", false, mapOf("y" to "nit")), s)
        assertEquals(ChatLooks.DEFAULT_VEIL, ChatLooks.clampVeil(Float.NaN), 0f)
        assertEquals(0.2f, ChatLooks.clampVeil(0f), 0f)
    }

    @Test fun midaDelTextIAireEntreMissatges() {
        assertTrue(ChatLooks.textScale("petita") < 1f)
        assertEquals(1f, ChatLooks.textScale("normal"), 0f)
        assertTrue(ChatLooks.textScale("gran") > 1f)
        assertEquals(0.dp, chatRowGap(0, firstOfRun = true, dense = false))
        assertEquals(GregalChat.gapBetween, chatRowGap(3, firstOfRun = true, dense = false))
        assertEquals(GregalChat.gapInRun, chatRowGap(3, firstOfRun = false, dense = false))
        assertTrue(chatRowGap(3, true, dense = true) < GregalChat.gapBetween)
        assertTrue(chatRowGap(3, false, dense = true) < GregalChat.gapInRun)
    }

    @Test fun laFotoDeFonsNoSurtDeLaCarpeta() {
        val dir = File("/data/app")
        assertEquals(File(dir, "chat-wallpapers/all.jpg"), ChatLooks.photoFile(dir, null))
        val f = ChatLooks.photoFile(dir, "../../etc/passwd")
        assertEquals(File(dir, "chat-wallpapers"), f.parentFile)
        assertFalse(f.name.contains("/") || f.name.contains(".."))
    }

    @Test fun lesPreferenciesEsDesenIEsTornenALlegir() {
        val app = ApplicationProvider.getApplicationContext<Application>()
        val prefs = Prefs(app)
        assertEquals(ChatLook(), prefs.chatLook)
        assertTrue(prefs.windAutonomous.isEmpty())
        val look = ChatLook("posta", 0.7f, "color", "gran", true, mapOf("xaloc" to "photo"))
        prefs.chatLook = look
        prefs.windAutonomous = setOf("xaloc")
        val again = Prefs(app)
        assertEquals(look, again.chatLook)
        assertEquals(setOf("xaloc"), again.windAutonomous)
    }

    @Test fun treballaSolEsPerVentINomesViatjaQuanHiEs() {
        val on = WindAutonomy.toggle(emptySet(), "xaloc", true)
        assertTrue(WindAutonomy.isOn(on, "xaloc"))
        assertFalse(WindAutonomy.isOn(on, "garbi"))
        assertFalse(WindAutonomy.isOn(WindAutonomy.toggle(on, "xaloc", false), "xaloc"))
        assertTrue(JSONObject(WindRequests.chat("xaloc", "fes la web", autonomous = true)).getBoolean("autonomous"))
        // Un servidor vell rebutja camps que no coneix: si no treballa sol, no s'envia.
        assertFalse(JSONObject(WindRequests.chat("xaloc", "hola")).has("autonomous"))
    }

    @Test fun laFotoDelVentArribaAlCatàleg() {
        val raw = """{"winds":[{"id":"xaloc","name":"Xaloc","color":"#EFA68F","role":"r","photo":"/api/winds/photo?wind=xaloc&v=12"},{"id":"garbi","name":"Garbí","color":"#8193FF","role":"r"}]}"""
        val ws = Wind.parse(raw)
        assertEquals("/api/winds/photo?wind=xaloc&v=12", ws[0].photo)
        assertEquals("", ws[1].photo)
    }

    @Test fun elRetallQuadratCobreixIRespectaElsLimits() {
        // Una foto apaïsada de 2000×1000 en un quadrat de 500 px: cobrir vol escala 0,5.
        val st0 = SquareCrop.clamp(2000, 1000, 500f, CropState(0f, 0f, 0f))
        assertEquals(0.5f, st0.scale, 1e-4f)
        // Centrada: el quadrat del mig.
        assertEquals(IntRect(500, 0, 1500, 1000), SquareCrop.rect(2000, 1000, 500f, st0))
        // Arrossegada del tot a la dreta: el quadrat de l'esquerra, sense forats.
        val left = SquareCrop.clamp(2000, 1000, 500f, CropState(0.5f, 10_000f, 0f))
        assertEquals(IntRect(0, 0, 1000, 1000), SquareCrop.rect(2000, 1000, 500f, left))
        // Apropada el doble: un quadrat de 500 px de la imatge, i mai més de 5 vegades.
        val zoom = SquareCrop.clamp(2000, 1000, 500f, CropState(1f, 0f, 0f))
        assertEquals(500, SquareCrop.rect(2000, 1000, 500f, zoom).width)
        assertEquals(2.5f, SquareCrop.clamp(2000, 1000, 500f, CropState(100f, 0f, 0f)).scale, 1e-4f)
        // Mai menys que cobrir: allunyar no deixa marges negres.
        assertEquals(0.5f, SquareCrop.clamp(2000, 1000, 500f, CropState(0.1f, 0f, 0f)).scale, 1e-4f)
        val r = SquareCrop.rect(1000, 3000, 360f, SquareCrop.clamp(1000, 3000, 360f, CropState(0f, -5f, 99_999f)))
        assertTrue(r.left >= 0 && r.top >= 0 && r.right <= 1000 && r.bottom <= 3000 && r.width == r.height)
    }
}
