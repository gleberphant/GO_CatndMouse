package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type scenePlay struct {
	sceneBase
	camera rl.Camera2D
	player character
	stage  Stage
	level  int
	lose   bool
	record int
}

// ------------- LOAD  -------------
func (s *scenePlay) Load() {

	// load Stage
	rl.TraceLog(rl.LogDebug, "- loading Stage")
	switch s.level {
	case 0:
		s.stage.Load("map01", 2, 3)
	case 1:
		s.stage.Load("map02", 4, 16)
	case 2:
		s.stage.Load("map03", 8, 24)
	case 3:
		s.stage.Load("map04", 12, 32)
	default:
		s.stage.Load("map01", 8, 30)

	}

	// Load player
	rl.TraceLog(rl.LogDebug, "- loading Player")
	s.player.Load()
	s.player.color = rl.DarkBlue
	s.player.life = 100

	// Player start location
	s.player.box.X = float32((s.stage.maptile.numCols / 2) * s.stage.maptile.tileSize)
	s.player.box.Y = float32((s.stage.maptile.numRows / 2) * s.stage.maptile.tileSize)

	// set camera
	rl.TraceLog(rl.LogDebug, "- Setting Camera")
	s.camera = rl.Camera2D{
		Target: rl.Vector2{X: 0, Y: 0},
		Offset: rl.Vector2{
			X: float32(screenWidth) / 2,
			Y: float32(screenHeight) / 2},
		Rotation: 0.0,
		Zoom:     1.5,
	}

	// start running
	rl.TraceLog(rl.LogDebug, "- Start Play")
	s.running = true
	s.quit = false
	s.lose = false

}

// ------------- CONTROL  -------------
func (s *scenePlay) HandleEvents() {

	// control camera
	s.controlCamera(&s.camera)

	// control player
	s.controlPlayer(&s.player)

	// reset builds
	if rl.IsKeyPressed(rl.KeySpace) {
		for i := range s.stage.itens {
			for {
				s.stage.itens[i].RandomPosition(
					int32(s.stage.maptile.numCols),
					int32(s.stage.maptile.numRows))

				if s.stage.maptile.CheckCollision(s.stage.itens[i].box) == 0 {
					break
				}
			}
		}
	}

	// exit
	if rl.WindowShouldClose() {
		s.running = false
		s.quit = true
	}

	if rl.IsKeyPressed(rl.KeyEnter) {
		s.Winner()
		return
	}
}
func (s *scenePlay) Winner() {
	s.running = false
	s.lose = false
	s.quit = false
}
func (s *scenePlay) Lose() {
	s.running = false
	s.quit = false
	s.lose = true
	rl.WaitTime(0.5)
}

// ------------- UPDATE  -------------
func (s *scenePlay) UpdateScene() {
	// check victory conditions
	if s.player.life < 1 {
		s.Lose()
		return
	}
	if s.player.score-s.record >= s.stage.numItens {
		s.Winner()
		return
	}

	// update camera
	s.camera.Target.X = s.player.box.X
	s.camera.Target.Y = s.player.box.Y

	// set face direction
	s.player.Rotate()

	// move player
	if s.player.move {
		// move axis X
		s.player.MoveX()
		if s.stage.maptile.CheckCollision(s.player.box) == 1 {
			s.player.UndoX()
		}

		// move axis Y
		s.player.MoveY()
		if s.stage.maptile.CheckCollision(s.player.box) == 1 {
			s.player.UndoY()
		}
	}

	// update enemies - check collision and move
	for i := range s.stage.enemies {
		if !s.stage.enemies[i].dead {
			// check collision with player
			if s.stage.enemies[i].CheckCollision(&s.player) {
				s.stage.enemies[i].CollisionEffect(&s.player)
			}

			// enemy move
			s.stage.enemies[i].Rotate()

			// move Axis X
			s.stage.enemies[i].MoveX()
			if s.stage.maptile.CheckCollision(s.stage.enemies[i].box) == 1 {
				s.stage.enemies[i].UndoX()
				s.stage.enemies[i].velocity.X = -(s.stage.enemies[i].velocity.X)
			}
			// move Axis Y
			s.stage.enemies[i].MoveY()
			if s.stage.maptile.CheckCollision(s.stage.enemies[i].box) == 1 {
				s.stage.enemies[i].UndoY()
				s.stage.enemies[i].velocity.Y = -(s.stage.enemies[i].velocity.Y)
			}
		}
	}

	// update itens - check collision and actions
	for i := range s.stage.itens {
		if !s.stage.itens[i].dead {
			if s.stage.itens[i].CheckCollision(&s.player) {
				s.stage.itens[i].CollisionEffect(&s.player)
			}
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
	s.stage.maptile.Draw()

	//draw itens
	for i := range s.stage.itens {
		if !s.stage.itens[i].dead {
			s.stage.itens[i].Draw()
		}
	}

	// draw enemies
	for i := range s.stage.enemies {
		if !s.stage.enemies[i].dead {
			s.stage.enemies[i].Draw()
		}
	}

	// draw player
	s.player.Draw()

	rl.EndMode2D()

	// DRAW HUB
	// life bar
	rl.DrawText("VIDA:", 10, 10, 20, rl.Black)
	rl.DrawRectangleGradientH(
		70,
		10,
		int32(s.player.life)*2,
		15,
		rl.Orange,
		rl.Green)

	rl.DrawRectangleLines(
		70,
		10,
		200,
		15,
		rl.Black)
	// score points
	rl.DrawText(fmt.Sprintf("PONTOS:  %d", s.player.score), 10, 30, 20, rl.Black)
	// Current level
	rl.DrawText(fmt.Sprintf("FASE:\n  %d", s.level+1), screenWidth-120, 30, 40, rl.Black)

	// draw DEBUG UI
	rl.DrawText("DEBUGS", 5, screenHeight-50, 10, rl.Black)
	rl.DrawText("- + Zoom IN / - Zoom OUT", 15, screenHeight-40, 10, rl.DarkGray)
	rl.DrawText("- A/W/S/D to Rotate", 15, screenHeight-30, 10, rl.DarkGray)
	rl.DrawText(fmt.Sprintf("-- Player Action %d", s.player.action), 15, screenHeight-20, 10, rl.DarkGray)

	rl.EndDrawing()
}

func (s *scenePlay) DrawWinner() {

	rl.BeginDrawing()

	rl.DrawRectangle(
		50,
		180,
		430,
		160,
		rl.Color{R: 180, G: 180, B: 250, A: 100})
	rl.DrawText("YOU WIN:", 80, 200, 60, rl.Black)
	rl.DrawText("Go to NEXT LEVEL", 80, 280, 40, rl.Black)

	rl.EndDrawing()

}

func (s *scenePlay) EndScene() {
	s.record = s.player.score
}

func (s *scenePlay) Quit() bool {
	return s.quit
}

// -----------------------------------------

func (s *scenePlay) controlPlayer(targetPlayer *character) {

	targetPlayer.velocity = rl.Vector2Zero()

	if rl.IsKeyDown(rl.KeyW) {
		targetPlayer.velocity.Y += -1.0
	}
	if rl.IsKeyDown(rl.KeyS) {
		targetPlayer.velocity.Y += 1.0
	}
	if rl.IsKeyDown(rl.KeyA) {
		targetPlayer.velocity.X += -1.0
	}
	if rl.IsKeyDown(rl.KeyD) {
		targetPlayer.velocity.X += 1.0
	}

	// verifica se ha movimento, senão ação parado
	if targetPlayer.velocity != rl.Vector2Zero() {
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
