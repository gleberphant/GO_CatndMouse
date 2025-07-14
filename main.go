// TODO implementer shoots
// TODO implementer animation
// TODO  carregar character sprites a partir de layers de conjunto de imagens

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

// função principal que executa a aplicação
func main() {

	// verifica modo de teste
	CheckTestMode()

	// configura janela raylib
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

// função para rodar em modo de teste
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
