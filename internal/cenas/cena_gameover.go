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

func (c *CenaGameOver) Carregar() error {
	if err := c.base.Carregar(); err != nil {
		return err
	}

	c.controlarFunc = c.controlar

	return nil
}

func (c *CenaGameOver) controlar() {
	c.base.controlar()

}
