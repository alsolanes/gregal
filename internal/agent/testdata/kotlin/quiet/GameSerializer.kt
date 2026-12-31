package com.barri.nit

import org.json.JSONObject

/** Serializes the world state; never rewrites existing serialized keys. */
class GameSerializer {
    fun save(state: GameState): JSONObject = JSONObject()
        .put("minutes", state.gameMinutes)
        .put("lantern_oil", state.lanternOil)

    fun restore(raw: JSONObject): GameState = GameState(
        villagers = listOf("Alba", "Bru"),
        gameMinutes = raw.optDouble("minutes").toFloat(),
        lanternOil = raw.optInt("lantern_oil"),
    )
}
