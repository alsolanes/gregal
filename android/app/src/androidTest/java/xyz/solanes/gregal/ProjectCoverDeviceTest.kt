package xyz.solanes.gregal

import androidx.test.core.app.ActivityScenario
import androidx.activity.ComponentActivity
import android.view.ViewGroup
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.runBlocking
import org.junit.Test

class ProjectCoverDeviceTest {
    @Test fun offlineStylesAndNoScripts() {

        val html = """<link rel="stylesheet" href="style.css"><body><div></div>
            <script>document.body.innerHTML=""</script></body>"""
        val files = mapOf("index.html" to html.toByteArray(),
            "style.css" to "body {margin:0} div {height:60px;background:#ff0000}".toByteArray())
        ActivityScenario.launch(ComponentActivity::class.java).use { scenario ->
            lateinit var host: ViewGroup
            scenario.onActivity { host = it.window.decorView as ViewGroup }
            val image = runBlocking(Dispatchers.Main) { renderCover(host, files) }
            checkNotNull(image) { "blank capture" }
            check(image.getPixel(12,12) == android.graphics.Color.RED) { "pixel " + image.getPixel(12,12) }
        }
    }
}
