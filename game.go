// TODO melhorar esse runner para ficar mais limpo e elegante
package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type Game struct {
	screenWidth  int32
	screenHeight int32
	debug        bool
	teste        bool
}

func RunPlay(play *ScenePlay) bool {

	for !RunScene(play) {

		if play.lose {
			return false
		}

		play.DrawWinner()

		rl.WaitTime(1)

		rl.TraceLog(rl.LogDebug, "[ NEXT level ] ")
	}

	return true
}

// --------------- scene runner
func RunScene(currentScene SCENE) bool {

	rl.TraceLog(rl.LogDebug, "[ Loading Scene] ")
	currentScene.Load()

	rl.TraceLog(rl.LogDebug, "[ Scene Ready  ] ")

	// main loop
	for currentScene.isRunning() {

		//------------- DRAW SCENE ----------------
		currentScene.DrawScene()

		//------------- HANDLE EVENTS -------------
		currentScene.HandleEvents()

		//------------- UPDATE SCENE --------------
		currentScene.UpdateScene()

	}

	currentScene.EndScene()

	return currentScene.ShouldQuit()

}
