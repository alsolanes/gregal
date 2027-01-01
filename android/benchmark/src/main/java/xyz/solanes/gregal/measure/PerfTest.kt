package xyz.solanes.gregal.measure

import android.content.Intent
import androidx.benchmark.macro.*
import androidx.benchmark.macro.junit4.BaselineProfileRule
import androidx.benchmark.macro.junit4.MacrobenchmarkRule
import androidx.test.uiautomator.By
import androidx.test.uiautomator.Until
import org.junit.Rule
import org.junit.Test

private const val APP = "xyz.solanes.gregal.vents.perf"

private fun MacrobenchmarkScope.chat() {
    startActivityAndWait(Intent().setClassName(APP, "xyz.solanes.gregal.ChatPerfActivity"))
    check(device.wait(Until.hasObject(By.text("Pregunta 0")), 8_000))
}

private fun MacrobenchmarkScope.scroll() {
    val x = device.displayWidth / 2
    val y = device.displayHeight
    repeat(3) { device.swipe(x, y * 2 / 3, x, y / 4, 20) }
    device.waitForIdle()
}

class ProfileTest {
    @get:Rule val profile = BaselineProfileRule()

    @Test fun startupAndChat() = profile.collect(packageName = APP, maxIterations = 5) {
        pressHome()
        startActivityAndWait()
        chat()
        scroll()
    }
}

class PerfTest {
    @get:Rule val benchmark = MacrobenchmarkRule()

    @Test fun startup() = benchmark.measureRepeated(
        packageName = APP, metrics = listOf(StartupTimingMetric()),
        compilationMode = CompilationMode.None(), startupMode = StartupMode.COLD,
        iterations = 5, setupBlock = { pressHome() }
    ) { startActivityAndWait() }

    @Test fun chatScroll() = benchmark.measureRepeated(
        packageName = APP, metrics = listOf(FrameTimingMetric()),
        compilationMode = CompilationMode.None(), iterations = 5,
        setupBlock = { killProcess(); chat() }
    ) { scroll() }
}
