package cenas

import rl "github.com/gen2brain/raylib-go/raylib"

type CenaMenu struct {
	base
}

func novaCenaMenu(ctx *ContextoJogo) ICena {
	return &CenaMenu{
		base: base{
			cenaTipo:        MENU,
			proximaCenaTipo: JOGO,
			corFundo:        rl.Blue,
		},
	}
}

func (c *CenaMenu) DesenhoCena() error {

	rl.BeginDrawing()
	rl.ClearBackground(c.corFundo)
	rl.DrawText("CENA :"+c.cenaTipo.String()+" ", 20, 100, 60, rl.White)
	rl.DrawText("[ENTER]  = próxima cena ", 20, 260, 40, rl.White)
	rl.DrawText("[ESC]    = sair", 20, 300, 40, rl.White)
	rl.EndDrawing()
	return nil
}
