package cenas

import rl "github.com/gen2brain/raylib-go/raylib"

type CenaIntro struct {
	CenaBase
}

func NovaCenaIntro() *CenaIntro {
	return &CenaIntro{}
}

func (i *CenaIntro) CenaTipo() CenaTipo {
	return INTRO
}

func (i *CenaIntro) ProximaCenaTipo() CenaTipo {
	return MENU
}

func (c *CenaIntro) desenharCena() {
	rl.BeginDrawing()
	rl.ClearBackground(rl.DarkGray)
	rl.DrawText("GO CAT AND MOUSE:", 20, 100, 60, rl.White)
	rl.DrawText("INTRODUCAO : PRESSIONE ENTER OU ESC", 20, 270, 40, rl.White)
	rl.EndDrawing()
}
