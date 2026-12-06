package entidades

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type Jogador struct {
	Personagem
	Pontos int
}

func NovoJogador() *Jogador {
	return &Jogador{
		Personagem: *NovoPersonagem(
			rl.Rectangle{
				X:      0,
				Y:      0,
				Width:  16,
				Height: 16,
			},
			rl.Blue,
		),
	}
}

func (o *Jogador) GanharPonto() {
	o.Pontos++
}

func (j *Jogador) Desenhar() {

	if j.invencivel {
		rl.DrawText(fmt.Sprintf(" %02.02f", j.tempoInvencível), j.Box.ToInt32().X-j.Box.ToInt32().Width, j.Box.ToInt32().Y-j.Box.ToInt32().Height-16, 10, rl.Yellow)
		rl.DrawCircleLines(j.Box.ToInt32().X, j.Box.ToInt32().Y, j.Box.Width+2, rl.Yellow)
	}

	rl.DrawCircle(j.Box.ToInt32().X, j.Box.ToInt32().Y, j.Box.Width, j.cor)
	// j.objeto.Desenhar()
	//o.sprite.Draw(o.box)

}

func (j *Jogador) Sombra() {

	rl.DrawCircleLines(j.Box.ToInt32().X, j.Box.ToInt32().Y, j.Box.Width, j.cor)

}
