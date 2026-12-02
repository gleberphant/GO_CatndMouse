package cenas

import rl "github.com/gen2brain/raylib-go/raylib"

// --------------- executar cena
func ExecutarCena(cenaAtual ICena) string {

	for {
		rl.TraceLog(rl.LogDebug, "[ Carregando Cena] ")
		cenaAtual.Carregar()

		rl.TraceLog(rl.LogDebug, "[ Cena Pronta  ] ")

		// Loop da Cena
		for {

			//------------- HANDLE EVENTS -------------
			cenaAtual.Controle()

			//------------- UPDATE SCENE --------------
			cenaAtual.Update()

			//------------- DRAW SCENE ----------------
			cenaAtual.Desenhar()

			if cenaAtual.Sair() {
				break
			}
		}

		cenaAtual.Finalizar()

		proximo := cenaAtual.ProximaCena()

		if proximo == "proximafase" {
			continue
		} else {
			return proximo
		}
	}

}
