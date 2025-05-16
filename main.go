/* TODO
- CRIAR MAP TILE
- CHECAR COLISÃO COM ITENS
*/

package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

var (
	screenWidth  int32 = 800
	screenHeight int32 = 600
)

func main() {

	rl.InitWindow(screenWidth, screenHeight, "GO GAME RAY LIB")
	defer rl.CloseWindow()
	rl.SetTraceLogLevel(rl.LogDebug)
	for {

		rl.TraceLog(rl.LogDebug, "MENU")
		if RunScene(new(sceneMenu)) {
			break
		}

		rl.TraceLog(rl.LogDebug, "GAME PLAY")
		if RunScene(new(scenePlay)) {
			break
		}
		
		rl.TraceLog(rl.LogDebug, "GAME OVER")
		if RunScene(new(sceneOver)) {
			break
		}

	}

}
