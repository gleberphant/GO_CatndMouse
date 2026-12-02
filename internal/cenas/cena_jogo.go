package cenas

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/fases"
)

type CenaJogo struct {
	base
	fase *fases.Stage
}

func novaCenaJogo() ICena {
	return &CenaJogo{
		base: base{
			cenaTipo:        JOGO,
			proximaCenaTipo: GAMEOVER,
			corFundo:        rl.Green,
		},
	}
}
