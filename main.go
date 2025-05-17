/* TODO
- CRIAR MAP TILE
*/

package main

import (
	"fmt"
	"os"

	rl "github.com/gen2brain/raylib-go/raylib"
)

var (
	screenWidth  int32 = 800
	screenHeight int32 = 600
	debugMode    bool  = true
	testMode     bool  = false
)

func main() {

	checkTestMode()

	rl.InitWindow(screenWidth, screenHeight, "GO GAME RAY LIB")
	defer rl.CloseWindow()

	rl.SetTraceLogLevel(rl.LogDebug)
	for {

		rl.TraceLog(rl.LogDebug, "MENU")
		if !debugMode {
			if RunScene(new(sceneMenu)) {
				break
			}
		}

		rl.TraceLog(rl.LogDebug, "GAME PLAY")
		if RunScene(new(scenePlay)) {
			break
		}

		rl.TraceLog(rl.LogDebug, "GAME OVER")
		if RunScene(new(sceneOver)) {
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
