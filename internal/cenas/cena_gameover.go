package cenas

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/config"
)

type cenaGameOver struct {
	base
}

func novaCenaGameOver(gc *config.GameConfig, dt *DadosTransicao, progresso *config.ProgressoJogo) ICena {
	var cor rl.Color

	if dt.Vitoria {
		cor = rl.DarkGreen
		dt.ProximoTipo = JOGO

	} else {
		cor = rl.Red
		dt.ProximoTipo = MENU
	}

	return &cenaGameOver{
		base: base{
			cenaTipo:   GAMEOVER,
			corFundo:   cor,
			gc:         gc,
			dt:         dt,
			progresso:  progresso,
			sairDaCena: false,
		},
	}
}

func (c *cenaGameOver) DesenhoCena() {
	switch c.dt.Vitoria {
	case true:

		rl.BeginDrawing()
		rl.ClearBackground(c.corFundo)
		rl.DrawText("PARABENS! VOCÊ VENCEU", 20, 100, 60, rl.White)
		rl.DrawText("[ENTER]  = continuar", 20, 260, 40, rl.White)
		rl.DrawText("[ESC]    = sair", 20, 300, 40, rl.White)
		rl.EndDrawing()

	case false:

		rl.BeginDrawing()
		rl.ClearBackground(c.corFundo)
		rl.DrawText("VOCÊ PERDEU", 20, 100, 60, rl.White)
		rl.DrawText("[ENTER]  = próxima cena ", 20, 260, 40, rl.White)
		rl.DrawText("[ESC]    = sair", 20, 300, 40, rl.White)
		rl.EndDrawing()

	}
}
