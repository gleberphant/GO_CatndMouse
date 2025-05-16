package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type scenePlay struct {
	running    bool
	camera     rl.Camera2D
	player     character
	itens      []item
	enemies    []character
	quit       bool
	numItens   int
	numEnemies int
}

func (s *scenePlay) isRunning() bool {
	return s.running
}

// ------------- SETUP  -------------
func (s *scenePlay) Setup() {
	// set game
	rl.SetTargetFPS(60)
	s.running = true
	s.quit = false

	// set player
	s.player.initChar()

	// set enemies
	s.numEnemies = 4
	s.enemies = make([]character, s.numEnemies)
	for i := range s.enemies {
		s.enemies[i].initChar()
		s.enemies[i].randomPosition()
	}

	// set itens
	s.numItens = 10
	s.itens = make([]item, s.numItens)
	for i := range s.itens {
		s.itens[i].initItem()
		s.itens[i].randomPosition()
	}

	// set camera
	s.camera = rl.Camera2D{
		Target: rl.Vector2{X: 0, Y: 0},
		Offset: rl.Vector2{
			X: float32(screenWidth) / 2,
			Y: float32(screenHeight) / 2},
		Rotation: 0.0,
		Zoom:     0.8,
	}

}

// ------------- CONTROL  -------------
func (s *scenePlay) HandleEvents() {

	// control camera
	s.controlCamera(&s.camera)

	// control player
	s.controlPlayer(&s.player)

	// reset builds
	if rl.IsKeyPressed(rl.KeySpace) {
		for i := range s.itens {
			s.itens[i].randomPosition()
		}
	}

	// exit
	if rl.WindowShouldClose() {
		s.running = false
		s.quit = true
	}

	if rl.IsKeyPressed(rl.KeyEnter) {
		s.running = false
		s.quit = false
	}
}

// ------------- UPDATE  -------------
func (s *scenePlay) UpdateScene() {
	// update camera
	s.camera.Target.X = s.player.box.X
	s.camera.Target.Y = s.player.box.Y

	// update player
	s.player.updateCharacter()

	// update enemies and check collision
	for i := range s.enemies {
		if !s.enemies[i].dead {
			s.enemies[i].checkCollision(&s.player)

			s.controlEnemy(&s.enemies[i])

			s.enemies[i].updateCharacter()
		}
	}

	// update itens and check collision itens
	for i := range s.itens {
		if !s.itens[i].dead {
			s.itens[i].checkCollision(&s.player)
		}
	}

}

// ------------- DRAW  -------------
func (s *scenePlay) DrawScene() {

	rl.BeginDrawing()

	rl.ClearBackground(rl.RayWhite)

	// draw stage
	rl.BeginMode2D(s.camera)

	// draw tile map
	rl.DrawRectangleLines(
		5,
		5,
		screenWidth-15,
		screenHeight-15,
		rl.Black)

	//draw itens
	for i := range s.itens {
		if !s.itens[i].dead {
			s.itens[i].drawItem()
		}
	}

	// draw enemies
	for i := range s.enemies {
		if !s.enemies[i].dead {
			s.enemies[i].drawCharacter()
		}
	}

	// draw player
	s.player.drawCharacter()

	rl.EndMode2D()

	// draw DEBUG UI
	rl.DrawText("DEBUGS CONTROLS:", 10, 10, 10, rl.Black)
	rl.DrawText("- + Zoom IN / - Zoom OUT", 20, 20, 10, rl.DarkGray)
	rl.DrawText("- A/W/S/D to Rotate", 20, 30, 10, rl.DarkGray)
	rl.DrawText(fmt.Sprintf("-- Player Action %d", s.player.action), 20, 40, 10, rl.DarkGray)

	rl.EndDrawing()
}

func (s *scenePlay) EndScene() {

}

func (s *scenePlay) Quit() bool {
	return s.quit
}

// -----------------------------------------
func (s *scenePlay) controlEnemy(targetEnemy *character) {
	targetEnemy.move = true

	if targetEnemy.box.X > float32(screenWidth) {
		targetEnemy.moveTarget.Y = -targetEnemy.moveTarget.Y
	} else if targetEnemy.box.X < float32(10) {
		targetEnemy.moveTarget.Y = -targetEnemy.moveTarget.Y
	}

	if targetEnemy.box.Y > float32(screenHeight) {
		targetEnemy.moveTarget.X = -targetEnemy.moveTarget.X
	} else if targetEnemy.box.Y < float32(10) {
		targetEnemy.moveTarget.X = -targetEnemy.moveTarget.X
	}

}

func (s *scenePlay) controlPlayer(targetPlayer *character) {

	targetPlayer.moveTarget = rl.Vector2Zero()

	if rl.IsKeyDown(rl.KeyW) {
		targetPlayer.moveTarget.X += -1.0
	}
	if rl.IsKeyDown(rl.KeyS) {
		targetPlayer.moveTarget.X += 1.0
	}
	if rl.IsKeyDown(rl.KeyA) {
		targetPlayer.moveTarget.Y += -1.0
	}
	if rl.IsKeyDown(rl.KeyD) {
		targetPlayer.moveTarget.Y += 1.0
	}

	// verifica se ha movimento, senão ação parado
	if targetPlayer.moveTarget != rl.Vector2Zero() {
		targetPlayer.action = ACTION_MOVE
		targetPlayer.move = true
	} else {
		targetPlayer.action = ACTION_IDLE
		targetPlayer.move = false
	}

}

func (s *scenePlay) controlCamera(targetCam *rl.Camera2D) {

	// offset
	if rl.IsKeyDown(rl.KeyUp) {
		targetCam.Offset.Y += 2
	}
	if rl.IsKeyDown(rl.KeyDown) {
		targetCam.Offset.Y -= 2
	}
	if rl.IsKeyDown(rl.KeyRight) {
		targetCam.Offset.X -= 2
	}
	if rl.IsKeyDown(rl.KeyLeft) {
		targetCam.Offset.X += 2
	}

	// zoom
	if rl.IsKeyDown(rl.KeyKpAdd) {
		targetCam.Zoom -= 0.01
	}
	if rl.IsKeyDown(rl.KeyKpSubtract) {
		targetCam.Zoom += 0.01
	}
}
