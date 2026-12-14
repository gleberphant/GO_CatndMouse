package entidades

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/sprites"
)

type Inimigo struct {
	Personagem
	tipoComportamento  ComportamentoTipo
	tempoComportamento float32
	comportamento      ComportamentoFunc
	pontosPatrulha     []rl.Vector2
}

func NovoInimigo(box rl.Rectangle, atlas *sprites.Atlas) *Inimigo {

	return &Inimigo{
		Personagem: NovoPersonagem(
			box,
			140,
			200,
			rl.Red,
			"gato/",
			atlas,
		),
		tipoComportamento:  0, //int(rl.GetRandomValue(0, int32(len(listaComportamentos)-1))),
		tempoComportamento: 0,
	}
}

func (i *Inimigo) ControleIA(alvo *Jogador) {

	var novoTipoComportamento ComportamentoTipo = PATRULHAR

	if i.Efeitos[FOME].Tempo > 96 {
		novoTipoComportamento = DESCANSAR
	} else if i.Efeitos[FOME].Tempo < 40 {
		novoTipoComportamento = PERSEGUIR
	}

	// renova comportamento se mudar ou passar 8 segundos patrulhando ou o comportamento estiver vazio
	if i.tipoComportamento != novoTipoComportamento || (i.tipoComportamento == PATRULHAR && i.tempoComportamento > 8) || i.comportamento == nil {
		i.pontosPatrulha = nil
		i.tipoComportamento = novoTipoComportamento
		i.tempoComportamento = 0
		i.comportamento = FabricaComportamentos[i.tipoComportamento](i, alvo.Posicao())
	}

	i.comportamento(i, alvo.Posicao())
}

func (i *Inimigo) Reacao(alvo *Jogador) {
	// mordeu o jogador, então causa dano e recupera fome
	alvo.SofrerDano(i.dano)
	i.Efeitos[FOME].Tempo = 100

}

func (i *Inimigo) Atualizar(dt float32) {
	i.Personagem.Atualizar(dt)

	switch i.tipoComportamento {
	case DESCANSAR:
		i.acao = "dormir/"
	case PERSEGUIR:
		i.acao = "correr/"
	default:
		i.acao = "andar/"
	}

	// atualizar tempo do comportamento
	i.tempoComportamento += dt

	// se estiver com fome o comportamento é exclusivo de perseguir

}

func (i *Inimigo) Desenhar() {
	i.Personagem.Desenhar()

	// desenha linhas da patrulha para debug
	for index := range i.pontosPatrulha {

		ponto := i.pontosPatrulha[index]
		pontoAnterior := i.pontosPatrulha[len(i.pontosPatrulha)-1]

		if index > 0 {
			pontoAnterior = i.pontosPatrulha[index-1]
		}

		rl.DrawLine(
			int32(pontoAnterior.X), int32(pontoAnterior.Y), //start
			int32(ponto.X), int32(ponto.Y), //end
			rl.Red, //color
		)
		rl.DrawCircle(int32(ponto.X), int32(ponto.Y), 3, rl.Green)
	}

	// desenha o comportamento atual para debug
	rl.DrawText(
		fmt.Sprintf("%s :  %02.02f", i.tipoComportamento, i.tempoComportamento),
		i.Box.ToInt32().X, i.Box.ToInt32().Y+i.Box.ToInt32().Height+24,
		10,
		rl.Red,
	)
}
