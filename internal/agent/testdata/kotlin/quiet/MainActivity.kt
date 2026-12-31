package com.barri.nit

/** Entry point. Restores the last world on cold start. */
class MainActivity {
    fun onCreate(savedInstanceState: Bundle?) {
        restoreLastWorld()
    }

    private fun restoreLastWorld() {
        val state = GameSerializer().restore(SAVED_JSON)
        GameScreen(GameViewModel(GameSerializer(), PrefsStore())).show(state)
    }
}
