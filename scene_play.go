package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

func controlEnemy(targetEnemy *character) {
	targetEnemy.move = true

	if targetEnemy.collision.X > float32(screenWidth) {
		targetEnemy.moveTarget.Y = -targetEnemy.moveTarget.Y
	} else if targetEnemy.collision.X < float32(10) {
		targetEnemy.moveTarget.Y = -targetEnemy.moveTarget.Y
	}

	if targetEnemy.collision.Y > float32(screenHeight) {
		targetEnemy.moveTarget.X = -targetEnemy.moveTarget.X
	} else if targetEnemy.collision.Y < float32(10) {
		targetEnemy.moveTarget.X = -targetEnemy.moveTarget.X
	}

}

func controlPlayer(targetPlayer *character) {

	targetPlayer.moveTarget = rl.Vector2Zero()
	targetPlayer.action = ACTION_IDLE
	targetPlayer.move = false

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
	// verificar se ha movimento, senão ação parado
	if targetPlayer.moveTarget != rl.Vector2Zero() {
		targetPlayer.action = ACTION_MOVE
		targetPlayer.move = true
	}
}
func updateCam(targetCam *rl.Camera2D, target *character) {

	targetCam.Target.X = target.collision.X
	targetCam.Target.Y = target.collision.Y
	targetCam.Offset.X = float32(screenWidth) / 2
	targetCam.Offset.Y = float32(screenHeight) / 2

}

func controlCamera(targetCam *rl.Camera2D) {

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

	if rl.IsKeyDown(rl.KeyKpAdd) {
		targetCam.Zoom -= 0.01
	}

	if rl.IsKeyDown(rl.KeyKpSubtract) {
		targetCam.Zoom += 0.01
	}
}
