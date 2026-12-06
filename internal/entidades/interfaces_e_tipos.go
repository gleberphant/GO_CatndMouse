package entidades

import rl "github.com/gen2brain/raylib-go/raylib"

const (
	CIMA int8 = iota
	BAIXO
	ESQUERDA
	DIREITA
)

type ComportamentoIA func(gato *Inimigo, alvo rl.Vector2, dt float32)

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

type IObjeto interface {
	Desenhavel
	Posicionavel
	Colidivel
	Movel
}

type Desenhavel interface {
	Desenhar()
	Sombra()
}

type Posicionavel interface {
	Posicao() rl.Vector2
	SetPosicao(posX, posY float32)
	Atualizar()
}

type Colidivel interface {
	Posicao() rl.Vector2
	AreaColisao() rl.Rectangle
	ChecarColisao(alvo Colidivel) bool
	Reacao(alvo IPersonagem)
}

type Movel interface {
	Mover(int8)
	Atualizar()
}
type IPersonagem interface {
	Colidivel
	CausarDano(alvo IPersonagem)
	SofrerDano(dano int)
	AumentarVida()
	GanharPonto()
}

// para checar se as interfaces estao implementadas
var (
	_ Desenhavel   = (*Jogador)(nil)
	_ Movel        = (*Jogador)(nil)
	_ Posicionavel = (*Jogador)(nil)
	_ Colidivel    = (*Jogador)(nil)

	_ Desenhavel   = (*Inimigo)(nil)
	_ Movel        = (*Inimigo)(nil)
	_ Posicionavel = (*Inimigo)(nil)
	_ Colidivel    = (*Inimigo)(nil)

	_ Desenhavel   = (*Item)(nil)
	_ Posicionavel = (*Item)(nil)
	_ Colidivel    = (*Item)(nil)
)
