package cenas

import rl "github.com/gen2brain/raylib-go/raylib"

type CenaMenu struct {
	base
}

func novaCenaMenu() ICena {
	return &CenaMenu{
		base{
			cenaTipo:        MENU,
			proximaCenaTipo: JOGO,
			corFundo:        rl.Blue,
		},
	}
}

func (c *CenaMenu) Carregar() error {
	if err := c.base.Carregar(); err != nil {
		return err
	}

	c.controlarFunc = c.controlar

	return nil
}

func (c *CenaMenu) controlar() {
	c.base.controlar()

}
