package com.barri.nit

/** World clock and balances for the night-time village simulation. */
data class GameState(
    val villagers: List<String>,
    var gameMinutes: Float = 43200f,
    var lanternOil: Int = 12,
) {
    /** One simulation step of the world clock. */
    fun tick(deltaMinutes: Float) {
        gameMinutes += deltaMinutes
    }
}
