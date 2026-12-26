package xyz.solanes.gregal

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode

@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34])
@GraphicsMode(GraphicsMode.Mode.NATIVE)
class StudioWindTest {
    @Test fun portraitsAndMotionSheetsFollowTheSelectedColour() {
        val resources = org.robolectric.RuntimeEnvironment.getApplication().resources
        val names = listOf("gregal", "tramuntana", "mestral", "xaloc", "ponent", "marinada", "migjorn", "llevant")
        for (name in names) for (suffix in listOf("", "_motion")) {
            val resource = "plush_$name$suffix"
            val id = R.drawable::class.java.getField(resource).getInt(null)
            val bitmap = android.graphics.BitmapFactory.decodeResource(resources, id)
            val pixels = IntArray(bitmap.width * bitmap.height)
            bitmap.getPixels(pixels, 0, bitmap.width, 0, 0, bitmap.width, bitmap.height)
            val red = pixels.clone()
            tintStudioPixels(red, name, 0xffee2020.toInt())
            tintStudioPixels(pixels, name, 0xff2020ee.toInt())
            val changed = pixels.indices.count { (pixels[it] and 255) - (red[it] and 255) > 60 }
            assertTrue("$resource changed only $changed of ${pixels.size} pixels", changed > pixels.size / 5)
        }
    }

    @Test fun changingColourPreservesShadingAlphaEyesAndProps() {
        val original = intArrayOf(0x8096c4ff.toInt(), 0xff4b6280.toInt(), 0xff191919.toInt(), 0xffffffff.toInt(), 0)
        val blue = original.clone()
        val green = original.clone()
        tintStudioPixels(blue, "gregal", 0xff2060ff.toInt())
        tintStudioPixels(green, "gregal", 0xff20ff60.toInt())
        assertEquals(0x802060ff.toInt(), blue[0])
        assertEquals(0x8020ff60.toInt(), green[0])
        assertTrue((blue[1] and 255) in 125..130)
        assertEquals(original.drop(2), blue.drop(2))
        val crown = intArrayOf(0xffaeaee7.toInt())
        tintStudioPixels(crown, "gregal", 0xff20bd96.toInt())
        assertTrue(android.graphics.Color.green(crown[0]) > android.graphics.Color.blue(crown[0]))
        val bulb = intArrayOf(0xffffd722.toInt())
        tintStudioPixels(bulb, "tramuntana", 0xff2060ff.toInt())
        assertEquals(0xffffd722.toInt(), bulb[0])
    }
}
