package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type SCENE interface {
	Load()
	HandleEvents()
	UpdateScene()
	DrawScene()
	EndScene()

	isRunning() bool
	ShouldQuit() bool
}

type SceneBase struct {
	running bool
	quit    bool
}

func (s *SceneBase) Load() {
	s.running = true
	s.quit = false
}

func (s *SceneBase) HandleEvents() {

	if rl.WindowShouldClose() {
		s.running = false
		s.quit = true
	}

	if rl.IsKeyPressed(rl.KeyEnter) {
		s.running = false
		s.quit = false
	}

}

func (s *SceneBase) UpdateScene() {

}

func (s *SceneBase) DrawScene() {
	rl.BeginDrawing()

	rl.ClearBackground(rl.DarkGray)
	rl.DrawText("GO SNAKE:", 20, 100, 60, rl.White)
	rl.DrawText("ENTER TO PLAY ESC  TO QUIT", 20, 270, 40, rl.White)
	rl.EndDrawing()
}

func (s *SceneBase) EndScene() {

}

func (s *SceneBase) isRunning() bool {
	return s.running
}

func (s *SceneBase) ShouldQuit() bool {
	return s.quit
}
