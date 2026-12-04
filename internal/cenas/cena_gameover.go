package cenas

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/config"
)

type cenaGameOver struct {
	base
}

func novaCenaGameOver(gc *config.GameConfig) ICena {
	return &cenaGameOver{
		base: base{
			cenaTipo:        GAMEOVER,
			proximaCenaTipo: INTRO,
			corFundo:        rl.Red,
			gc:              gc,
		},
	}
}

func (c *cenaGameOver) DesenhoCena() {

	rl.BeginDrawing()
	rl.ClearBackground(c.corFundo)
	rl.DrawText("CENA :"+c.cenaTipo.String()+" ", 20, 100, 60, rl.White)
	rl.DrawText("[ENTER]  = próxima cena ", 20, 260, 40, rl.White)
	rl.DrawText("[ESC]    = sair", 20, 300, 40, rl.White)
	rl.EndDrawing()

}
