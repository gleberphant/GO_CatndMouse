package main

import rl "github.com/gen2brain/raylib-go/raylib"

type sceneOver struct {
	running bool
	quit    bool
}

func (s *sceneOver) isRunning() bool {
	return s.running
}

func (s *sceneOver) Setup() {
	s.running = true
	s.quit = false
}

func (s *sceneOver) HandleEvents() {

	if rl.WindowShouldClose() {
		s.running = false
		s.quit = true
	}

	if rl.IsKeyPressed(rl.KeyEnter) {
		s.running = false
		s.quit = false
	}

}

func (s *sceneOver) UpdateScene() {

}

func (s *sceneOver) DrawScene() {
	rl.BeginDrawing()

	rl.ClearBackground(rl.Black)
	rl.DrawText("GAME OVER:", 20, 200, 60, rl.White)
	rl.DrawText("[ENTER] TO REPLAY [ESC] TO QUIT ", 20, 280, 40, rl.White)

	rl.EndDrawing()
}

func (s *sceneOver) EndScene() {

}

func (s *sceneOver) Quit() bool {
	return s.quit
}
