package entidades

import rl "github.com/gen2brain/raylib-go/raylib"

type Jogador struct {
	Personagem
}

func NovoJogador(box rl.Rectangle, cor rl.Color) *Jogador {
	return &Jogador{
		Personagem: Personagem{
			Objeto: Objeto{
				box:    box,
				sprite: nil,
				cor:    cor,
			}},
	}
}

func (j *Jogador) Desenhar() {
	rl.DrawCircle(j.box.ToInt32().X, j.box.ToInt32().Y, j.box.Width, j.cor)
	//o.sprite.Draw(o.box)

}
