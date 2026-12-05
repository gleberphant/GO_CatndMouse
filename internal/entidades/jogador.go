package entidades

import rl "github.com/gen2brain/raylib-go/raylib"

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
		Pontos: 0,
	}
}

func (j *Jogador) Desenhar() {

	rl.DrawCircle(j.Box.ToInt32().X, j.Box.ToInt32().Y, j.Box.Width, j.cor)

	rl.DrawLine(
		j.Box.ToInt32().X,
		j.Box.ToInt32().Y,
		int32(j.posicaoAnterior.X),
		int32(j.posicaoAnterior.Y),
		rl.Lime,
	)

	j.objeto.Desenhar()
	//o.sprite.Draw(o.box)

}

func (j *Jogador) Sombra() {

	rl.DrawCircleLines(j.Box.ToInt32().X, j.Box.ToInt32().Y, j.Box.Width, j.cor)

}
