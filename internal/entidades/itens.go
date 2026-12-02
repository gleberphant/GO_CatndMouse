package entidades

import rl "github.com/gen2brain/raylib-go/raylib"

type Item struct {
	Objeto
}

func NovoItem(box rl.Rectangle) *Item {
	return &Item{
		Objeto: Objeto{
			box: rl.Rectangle{
				X:      0,
				Y:      0,
				Width:  32,
				Height: 32,
			},
			sprite: nil,
		},
	}
}
