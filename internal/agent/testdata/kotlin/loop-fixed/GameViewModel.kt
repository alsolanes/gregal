package com.barri.nit

/** Bridges the world state, persistence and the UI. */
class GameViewModel(
    private val gameSerializer: GameSerializer,
    private val prefs: PrefsStore,
) {
    var state = GameState(listOf("Alba", "Bru"), gameMinutes = 720L)
        private set

    private var lastFrameMillis = 0L
    private var running = false
    private var dirty = false

    fun start() {
        running = true
    }

    /** Called once per frame with the elapsed time. */
    fun tick(deltaMillis: Long) {
        if (deltaMillis <= 0L) return
        advance(deltaMillis)
        dirty = true
    }

    private fun advance(deltaMillis: Long) {
        state = state.copy(gameMinutes = state.gameMinutes + deltaMillis / 60000L)
    }

    /** Checkpoints on lifecycle transitions, not on the drawing path. */
    fun pause() {
        running = false
        if (dirty) {
            gameSerializer.save(state)
            dirty = false
        }
    }
}
