// motor principal
package main

import (
	"errors"
	"log"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internals/cenas"
)

var (
	screenWidth     int32
	screenHeight    int32
	debug           bool
	proximaCenaTipo cenas.CenaTipo
)

func carregarMotor() error {

	//configura parametros
	screenWidth = 1024
	screenHeight = 768

	//inicializa raylib
	rl.InitWindow(int32(screenWidth), int32(screenHeight), "GO CAT AND MOUSE")
	rl.SetTraceLogLevel(rl.LogDebug)
	rl.SetTargetFPS(30)

	//configura cena inicial
	proximaCenaTipo = cenas.INTRO

	return nil
}

func executarMotor() error {
	var err error
	var cenaAtual cenas.ICena

	for {

		// SE CENA SAIR
		if proximaCenaTipo == cenas.SAIR {
			rl.TraceLog(rl.LogDebug, " fechando motor")

			break
		}

		rl.TraceLog(rl.LogDebug, "-- -- Fabricando Cena :  ", proximaCenaTipo.ToString())
		cenaAtual = cenas.CenaFactory(proximaCenaTipo)
		if cenaAtual == nil {
			return errors.New("Error: cena desconhecida")
		}

		rl.TraceLog(rl.LogDebug, "-- Carregar Cena ")

		err = cenaAtual.Carregar()
		if err != nil {

		}

		// executa cena
		rl.TraceLog(rl.LogDebug, "-- Executar Cena ")
		err = cenaAtual.Executar()

		if err != nil {

		}

		// descarregando cena
		rl.TraceLog(rl.LogDebug, "-- Descarregar Cena ")
		proximaCenaTipo = cenaAtual.ProximaCenaTipo()

		err = cenaAtual.Descarregar()
		if err != nil {

		}
		rl.TraceLog(rl.LogDebug, "-- Descarregar Cena ", proximaCenaTipo.ToString())

	}

	return nil

}

func descarregarMotor() error {
	rl.CloseWindow()
	return nil
}

// função principal que executa a aplicação
func main() {

	// carregar aplicação
	log.Println("Carregar Motor")
	if err := carregarMotor(); err != nil {
		log.Println("falha ao carregar a aplicação: ", err)
		return
	}

	// executar loop da aplicação
	log.Println("Executar Motor")
	if err := executarMotor(); err != nil {
		log.Println("erro durante a execução do loop: ", err)
		return
	}

	// encerra aplicação
	log.Println("Descarregar Motor")
	if err := descarregarMotor(); err != nil {
		log.Println("erro no encerramento/limpeza da aplicação: ", err)
		return
	}

	return

}
