package entidades

import (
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

func (j *Jogador) GanharPonto() {
	j.Pontos++
	j.estados[FOME] = min(j.estados[FOME]+10, 100)
}

func (j *Jogador) Atualizar() {
	j.Personagem.Atualizar()

	if j.estados[FOME] < 1 {
		j.Morto = true
		return
	}

}

func (j *Jogador) Desenhar() {
	j.Personagem.Desenhar()
	rl.DrawCircle(j.Box.ToInt32().X, j.Box.ToInt32().Y, j.Box.Width, j.cor)
	// j.objeto.Desenhar()
	//o.sprite.Draw(o.box)

}

func (j *Jogador) Fome() int {

	return int(j.estados[FOME])

}

func (j *Jogador) Sombra() {

	rl.DrawCircleLines(j.Box.ToInt32().X, j.Box.ToInt32().Y, j.Box.Width, j.cor)

}
