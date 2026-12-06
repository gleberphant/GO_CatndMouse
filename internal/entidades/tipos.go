package entidades

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/interfaces"
)

type IndicesComportamento int

func (t IndicesComportamento) String() string {
	return [...]string{"PERSEGUIR", "PATRULHAR", "DESCANSAR", ""}[t]
}

// TIPOS DE COMANDOS DAS ENTIDADES
const (
	CIMA uint8 = iota
	BAIXO
	ESQUERDA
	DIREITA
	ACAO
)

type Estado struct {
	Tempo float32
	Cor   rl.Color
}

var CorEstados = []rl.Color{
	INVENCIVEL: rl.Yellow,
	FOME:       rl.Red,
	FRACO:      rl.White,
	ARMADURA:   rl.Blue,
}

type EstadoTipo int

const (
	INVENCIVEL EstadoTipo = iota
	FOME
	FRACO
	ARMADURA
)

func (e EstadoTipo) String() string {
	switch e {
	case INVENCIVEL:
		return "INVENCIVEL"
	case FOME:
		return "FOME"
	case FRACO:
		return "FRACO" // sofre dano dobrado
	case ARMADURA:
		return "ARMADURA" // sofre dano metade
	default:
		return "desconhecido"
	}
}

var (
	_ interfaces.IDesenhavel = (*Jogador)(nil)
	_ interfaces.IObjeto     = (*Jogador)(nil)
	_ interfaces.IPersonagem = (*Jogador)(nil)

	_ interfaces.IDesenhavel = (*Inimigo)(nil)
	_ interfaces.IObjeto     = (*Inimigo)(nil)
	_ interfaces.IPersonagem = (*Inimigo)(nil)
	_ interfaces.IInimigo    = (*Inimigo)(nil)

	_ interfaces.IDesenhavel = (*Item)(nil)
	_ interfaces.IObjeto     = (*Item)(nil)
)
