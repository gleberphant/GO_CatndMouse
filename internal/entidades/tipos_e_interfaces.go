package entidades

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type Colidivel interface {
	ChecarColisao(*Jogador) bool
	Reacao(*Jogador)
	Atualizar(float32)
	EstaMorto() bool
}

// TIPOS DE COMANDOS DAS ENTIDADES
type Direcao uint8

const (
	CIMA Direcao = iota
	BAIXO
	ESQUERDA
	DIREITA
	ACAO
)

type Efeitos struct {
	Tempo float32
	Cor   rl.Color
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
	_ Colidivel = (*Jogador)(nil)
	_ Colidivel = (*Inimigo)(nil)
	_ Colidivel = (*Item)(nil)
)
