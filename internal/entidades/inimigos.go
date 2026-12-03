package entidades

import rl "github.com/gen2brain/raylib-go/raylib"

type Inimigo struct {
	Personagem
}

func NovoInimigo(box rl.Rectangle, cor rl.Color) *Inimigo {
	return &Inimigo{
		Personagem: Personagem{
			objeto: objeto{
				Box:    box,
				sprite: nil,
				cor:    cor,
			}},
	}
}

func (i *Inimigo) Desenhar() {
	rl.DrawRectangle(i.Box.ToInt32().X, i.Box.ToInt32().Y, i.Box.ToInt32().Width, i.Box.ToInt32().Height, i.cor)

	//o.sprite.Draw(o.box)

}
