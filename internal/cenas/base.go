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

// metodos privados
func (c *base) ControleEntradas() error {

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
	return nil
}
func (c *base) AtualizacaoEntidades() error {
	return nil
}

func (c *base) DesenhoCena() error {

	if c.pause {
		rl.BeginDrawing()
		rl.DrawText("CENA PAUSADA", 20, 300, 60, rl.Red)
		rl.EndDrawing()
		return nil
	}

	rl.BeginDrawing()
	rl.ClearBackground(c.corFundo)
	rl.DrawText("CENA :"+c.cenaTipo.String()+" ", 20, 100, 60, rl.White)
	rl.DrawText("[ENTER]  = próxima cena ", 20, 260, 40, rl.White)
	rl.DrawText("[ESC]    = sair", 20, 300, 40, rl.White)
	rl.EndDrawing()
	return nil
}
