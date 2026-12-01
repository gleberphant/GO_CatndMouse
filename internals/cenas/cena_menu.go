package cenas

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type CenaMenu struct {
	CenaBase
	proximaCena CenaTipo
}

func NovaCenaMenu() *CenaMenu {
	return &CenaMenu{}
}

func (c *CenaMenu) CenaTipo() CenaTipo {
	return MENU
}

func (c *CenaMenu) ProximaCenaTipo() CenaTipo {

	if c.sair {
		return SAIR
	}

	return JOGO
}

// metodos privados
func (c *CenaMenu) desenharCena() {
	rl.BeginDrawing()

	rl.ClearBackground(rl.Black)
	rl.DrawText("GO CAT AND MOUSE :", 20, 100, 60, rl.White)
	rl.DrawText("", 20, 200, 60, rl.White)
	rl.DrawText("- PRESS ENTER TO PLAY ", 20, 270, 40, rl.White)
	rl.DrawText("- PRESS  ESC  TO QUIT ", 20, 310, 40, rl.White)

	rl.EndDrawing()
}
