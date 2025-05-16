package main

import rl "github.com/gen2brain/raylib-go/raylib"

type sceneOver struct {
	sceneBase
}


func (s *sceneOver) DrawScene() {
	rl.BeginDrawing()

	rl.ClearBackground(rl.Black)
	rl.DrawText("GAME OVER:", 20, 200, 60, rl.White)
	rl.DrawText("[ENTER] TO REPLAY [ESC] TO QUIT ", 20, 280, 40, rl.White)

	rl.EndDrawing()
}
