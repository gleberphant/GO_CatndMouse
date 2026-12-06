package entidades

import (
	"fmt"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/comportamentos"
	"github.com/gleberphant/go-cat-and-mouse/internal/interfaces"
)

const (
	PERSEGUIR int = iota
	PATRULHAR
	DESCANSAR
)

type Inimigo struct {
	Personagem
	indiceComportamento int

	listaComportamentos []comportamentos.IComportamentos
	tempoComportamento  float32
}

func NovoInimigo(box rl.Rectangle) *Inimigo {

	listaComportamentos := []comportamentos.IComportamentos{
		PERSEGUIR: comportamentos.ComportamentoFunc(comportamentos.PerseguirFunc),
		PATRULHAR: &comportamentos.IAPatrulhar{
			Pontos: []rl.Vector2{
				{X: box.X, Y: box.Y},
				{X: box.X + 100, Y: box.Y + 100},
				{X: box.X + 100, Y: box.Y},
				{X: box.X, Y: box.Y + 100},
			},
		},
		DESCANSAR: comportamentos.ComportamentoFunc(comportamentos.DescansarFunc),
	}

	return &Inimigo{
		Personagem: *NovoPersonagem(
			box,
			140,
			200,
			rl.Red,
			nil,
		),
		indiceComportamento: int(rl.GetRandomValue(0, int32(len(listaComportamentos)-1))),
		listaComportamentos: listaComportamentos,
	}
}

func (i *Inimigo) ControleIA(alvo interfaces.IPersonagem) {
	if i.listaComportamentos[i.indiceComportamento] != nil {
		comportamento := i.listaComportamentos[i.indiceComportamento]
		comportamento.Executar(i, alvo.Posicao(), rl.GetFrameTime())
	}

}

// sobrescreve metodos da interface IOBJETOS
func (i *Inimigo) Reacao(alvo interfaces.IPersonagem) {
	// mordeu o jogador, então causa dano e recupera fome
	alvo.SofrerDano(i.dano)
	i.estados[FOME] = 100
	i.indiceComportamento = DESCANSAR
}

func (i *Inimigo) Atualizar() {
	i.Personagem.Atualizar()

	// atualizar tempo do comportamento
	i.tempoComportamento += 1 * rl.GetFrameTime()

	// depois que passa 5 segundos muda comportamento
	if i.tempoComportamento > 5 {
		i.indiceComportamento = (i.indiceComportamento + 1) % len(i.listaComportamentos)
		i.tempoComportamento = 0
	}

	// se estiver com fome o comportamento é exclusivo de perseguir
	if i.estados[FOME] < 70 {
		i.indiceComportamento = PERSEGUIR
	}

}

func (i *Inimigo) Desenhar() {
	i.Personagem.Desenhar()

	rl.DrawText(
		fmt.Sprintf("%s :  %02.02f", IndicesComportamento(i.indiceComportamento), i.tempoComportamento),
		i.Box.ToInt32().X-i.Box.ToInt32().Width, i.Box.ToInt32().Y-i.Box.ToInt32().Height-int32(32),
		10,
		rl.Red)

	rl.DrawRectangle(i.Box.ToInt32().X-(i.Box.ToInt32().Width/2), i.Box.ToInt32().Y-(i.Box.ToInt32().Height/2), i.Box.ToInt32().Width, i.Box.ToInt32().Height, i.cor)
	//i.objeto.Desenhar()
	//o.sprite.Draw(o.box)

}
