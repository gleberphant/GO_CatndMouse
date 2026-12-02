package cenas

import rl "github.com/gen2brain/raylib-go/raylib"

type CenaMenu struct {
	base
}

func novaCenaMenu() ICena {
	return &CenaMenu{
		base: base{
			cenaTipo:        MENU,
			proximaCenaTipo: JOGO,
			corFundo:        rl.Blue,
		},
	}
}
