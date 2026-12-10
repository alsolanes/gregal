package xyz.solanes.gregal
import xyz.solanes.gregal.ui.*
import xyz.solanes.gregal.data.*
import xyz.solanes.gregal.state.*

import android.graphics.Bitmap
import android.graphics.Canvas
import android.graphics.Path
import androidx.core.content.res.ResourcesCompat
import androidx.test.core.app.ApplicationProvider
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.annotation.Config
import org.robolectric.annotation.GraphicsMode
import java.io.File

/**
 * Les dues icones de l'app (Gregal i Gregal Vents) tal com les retalla el
 * llançador: cercle i quadrat arrodonit, a 192 px. Captures a `build/icons/`.
 * Serveix per veure que es distingeixen d'un cop d'ull.
 */
@RunWith(RobolectricTestRunner::class)
@Config(sdk = [34], qualifiers = "w360dp-h780dp-xhdpi")
@GraphicsMode(GraphicsMode.Mode.NATIVE)
class IconLookTest {
    private val app = ApplicationProvider.getApplicationContext<android.app.Application>()

    private fun draw(icon: Int, name: String, mask: (Canvas, Float) -> Unit) {
        val size = 192
        val bmp = Bitmap.createBitmap(size, size, Bitmap.Config.ARGB_8888)
        val c = Canvas(bmp)
        c.drawColor(android.graphics.Color.WHITE)
        val d = ResourcesCompat.getDrawable(app.resources, icon, null)!!
        d.setBounds(0, 0, size, size)
        mask(c, size.toFloat())
        d.draw(c)
        File("build/icons/$name.png").also { it.parentFile?.mkdirs() }.outputStream()
            .use { bmp.compress(Bitmap.CompressFormat.PNG, 100, it) }
    }

    // El llançador només ensenya els 72 dp centrals dels 108 de la icona adaptativa.
    private fun circle(c: Canvas, s: Float) {
        val r = s * 72f / 108f / 2
        c.clipPath(Path().apply { addCircle(s / 2, s / 2, r, Path.Direction.CW) })
    }

    private fun squircle(c: Canvas, s: Float) {
        val side = s * 72f / 108f
        val o = (s - side) / 2
        c.clipPath(Path().apply { addRoundRect(o, o, o + side, o + side, side * 0.22f, side * 0.22f, Path.Direction.CW) })
    }

    @Test fun gregalCercle() = draw(R.mipmap.ic_gregal, "gregal-cercle", ::circle)

    @Test fun ventsCercle() = draw(R.mipmap.ic_gregal_vents, "vents-cercle", ::circle)

    @Test fun ventsQuadrat() = draw(R.mipmap.ic_gregal_vents, "vents-quadrat", ::squircle)
}
