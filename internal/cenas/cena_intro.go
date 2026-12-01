package cenas

import rl "github.com/gen2brain/raylib-go/raylib"

type CenaIntro struct {
	base
}

func novaCenaIntro() ICena {
	return &CenaIntro{
		base{
			cenaTipo:        INTRO,
			proximaCenaTipo: MENU,
			corFundo:        rl.Gray,
		},
	}
}

func (c *CenaIntro) Carregar() error {
	if err := c.base.Carregar(); err != nil {
		return err
	}
	c.controlarFunc = c.controlar
	return nil

}

func (c *CenaIntro) controlar() {
	c.base.controlar()

}
