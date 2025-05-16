package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

// --------------- scene runner
func RunScene(currentScene SCENE) bool {

	rl.TraceLog(rl.LogDebug, "[ Loading Scene ] ")
	currentScene.Setup()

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
