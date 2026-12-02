// motor principal
package main

import (
	"errors"
	"log"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/cenas"
)

var (
	screenWidth  int32
	screenHeight int32
	debug        bool
)

// função principal que executa a aplicação
func main() {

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

		for !cenaAtual.Sair() {

			cenaAtual.ControleEntradas()

			if cenaAtual.Pause() {
				cenaAtual.ModoPause()
				continue
			}

			cenaAtual.AtualizacaoEntidades()

			cenaAtual.DesenhoCena()

		}

		if err != nil {

		}

		cenaTipo = cenaAtual.ProximaCenaTipo()
		rl.TraceLog(rl.LogDebug, "-- Proxima Cena -> [%s] ", cenaTipo.String())
	}

	return nil

}

func encerrarMotor() error {
	rl.CloseWindow()
	return nil
}
