package entidades

import rl "github.com/gen2brain/raylib-go/raylib"

//TIPOS DE COMANDOS DAS ENTIDADES
const (
	CIMA int8 = iota
	BAIXO
	ESQUERDA
	DIREITA
	ACAO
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

type IDesenhavel interface {
	Posicao() rl.Vector2
	SetPosicao(posX, posY float32)
	Desenhar()
	Sombra()
}
type IObjeto interface {
	IDesenhavel
	AreaColisao() rl.Rectangle
	ChecarColisao(alvo IObjeto) bool
	Reacao(alvo IPersonagem)
	Atualizar()
}

type IPersonagem interface {
	IObjeto
	SofrerDano(dano int)
	AumentarVida()
	GanharPonto()
	Controle(int8)
}

// para checar se as interfaces estao implementadas
var (
	_ IDesenhavel = (*Jogador)(nil)
	_ IObjeto     = (*Jogador)(nil)
	_ IPersonagem = (*Jogador)(nil)

	_ IDesenhavel = (*Inimigo)(nil)
	_ IObjeto     = (*Inimigo)(nil)
	_ IPersonagem = (*Inimigo)(nil)

	_ IDesenhavel = (*Item)(nil)
	_ IObjeto     = (*Item)(nil)
)
