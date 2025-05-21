// todo implementer shoots
// todo implementer sprites
// todo implementer animation

package main

import (
	"fmt"
	"os"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var (
	ScreenWidth  int32 = 1024
	ScreenHeight int32 = 768
	//DebugMode          = true
	//TestMode           = false
)

func main() {

	CheckTestMode()

	rl.InitWindow(ScreenWidth, ScreenHeight, "GO GAME RAY LIB")
	defer rl.CloseWindow()

	rl.SetTraceLogLevel(rl.LogDebug)
	rl.SetTargetFPS(60)

	for {

		rl.TraceLog(rl.LogDebug, "MENU SCENE")
		if false { // debug mode
			if RunScene(new(SceneMenu)) {
				break
			}
		}

		rl.TraceLog(rl.LogDebug, "GAME PLAY")
		if RunPlay(new(ScenePlay)) {
			break
		}

		rl.TraceLog(rl.LogDebug, "GAME OVER")
		if RunScene(new(SceneOver)) {
			break
		}

	}

}

func CheckTestMode() {
	if false {

		var t TestApp

		fmt.Println("Beginning Test >>> ")
		fmt.Println("")

		t.TestMaptile()

		fmt.Println("")
		fmt.Println(" >>> End Test ")

		os.Exit(0)
	}
}
