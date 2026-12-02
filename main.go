package main

import (
	"example.com/gosnake/internals/cenas"
	rl "github.com/gen2brain/raylib-go/raylib"
)

// loop principal

// seleciona cena
// carrega cena
// executa cena

func main() {
	// define paramentos para o jogo
	gameConfig := cenas.GameConfig{
		ScreenWidth:  1024,
		ScreenHeight: 768,
		Debug:        true,
	}

	// configura janela raylib
	rl.InitWindow(gameConfig.ScreenWidth, gameConfig.ScreenHeight, "GO GAME RAY LIB")
	defer rl.CloseWindow()

	rl.SetTraceLogLevel(rl.LogDebug)
	rl.SetTargetFPS(60)

	// define cena inicial
	proximaCena := "menu"
	var cenaAtual cenas.ICena

	// loop principal da aplicação
	for {

		rl.TraceLog(rl.LogDebug, "CENA: "+proximaCena)

		switch proximaCena {
		case "menu":
			cenaAtual = cenas.NovaCenaMenu(&gameConfig)
		case "jogar":
			cenaAtual = cenas.NovaCenaPlay(&gameConfig)
		case "gameover":
			cenaAtual = cenas.NovaSceneOver(&gameConfig)
		default:
			cenaAtual = cenas.NovaCenaMenu(&gameConfig)
		}

		proximaCena = cenas.ExecutarCena(cenaAtual)

		if proximaCena == "fechar" {
			break
		}

	}

}
