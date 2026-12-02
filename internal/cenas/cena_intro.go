package cenas

import rl "github.com/gen2brain/raylib-go/raylib"

type CenaIntro struct {
	base
}

func novaCenaIntro() ICena {
	return &CenaIntro{
		base: base{
			cenaTipo:        INTRO,
			proximaCenaTipo: MENU,
			corFundo:        rl.Gray,
		},
	}
}
