package cenas

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/config"
)

type base struct {
	pause bool
	sair  bool

	cenaTipo        CenaTipo
	proximaCenaTipo CenaTipo
	corFundo        rl.Color

	gc *config.GameConfig
}

func (c *base) Carregar() error {
	c.pause = false
	c.sair = false

	return nil
}

func (c *base) Descarregar() error {
	return nil
}

func (c *base) Sair() bool {
	return c.sair
}

func (c *base) Pause() bool {
	return c.pause
}

func (c *base) ProximaCenaTipo() CenaTipo {
	return c.proximaCenaTipo
}

func (c *base) ControleEntradas() {

	if rl.WindowShouldClose() || rl.IsKeyPressed(rl.KeyEscape) {
		c.sair = true
		c.proximaCenaTipo = SAIR
	}

	if rl.IsKeyPressed(rl.KeyP) {
		c.pause = !c.pause

	}
	if rl.IsKeyPressed(rl.KeyEnter) {
		c.sair = true

	}
}
func (c *base) AtualizacaoEntidades() {

}

func (c *base) DesenhoCena() {

}

func (c *base) ChecarCondicoes() {

}
