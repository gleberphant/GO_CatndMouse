package entidades

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type Jogador struct {
	Personagem
	Pontos    int
	RaioVisao float32
}

func NovoJogador(box rl.Rectangle) *Jogador {
	return &Jogador{
		Personagem: *NovoPersonagem(
			box,
			rl.Blue,
			nil,
		),
		Pontos:    0,
		RaioVisao: 350,
	}
}

// METODOS PROPRIOS
func (j *Jogador) Fome() int {

	return int(j.estados[FOME])

}

// sobrescreve metodos da interface IPERSONAGEM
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
