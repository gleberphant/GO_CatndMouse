package entidades

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/sprites"
)

type Jogador struct {
	Personagem
	Pontos int
}

func NovoJogador(box rl.Rectangle) *Jogador {
	return &Jogador{
		Personagem: *NovoPersonagem(
			box,
			220,
			340,
			rl.Blue,
			"rato/",
		),
		Pontos: 0,
	}
}

// METODOS PROPRIOS
func (j *Jogador) Fome() int {

	return int(j.Estados[FOME].Tempo)

}

// sobrescreve metodos da interface IPERSONAGEM
func (j *Jogador) GanharPonto() {
	j.Pontos++
	j.Velocidade += 10
	j.Estados[FOME].Tempo = min(j.Estados[FOME].Tempo+10, 100)
}

func (j *Jogador) Atualizar() {

	j.Personagem.Atualizar()

	if j.Estados[FOME].Tempo < 1 {
		j.Morto = true
		return
	}

}

func (j *Jogador) Desenhar(atlas *sprites.Atlas) {
	j.Personagem.Desenhar(atlas)

}
