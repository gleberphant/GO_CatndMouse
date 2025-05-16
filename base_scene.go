package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type SCENE interface {
	Setup()
	HandleEvents()
	UpdateScene()
	DrawScene()
	EndScene()

	isRunning() bool
	Quit() bool
}

type sceneBase struct {
	running bool
	quit    bool
}

func (s *sceneBase) Setup() {
	s.running = true
	s.quit = false
}

func (s *sceneBase) HandleEvents() {

	if rl.WindowShouldClose() {
		s.running = false
		s.quit = true
	}

	if rl.IsKeyPressed(rl.KeyEnter) {
		s.running = false
		s.quit = false
	}

}

func (s *sceneBase) UpdateScene() {

}

func (s *sceneBase) DrawScene() {
	rl.BeginDrawing()

	rl.ClearBackground(rl.DarkGray)
	rl.DrawText("GO SNAKE:", 20, 100, 60, rl.White)
	rl.DrawText("ENTER TO PLAY ESC  TO QUIT", 20, 270, 40, rl.White)
	rl.EndDrawing()
}

func (s *sceneBase) EndScene() {

}

func (s *sceneBase) isRunning() bool {
	return s.running
}

func (s *sceneBase) Quit() bool {
	return s.quit
}

