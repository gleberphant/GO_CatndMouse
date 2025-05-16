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

	for {

		if RunScene(new(sceneMenu)) {
			break
		}

		if RunScene(new(scenePlay)) {
			break
		}

		if RunScene(new(sceneOver)) {
			break
		}

	}

}
