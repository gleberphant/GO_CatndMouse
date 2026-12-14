package entidades

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type AcaoTipo uint8

const (
	PARADO AcaoTipo = iota
	ANDAR
	CORRER
	DORMIR
	ATAQUE
)

func (a AcaoTipo) String() string {

	return [...]string{
		PARADO: "parado",
		ANDAR:  "andar",
		CORRER: "correr",
		DORMIR: "dormir",
		ATAQUE: "ataque",
	}[a]

	// switch a {
	// case ANDAR: return "andar"
	// case CORRER:return "correr"
	// case PARADO:
	// 	return "parado"
	// case DORMIR:
	// 	return "dormir"
	// case ATAQUE:
	// 	return "ataque"
	// default:
	// 	return ""
	// }
}

type IDesenho interface {
	Posicao() rl.Vector2
	Sombra()
	Desenhar()
}

type IColidivel interface {
	AreaColisao() rl.Rectangle
	ChecarColisao(IColidivel) bool
	Reacao(*Personagem)
}

type IAtualizavel interface {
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
	_ IColidivel = (*Jogador)(nil)
	_ IColidivel = (*Inimigo)(nil)
	_ IColidivel = (*Item)(nil)
)
