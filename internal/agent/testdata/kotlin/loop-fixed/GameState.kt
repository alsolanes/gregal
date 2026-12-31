package com.barri.nit

/** World clock and balances for the night-time village simulation. */
data class GameState(
    val villagers: List<String>,
    var gameMinutes: Long = 720,
    var lanternOil: Int = 12,
) {
    /** One simulation step of the world clock. */
    fun tick(deltaMinutes: Long) {
        gameMinutes += deltaMinutes
    }
}
