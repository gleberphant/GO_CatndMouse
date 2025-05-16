package main

type SCENE interface {
	Setup()
	HandleEvents()
	UpdateScene()
	DrawScene()
	EndScene()

	isRunning() bool
	Quit() bool
}

func RunScene(currentScene SCENE) bool {

	currentScene.Setup()

	// main loop
	for currentScene.isRunning() {

		//------------- HANDLE EVENTS -------------
		currentScene.HandleEvents()

		//------------- UPDATE SCENE --------------
		currentScene.UpdateScene()

		//------------- DRAW SCENE ----------------
		currentScene.DrawScene()
	}

	currentScene.EndScene()

	return currentScene.Quit()

}
