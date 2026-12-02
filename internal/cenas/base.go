package cenas

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type base struct {
	pause bool
	sair  bool

	cenaTipo        CenaTipo
	proximaCenaTipo CenaTipo
	corFundo        rl.Color

	controlarFunc func()
	atualizarFunc func()
	desenharFunc  func()
	modoPauseFunc func()
}

func (c *base) ProximaCenaTipo() CenaTipo {
	return c.proximaCenaTipo
}

func (c *base) Carregar() error {
	c.pause = false
	c.sair = false

	c.controlarFunc = c.controlar
	c.atualizarFunc = c.atualizar
	c.desenharFunc = c.desenhar
	c.modoPauseFunc = c.modoPause

	return nil
}

func (c *base) Executar() error {
	for !c.sair {

		c.controlarFunc()

		if c.pause {
			c.modoPauseFunc()
			continue
		}

		c.atualizarFunc()

		c.desenharFunc()

	}

	return nil
}

func (c *base) Descarregar() error {
	return nil
}

// metodos privados
func (c *base) controlar() {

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
func (c *base) atualizar() {

}

func (c *base) desenhar() {
	rl.BeginDrawing()
	rl.ClearBackground(c.corFundo)
	rl.DrawText("CENA :"+c.cenaTipo.String()+" ", 20, 100, 60, rl.White)
	rl.DrawText("[ENTER]  = próxima cena ", 20, 260, 40, rl.White)
	rl.DrawText("[ESC]    = sair", 20, 300, 40, rl.White)
	rl.EndDrawing()
}

func (c *base) modoPause() {
	rl.BeginDrawing()
	rl.DrawText("CENA PAUSADA", 20, 300, 60, rl.Red)

	rl.EndDrawing()
}
