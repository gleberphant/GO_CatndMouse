<<<<<<< HEAD
package main

import (
	"example.com/gosnake/internals/cenas"
=======
// motor principal
package main

import (
	"errors"
	"log"

>>>>>>> dev
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/cenas"
)

<<<<<<< HEAD
// loop principal

// seleciona cena
// carrega cena
// executa cena
=======
var (
	screenWidth  int32
	screenHeight int32
	debug        bool
)
>>>>>>> dev

func main() {
<<<<<<< HEAD
	// define paramentos para o jogo
	gameConfig := cenas.GameConfig{
		ScreenWidth:  1024,
		ScreenHeight: 768,
		Debug:        true,
	}

	// configura janela raylib
	rl.InitWindow(gameConfig.ScreenWidth, gameConfig.ScreenHeight, "GO GAME RAY LIB")
	defer rl.CloseWindow()
=======

	// carregar aplicação
	log.Println("\n CARREGAR MOTOR DE CENAS \n")
	if err := carregarMotor(); err != nil {
		log.Println("falha ao carregar a aplicação: ", err)
		return
	}

	defer func() {
		log.Println(" \n DESCARREGAR MOTOR DE CENAS \n")
		if err := encerrarMotor(); err != nil {
			log.Println("erro no encerramento/limpeza da aplicação: ", err)
		}
	}()
>>>>>>> dev

	// executar loop da aplicação
	log.Println("\n EXECUTAR MOTOR DE CENAS \n")
	if err := executarMotor(); err != nil {
		log.Println("erro durante a execução do loop: ", err)
		return
	}

}

func carregarMotor() error {

	//configura parametros
	screenWidth = 1024
	screenHeight = 768

	//inicializa raylib
	rl.InitWindow(screenWidth, screenHeight, "GO CAT AND MOUSE")
	rl.SetTraceLogLevel(rl.LogDebug)
	rl.SetTargetFPS(30)

<<<<<<< HEAD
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

=======
	//configura cena inicial

	return nil
}

func executarMotor() error {
	var err error
	var cenaAtual cenas.ICena
	var cenaTipo cenas.CenaTipo

	cenaTipo = cenas.INTRO

	// execute o loop enquanto a proxima cena não for SAIR ou nil
	for {

		// SE CENA SAIR
		if cenaTipo == cenas.SAIR {
			rl.TraceLog(rl.LogDebug, " fechando motor")
			break
		}

		// fabricar cena
		rl.TraceLog(rl.LogDebug, "-- Fabricando Cena : [%s]", cenaTipo.String())
		cenaAtual = cenas.FabricarCena(cenaTipo)
		if cenaAtual == nil {
			return errors.New("Error: cena desconhecida")
		}

		//carregar cena
		rl.TraceLog(rl.LogDebug, "-- Carregar Cena ")
		err = cenaAtual.Carregar()
		if err != nil {

		}

		// descarregando cena
		defer func() {

			rl.TraceLog(rl.LogDebug, "-- Descarregar Cena ")
			err = cenaAtual.Descarregar()
			if err != nil {

			}
		}()

		// executa cena
		rl.TraceLog(rl.LogDebug, "-- Executar Cena ")
		err = cenaAtual.Executar()

		if err != nil {

		}

		cenaTipo = cenaAtual.ProximaCenaTipo()
		rl.TraceLog(rl.LogDebug, "-- Proxima Cena -> [%s] ", cenaTipo.String())
>>>>>>> dev
	}

	return nil

}
<<<<<<< HEAD
=======

func encerrarMotor() error {
	rl.CloseWindow()
	return nil
}
>>>>>>> dev
