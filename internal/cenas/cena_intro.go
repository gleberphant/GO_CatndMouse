package cenas

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/config"
)

type cenaIntro struct {
	base
}

func novaCenaIntro(gc *config.GameConfig, dt *DadosTransicao, progresso *config.ProgressoJogo) ICena {
	dt.ProximoTipo = MENU

	return &cenaIntro{
		base: base{
			cenaTipo:  INTRO,
			corFundo:  rl.Gray,
			gc:        gc,
			dt:        dt,
			progresso: progresso,
		},
	}
}
func (c *cenaIntro) ControleEntradas() {
	c.base.ControleEntradas()

	if rl.IsKeyPressed(rl.KeyEnter) {
		c.sairDaCena = true
	}
}

func (c *cenaIntro) DesenhoCena() {

	rl.BeginDrawing()
	rl.ClearBackground(c.corFundo)
	rl.DrawText("CENA :"+c.cenaTipo.String()+" ", 20, 100, 60, rl.White)
	rl.DrawText("[ENTER]  = próxima cena ", 20, 260, 40, rl.White)
	rl.DrawText("[ESC]    = sair", 20, 300, 40, rl.White)
	rl.EndDrawing()

}
