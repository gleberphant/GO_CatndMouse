package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type sceneMenu struct {
	sceneBase
}

func (s *sceneMenu) DrawScene() {
	rl.BeginDrawing()

	rl.ClearBackground(rl.Black)
	rl.DrawText("GO SNAKE:", 20, 100, 60, rl.White)
	rl.DrawText("", 20, 200, 60, rl.White)
	rl.DrawText("- PRESS ENTER TO PLAY ", 20, 270, 40, rl.White)
	rl.DrawText("- PRESS  ESC  TO QUIT ", 20, 310, 40, rl.White)

	rl.EndDrawing()
}
