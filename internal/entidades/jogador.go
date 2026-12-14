package entidades

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/sprites"
)

type Jogador struct {
	Personagem
	Pontos int
}

func NovoJogador(box rl.Rectangle, atlas *sprites.Atlas) *Jogador {
	return &Jogador{
		Personagem: NovoPersonagem(
			box,
			220,
			340,
			rl.Blue,
			"rato/",
			atlas,
		),
		Pontos: 0,
	}
}

// METODOS PROPRIOS
func (j *Jogador) Fome() int {

	return int(j.Efeitos[FOME].Tempo)

}

// sobrescreve metodos da interface IPERSONAGEM
func (j *Jogador) GanharPonto() {
	j.Pontos++
	j.Velocidade += 10
	j.Comer(10)
}

func (j *Jogador) Atualizar(dt float32) {

	j.Personagem.Atualizar(dt)

	if j.Efeitos[FOME].Tempo < 1 {
		j.Morto = true
		return
	}

}

func (j *Jogador) Desenhar() {

	j.Personagem.Desenhar()

}
