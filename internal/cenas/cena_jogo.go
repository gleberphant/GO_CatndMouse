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

func (c *CenaJogo) Carregar() error {
	if err := c.base.Carregar(); err != nil {
		return err
	}
	c.controlarFunc = c.controlar

	return nil
}

func (c *CenaJogo) controlar() {
	c.base.controlar()

}
