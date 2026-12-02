package entidades

import rl "github.com/gen2brain/raylib-go/raylib"

type Inimigo struct {
	Personagem
}

func NovoInimigo(box rl.Rectangle, cor rl.Color) *Inimigo {
	return &Inimigo{
		Personagem: Personagem{
			Objeto: Objeto{
				box:    box,
				sprite: nil,
				cor:    cor,
			}},
	}
}
