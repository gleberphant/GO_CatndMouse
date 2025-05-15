/* TODO
- CRIAR MAP TILE
- CHECAR COLISÃO COM ITENS
*/

package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var (
	screenWidth  int32 = 800
	screenHeight int32 = 600
	numItens     int   = 10
	numEnemies   int   = 3
)

const (
	ACTION_IDLE   = 0
	ACTION_MOVE   = 1
	ACTION_ATTACK = 2
)

func main() {
	rl.InitWindow(screenWidth, screenHeight, "GO GAME RAY LIB")

	defer rl.CloseWindow()

	var player character
	player.initChar()

	enemies := make([]character, numEnemies)
	for i := range enemies {
		enemies[i].initChar()
		enemies[i].randomPosition()
	}

	itens := make([]item, numItens)
	for i := range itens {
		itens[i].initItem()
		itens[i].randomPosition()
	}

	camera := rl.Camera2D{}

	camera.Target = rl.NewVector2(float32(0), float32(0))
	camera.Offset = rl.NewVector2(float32(0), float32(0))
	camera.Rotation = 0.0
	camera.Zoom = 1.0

	rl.SetTargetFPS(60)

	for !rl.WindowShouldClose() {
		// ------------- HANDLE EVENTS -------------

		/// control camera
		controlCamera(&camera)

		/// control player
		controlPlayer(&player)

		/// reset builds
		if rl.IsKeyPressed(rl.KeySpace) {
			for i := range itens {
				itens[i].randomPosition()
			}
		}

		//------------- UPDATE SCENE -------------
		// update camera
		updateCam(&camera, &player)

		/// update player
		player.updateCharacter()

		// update enemies and check collision
		for i := range enemies {
			controlEnemy(&enemies[i])
			enemies[i].updateCharacter()

		}

		// update itens and check collision itens

		// ------------- DRAW  -------------
		rl.BeginDrawing()

		rl.ClearBackground(rl.RayWhite)

		// draw scenario
		rl.BeginMode2D(camera)

		// draw tile map
		rl.DrawRectangleLines(
			5,
			5,
			screenWidth-15,
			screenHeight-15,
			rl.Black)

		//draw itens
		for i := range numItens {
			itens[i].drawItem()
		}

		// draw enemies
		for i := range enemies {
			enemies[i].drawCharacter()
		}

		// draw player
		player.drawCharacter()

		rl.EndMode2D()

		// draw DEBUG UI
		rl.DrawText("DEBUGS CONTROLS:", 10, 10, 10, rl.Black)
		rl.DrawText("- + Zoom IN / - Zoom OUT", 20, 20, 10, rl.DarkGray)
		rl.DrawText("- A/W/S/D to Rotate", 20, 30, 10, rl.DarkGray)
		rl.DrawText(fmt.Sprintf("-- Player Action %d", player.action), 20, 40, 10, rl.DarkGray)

		rl.EndDrawing()
	}
}
