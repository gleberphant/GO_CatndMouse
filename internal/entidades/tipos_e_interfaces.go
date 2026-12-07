package entidades

import rl "github.com/gen2brain/raylib-go/raylib"

type Colidivel interface {
	Posicao() rl.Vector2
	AreaColisao() rl.Rectangle
}

type ComportamentoIA interface {
	Executar(inimigo *Inimigo, pontoAlvo rl.Vector2, dt float32)
}

type ComportamentoFunc func(inimigo *Inimigo, pontoAlvo rl.Vector2, dt float32)

func (f ComportamentoFunc) Executar(inimigo *Inimigo, pontoAlvo rl.Vector2, dt float32) {
	f(inimigo, pontoAlvo, dt)
}

const (
	PERSEGUIR int = iota
	PATRULHAR
	DESCANSAR
)

type IndicesComportamento int

func (t IndicesComportamento) String() string {
	switch int(t) {
	case PERSEGUIR:
		return "PERSEGUIR"
	case PATRULHAR:
		return "PATRULHAR"
	case DESCANSAR:
		return "DESCANSAR"
	default:
		return "DESCONHECIDO"
	}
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

const (
	INVENCIVEL int = iota
	FOME
	FRACO
	ARMADURA
)

type EstadoTipo int

func (e EstadoTipo) String() string {
	switch int(e) {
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
	_ Colidivel = (*Jogador)(nil)
	_ Colidivel = (*Inimigo)(nil)
	_ Colidivel = (*Item)(nil)
)
