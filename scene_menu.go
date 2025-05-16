package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type sceneMenu struct {
	// running bool
}

func (s *sceneMenu) DrawScene() {
	rl.BeginDrawing()

	rl.ClearBackground(rl.Black)

	rl.DrawText("GO SNAKE:", 20, 40, 60, rl.White)
	rl.DrawText("-> PLAY", 20, 120, 60, rl.White)

	rl.EndDrawing()
}

func (s *sceneMenu) Run() bool {

	for !rl.WindowShouldClose() {

		s.DrawScene()

		if rl.IsKeyPressed(rl.KeyEnter) {
			return true
		}
	}
	return false
}

// todo
