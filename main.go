// motor principal
package main

import (
	"log"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/cenas"
)

var ctx = cenas.ContextoJogo{
	LarguraTela: 1024,
	AlturaTela:  768,
	Pontuacao:   0,
	NivelAtual:  0,
	Debug:       false,
}

// função principal que executa a aplicação
func main() {

	//inicializa raylib
	log.Println("\n CARREGAR MOTOR DE CENAS \n")

	rl.InitWindow(int32(ctx.LarguraTela), int32(ctx.AlturaTela), "GO CAT AND MOUSE")
	rl.SetTraceLogLevel(rl.LogDebug)
	rl.SetTargetFPS(30)

	//configura cena inicial
	defer func() {
		log.Println(" \n DESCARREGAR MOTOR DE CENAS \n")
		rl.CloseWindow()
	}()

	// executar loop da aplicação
	log.Println("\n EXECUTAR MOTOR DE CENAS \n")

	var err error
	var cenaAtual cenas.ICena
	var cenaTipo cenas.CenaTipo
	

	cenaTipo = cenas.INTRO

	// execute o loop enquanto a proxima cena não for SAIR ou nil
	for func() bool {
		if cenaTipo == cenas.SAIR {
			rl.TraceLog(rl.LogDebug, " fechando motor")
			return false
		}

		// fabricar cena
		rl.TraceLog(rl.LogDebug, "-- Fabricando Cena : [%s]", cenaTipo.String())

		cenaAtual, err = cenas.FabricarCena(cenaTipo, &ctx)

		if err != nil {
			rl.TraceLog(rl.LogDebug, "Erro: [%s]", err.Error())
			return false
		}

		//carregar cena
		rl.TraceLog(rl.LogDebug, "-- Carregar Cena ")
		err = cenaAtual.Carregar()
		if err != nil {
			rl.TraceLog(rl.LogDebug, "Erro: [%s]", err.Error())
			return false
		}

		defer func() bool {
			rl.TraceLog(rl.LogDebug, "-- Descarregar Cena ")
			err = cenaAtual.Descarregar()
			if err != nil {
				return false
			}
			return true
		}()

		// executa cena
		rl.TraceLog(rl.LogDebug, "-- Executar Cena ")

		for !cenaAtual.Sair() {

			_ = cenaAtual.ControleEntradas()

			_ = cenaAtual.AtualizacaoEntidades()

			_ = cenaAtual.DesenhoCena()

			_ = cenaAtual.ChecarCondicoes()

		}

		cenaTipo = cenaAtual.ProximaCenaTipo()
		rl.TraceLog(rl.LogDebug, "-- Proxima Cena -> [%s] ", cenaTipo.String())

		return true
	}() {
	}

}
