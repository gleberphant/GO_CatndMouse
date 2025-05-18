// implementar tiros
// implementar sprites
// implementar animação

package main

import (
	"fmt"
	"os"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var (
	screenWidth  int32 = 1024
	screenHeight int32 = 768
	debugMode    bool  = true
	testMode     bool  = false
)

func main() {

	checkTestMode()

	rl.InitWindow(screenWidth, screenHeight, "GO GAME RAY LIB")
	defer rl.CloseWindow()

	rl.SetTraceLogLevel(rl.LogDebug)
	rl.SetTargetFPS(60)

	var quit bool = false
	for !quit {

		rl.TraceLog(rl.LogDebug, "MENU")
		if !debugMode {
			if quit = RunScene(new(sceneMenu)); quit {
				break
			}
		}

		rl.TraceLog(rl.LogDebug, "GAME PLAY")
		if quit = RunPlay(new(scenePlay)); quit {
			break
		}

		rl.TraceLog(rl.LogDebug, "GAME OVER")
		if quit = RunScene(new(sceneOver)); quit {
			break
		}

	}

}

func checkTestMode() {
	if testMode {

		var t TestApp

		fmt.Println("Beginning Test >>> ")
		fmt.Println("")

		t.TestMaptile()

		fmt.Println("")
		fmt.Println(" >>> End Test ")

		os.Exit(0)
	}
}
