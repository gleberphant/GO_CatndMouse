package cenas

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/entidades"
	"github.com/gleberphant/go-cat-and-mouse/internal/fases"
)

type CenaJogo struct {
	base
	jogador *entidades.Personagem
	fase    *fases.Fase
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

func (c *CenaJogo) Desenhar() {
	c.jogador.Desenhar()
	c.fase.Desenhar()
}
