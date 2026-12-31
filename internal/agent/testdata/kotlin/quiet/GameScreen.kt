package com.barri.nit

/** Composable host for the scene and the HUD. */
class GameScreen(
    private val viewModel: GameViewModel,
) {
    fun onFrame(state: GameState) {
        show(state)
    }

    private fun show(state: GameState) {
        hud(state.lanternOil)
    }
}
