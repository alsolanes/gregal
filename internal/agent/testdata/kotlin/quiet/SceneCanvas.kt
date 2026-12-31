package com.barri.nit

/** Draws the village scene. Keeps per-frame work allocation free. */
class SceneCanvas(
    private val skyline: Skyline,
) {
    fun render(canvas: Canvas, state: GameState) {
        canvas.drawColor(0xFF101828.toInt())
        skyline.draw(canvas, state.gameMinutes)
        drawLanterns(canvas)
    }

    private fun drawLanterns(canvas: Canvas) {
        canvas.drawRect(0f, 640f, 96f, 720f, lanternPaint)
    }
}
