package entidades

import (
	rl "github.com/gen2brain/raylib-go/raylib"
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
			nil,
		),
		Pontos: 0,
	}
}

// METODOS PROPRIOS
func (j *Jogador) Fome() int {

	return int(j.estados[FOME].Tempo)

}

// sobrescreve metodos da interface IPERSONAGEM
func (j *Jogador) GanharPonto() {
	j.Pontos++
	j.Velocidade += 10
	j.estados[FOME].Tempo = min(j.estados[FOME].Tempo+10, 100)
}

func (j *Jogador) Atualizar() {
	j.Personagem.Atualizar()

	if j.estados[FOME].Tempo < 1 {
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
