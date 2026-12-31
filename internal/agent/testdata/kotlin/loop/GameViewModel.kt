package com.barri.nit

/** Bridges the world state, persistence and the UI. */
class GameViewModel(
    private val gameSerializer: GameSerializer,
    private val prefs: PrefsStore,
) {
    var state = GameState(listOf("Alba", "Bru"), gameMinutes = 720f)
        private set

    private var lastFrameMillis = 0L
    private var running = false

    fun start() {
        running = true
    }

    /** Called once per frame with the elapsed time. */
    fun tick(deltaMillis: Long) {
        if (deltaMillis <= 0L) return
        advance(deltaMillis)
        gameSerializer.save(state)
    }

    private fun advance(deltaMillis: Long) {
        state = state.copy(gameMinutes = state.gameMinutes + deltaMillis / 60000f)
    }

    fun pause() {
        running = false
    }
}
