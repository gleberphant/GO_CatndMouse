package cenas

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/config"
)

type cenaMenu struct {
	base
}

func novaCenaMenu(gc *config.GameConfig, dt *DadosTransicao, progresso *config.ProgressoJogo) ICena {
	dt.ProximoTipo = JOGO
	return &cenaMenu{
		base: base{
			cenaTipo:  MENU,
			corFundo:  rl.Blue,
			gc:        gc,
			dt:        dt,
			progresso: progresso,
		},
	}
}

func (c *cenaMenu) DesenhoCena() {

	rl.BeginDrawing()
	rl.ClearBackground(c.corFundo)
	rl.DrawText("CENA :"+c.cenaTipo.String()+" ", 20, 100, 60, rl.White)
	rl.DrawText("[ENTER]  = próxima cena ", 20, 260, 40, rl.White)
	rl.DrawText("[ESC]    = sair", 20, 300, 40, rl.White)
	rl.EndDrawing()

}
