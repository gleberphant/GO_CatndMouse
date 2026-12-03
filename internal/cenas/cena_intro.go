package cenas

import rl "github.com/gen2brain/raylib-go/raylib"

type CenaIntro struct {
	base
}

func novaCenaIntro(ctx *ContextoJogo) ICena {
	return &CenaIntro{
		base: base{
			cenaTipo:        INTRO,
			proximaCenaTipo: MENU,
			corFundo:        rl.Gray,
		},
	}
}

func (c *CenaIntro) DesenhoCena() error {

	rl.BeginDrawing()
	rl.ClearBackground(c.corFundo)
	rl.DrawText("CENA :"+c.cenaTipo.String()+" ", 20, 100, 60, rl.White)
	rl.DrawText("[ENTER]  = próxima cena ", 20, 260, 40, rl.White)
	rl.DrawText("[ESC]    = sair", 20, 300, 40, rl.White)
	rl.EndDrawing()
	return nil
}
