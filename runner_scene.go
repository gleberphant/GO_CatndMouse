package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

func RunPlay(play *scenePlay) bool {

	for play.level = 0; !RunScene(play); play.level++ {

		if play.lose {
			return false
		}

		play.DrawWinner()

		if play.level > 4 {
			play.level = 0
		}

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

	return currentScene.Quit()

}
