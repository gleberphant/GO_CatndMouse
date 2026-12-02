package cenas

import rl "github.com/gen2brain/raylib-go/raylib"

type CenaGameOver struct {
	base
}

func novaCenaGameOver() ICena {
	return &CenaGameOver{
		base{
			cenaTipo:        GAMEOVER,
			proximaCenaTipo: INTRO,
			corFundo:        rl.Red,
		},
	}
}
