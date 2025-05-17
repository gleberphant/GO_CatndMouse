package main

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type scenePlay struct {
	sceneBase
	camera     rl.Camera2D
	player     character
	itens      []item
	enemies    []character
	maptile    MapTile
	numItens   int
	numEnemies int
}

// ------------- SETUP  -------------
func (s *scenePlay) Setup() {
	// set game
	rl.TraceLog(rl.LogDebug, "- Setting Game")
	rl.SetTargetFPS(60)
	s.running = true
	s.quit = false

	// set Maptile
	rl.TraceLog(rl.LogDebug, "- loading MapTile")
	//s.maptile.LoadEmpty(int(screenWidth)/32, int(screenHeight)/32, 32)
	s.maptile.Load("map01.map")

	// set player
	rl.TraceLog(rl.LogDebug, "- loading Player")
	s.player.Load()
	s.player.box.X = float32((s.maptile.numCols / 2) * s.maptile.tileSize)
	s.player.box.Y = float32((s.maptile.numRows / 2) * s.maptile.tileSize)
	s.player.life = 100
	s.player.color = rl.Red

	// set enemies
	rl.TraceLog(rl.LogDebug, "- loading Enemies")
	s.numEnemies = 4
	s.enemies = make([]character, s.numEnemies)
	for i := range s.enemies {
		s.enemies[i].Load()

		for {
			s.enemies[i].RandomPosition(
				int32(s.maptile.sizeX),
				int32(s.maptile.sizeY))

			if s.maptile.CheckCollision(s.enemies[i].box) != 1 {
				break
			}
		}

		s.enemies[i].moveTarget = rl.Vector2{X: 1.0, Y: 1.0}

	}

	// set itens
	rl.TraceLog(rl.LogDebug, "- loading Itens")
	s.numItens = 10
	s.itens = make([]item, s.numItens)
	for i := range s.itens {
		s.itens[i].Load()

		for {
			s.itens[i].RandomPosition(
				int32(s.maptile.sizeX),
				int32(s.maptile.sizeY))

			if s.maptile.CheckCollision(s.itens[i].box) != 1 {
				break
			}
		}

	}

	// set camera
	rl.TraceLog(rl.LogDebug, "- Setting Camera")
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
			for {
				s.itens[i].RandomPosition(
					int32(s.maptile.sizeX),
					int32(s.maptile.sizeY))

				if s.maptile.CheckCollision(s.itens[i].box) != 1 {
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
		s.running = false
		s.quit = false
	}
}

// ------------- UPDATE  -------------
func (s *scenePlay) UpdateScene() {
	// check player life
	if s.player.life < 1 {
		s.running = false
		s.quit = false

		rl.WaitTime(1)
	}

	// update camera
	s.camera.Target.X = s.player.box.X
	s.camera.Target.Y = s.player.box.Y

	// update player
	s.player.Move()

	// check collision wall
	if s.maptile.CheckCollision(s.player.box) == 1 {

		s.player.UndoMove()
	}

	// update enemies - check collision and move
	for i := range s.enemies {
		if !s.enemies[i].dead {

			if s.enemies[i].CheckCollision(&s.player) {

				s.enemies[i].CollisionEffect(&s.player)

			}

			s.enemies[i].move = true
			s.enemies[i].Move()

			// check collision wall
			if s.maptile.CheckCollision(s.enemies[i].box) == 1 {

				s.enemies[i].UndoMove()
				newTargetX, newTargetY := -s.enemies[i].moveTarget.Y, s.enemies[i].moveTarget.X

				s.enemies[i].moveTarget.X = newTargetX
				s.enemies[i].moveTarget.Y = newTargetY

			}

		}
	}

	// update itens - check collision and actions
	for i := range s.itens {
		if !s.itens[i].dead {

			if s.itens[i].CheckCollision(&s.player) {
				s.itens[i].CollisionEffect(&s.player)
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
	s.maptile.Draw()

	//draw itens
	for i := range s.itens {
		if !s.itens[i].dead {
			s.itens[i].Draw()
		}
	}

	// draw enemies
	for i := range s.enemies {
		if !s.enemies[i].dead {
			s.enemies[i].Draw()
		}
	}

	// draw player
	s.player.Draw()

	rl.EndMode2D()

	// draw HUD
	// life bar

	rl.DrawText(fmt.Sprintf("VIDA:  %d", s.player.life), 10, 10, 20, rl.Black)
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

	rl.DrawText(fmt.Sprintf("PONTOS:  %d", s.player.score), 10, 30, 20, rl.Black)

	// draw DEBUG UI
	rl.DrawText("DEBUGS", 5, screenHeight-50, 10, rl.Black)
	rl.DrawText("- + Zoom IN / - Zoom OUT", 15, screenHeight-40, 10, rl.DarkGray)
	rl.DrawText("- A/W/S/D to Rotate", 15, screenHeight-30, 10, rl.DarkGray)
	rl.DrawText(fmt.Sprintf("-- Player Action %d", s.player.action), 15, screenHeight-20, 10, rl.DarkGray)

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

	if targetEnemy.box.X/float32(s.maptile.tileSize) > float32(s.maptile.numCols)-1 {
		targetEnemy.moveTarget.Y = -targetEnemy.moveTarget.Y
	} else if targetEnemy.box.X < float32(33) {
		targetEnemy.moveTarget.Y = -targetEnemy.moveTarget.Y
	}

	if (targetEnemy.box.Y / float32(s.maptile.tileSize)) > float32(s.maptile.numRows)-1 {
		targetEnemy.moveTarget.X = -targetEnemy.moveTarget.X
	} else if targetEnemy.box.Y < float32(33) {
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
