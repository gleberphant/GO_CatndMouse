package cenas

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type CenaBase struct {
	pause bool
	sair  bool
}

func (c *CenaBase) Pause() bool {
	return c.pause
}

func (c *CenaBase) Sair() bool {
	return c.sair
}

func (c *CenaBase) Carregar() error {
	c.pause = false
	c.sair = false

	return nil
}
func (c *CenaBase) Executar() error {
	c.controleEntradas()
	c.atualizarEntidades()
	c.desenharCena()
	return nil
}

func (c *CenaBase) Descarregar() error {
	return nil
}

// metodos privados
func (c *CenaBase) controleEntradas() {

	if rl.WindowShouldClose() {
		c.sair = true
	}

	if rl.IsKeyPressed(rl.KeyEnter) {
		c.pause = !c.pause

	}
}

func (c *CenaBase) atualizarEntidades() {

}

func (c *CenaBase) desenharCena() {
	rl.BeginDrawing()
	rl.ClearBackground(rl.DarkGray)
	rl.DrawText("GO CAT AND MOUSE:", 20, 100, 60, rl.White)
	rl.DrawText("CENA VAZIA : PRESSIONE ENTER OU ESC", 20, 270, 40, rl.White)
	rl.EndDrawing()
}
