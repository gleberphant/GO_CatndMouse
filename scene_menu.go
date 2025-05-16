package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type sceneMenu struct {
	running bool
	quit    bool
}

func (s *sceneMenu) isRunning() bool {
	return s.running
}

func (s *sceneMenu) Setup() {
	s.running = true
	s.quit = false
}

func (s *sceneMenu) HandleEvents() {

	if rl.WindowShouldClose() {
		s.running = false
		s.quit = true
	}

	if rl.IsKeyPressed(rl.KeyEnter) {
		s.running = false
		s.quit = false
	}

}

func (s *sceneMenu) UpdateScene() {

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

func (s *sceneMenu) EndScene() {

}

func (s *sceneMenu) Quit() bool {
	return s.quit
}
