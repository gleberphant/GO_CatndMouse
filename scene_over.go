package main

import rl "github.com/gen2brain/raylib-go/raylib"

type sceneOver struct {
}

func (s *sceneOver) DrawScene() {
	rl.BeginDrawing()
	rl.ClearBackground(rl.Black)
	rl.DrawText("GO SNAKE:", 20, 200, 60, rl.White)
	rl.DrawText("PRESS ENTER TO REPLAY ", 20, 270, 40, rl.White)

	rl.EndDrawing()
}

func (s *sceneOver) Run() bool {

	for !rl.WindowShouldClose() {

		s.DrawScene()

		if rl.IsKeyPressed(rl.KeyEnter) {
			return true
		}
	}

	return false
}

// todo
