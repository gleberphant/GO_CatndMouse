// motor principal
package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/cenas"
	"github.com/gleberphant/go-cat-and-mouse/internal/config"
)

// função principal que executa a aplicação
func main() {

	var gc = config.GameConfig{
		LarguraTela: 1024,
		AlturaTela:  768,
		Debug:       true,
	}

	// inicializa raylib
	rl.SetTraceLogLevel(rl.LogDebug)
	rl.TraceLog(rl.LogDebug, "INICIANDO RAYLIB \n")
	rl.InitWindow(int32(gc.LarguraTela), int32(gc.AlturaTela), "GO CAT AND MOUSE")
	rl.SetTargetFPS(30)
	defer func() {
		rl.TraceLog(rl.LogDebug, "\n DESCARREGAR MOTOR DE CENAS \n")
		rl.CloseWindow()
	}()

	// executar loop da aplicação
	rl.TraceLog(rl.LogDebug, "\n EXECUTAR MOTOR DE CENAS \n")

	var proximoTipoCena cenas.CenaTipo

	proximoTipoCena = cenas.INTRO

	if gc.Debug {
		proximoTipoCena = cenas.JOGO
	}

	// execute o loop enquanto a proxima cena não for SAIR ou nil
	for proximoTipoCena != cenas.SAIR {

		// fabricar a cena
		rl.TraceLog(rl.LogDebug, "-- Fabricando Cena : [%s]", proximoTipoCena)
		cenaAtual, err := cenas.FabricarCena(proximoTipoCena, &gc)
		if err != nil {
			rl.TraceLog(rl.LogError, "Erro Fabricar ao Cena: [%s]", err.Error())
			break
		}

		// executar a centa
		proximoTipoCena, err = func(cena cenas.ICena) (cenas.CenaTipo, error) {

			rl.TraceLog(rl.LogDebug, "-- Carregar Cena ")
			err = cena.Carregar()
			if err != nil {
				return cenas.SAIR, err
			}

			defer func() {
				rl.TraceLog(rl.LogDebug, "-- Descarregar Cena ")
				err = cena.Descarregar()
				if err != nil {
					rl.TraceLog(rl.LogError, "Erro ao descarregar cena : %v", err)
				}
			}()

			rl.TraceLog(rl.LogDebug, "-- Executar Cena ")
			for !cena.Sair() {
				cena.ControleEntradas()
				cena.AtualizacaoEntidades()
				cena.DesenhoCena()
				cena.ChecarCondicoes()
			}

			return cena.ProximaCenaTipo(), nil
		}(cenaAtual)

		if err != nil {
			rl.TraceLog(rl.LogError, "Erro na execução da cena: [%s]", err.Error())
			break
		}

	}

}
