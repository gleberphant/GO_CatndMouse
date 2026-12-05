package cenas

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/config"
)

type base struct {
	pause      bool
	sairDaCena bool

	cenaTipo CenaTipo
	corFundo rl.Color

	gc        *config.GameConfig
	dt        *DadosTransicao
	progresso *config.ProgressoJogo
}

func (c *base) Carregar() error {
	c.pause = false
	c.sairDaCena = false

	return nil
}

func (c *base) Descarregar() error {
	for rl.GetKeyPressed() != 0 {
	}
	for rl.GetCharPressed() != 0 {
	}

	for rl.IsKeyDown(rl.KeyEnter) {
	}

	return nil
}

func (c *base) DeveSairDaCena() bool {
	return c.sairDaCena
}

func (c *base) ProximaCenaTipo() CenaTipo {
	rl.WaitTime(0.1)
	rl.PollInputEvents()
	return c.dt.ProximoTipo
}

func (c *base) ControleEntradas() {

	if rl.WindowShouldClose() || rl.IsKeyPressed(rl.KeyEscape) {
		c.sairDaCena = true
		c.dt.ProximoTipo = SAIR
	}

	if rl.IsKeyPressed(rl.KeyP) {
		c.pause = !c.pause

	}
	//debug proxima cena
	if rl.IsKeyPressed(rl.KeyEnter) && c.gc.Debug {
		c.sairDaCena = true

	}
}

func (c *base) AtualizacaoEntidades() {

}

func (c *base) DesenhoCena() {

}
