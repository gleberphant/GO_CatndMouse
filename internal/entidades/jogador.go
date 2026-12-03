package entidades

import rl "github.com/gen2brain/raylib-go/raylib"

type Jogador struct {
	Personagem
}

func NovoJogador() *Jogador {
	return &Jogador{
		Personagem: Personagem{
			objeto: objeto{
				Box: rl.Rectangle{
					X:      100,
					Y:      100,
					Width:  16,
					Height: 16,
				},
				sprite: nil,
				cor:    rl.Blue,
			}},
	}
}

func (j *Jogador) Desenhar() {
	rl.DrawCircle(j.Box.ToInt32().X, j.Box.ToInt32().Y, j.Box.Width, j.cor)
	//o.sprite.Draw(o.box)

}
