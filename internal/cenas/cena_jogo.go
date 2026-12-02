package cenas

import rl "github.com/gen2brain/raylib-go/raylib"

type CenaJogo struct {
	base
}

func novaCenaJogo() ICena {
	return &CenaJogo{
		base{
			cenaTipo:        JOGO,
			proximaCenaTipo: GAMEOVER,
			corFundo:        rl.Green,
		},
	}
}
