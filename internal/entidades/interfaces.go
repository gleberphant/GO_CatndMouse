package entidades

import rl "github.com/gen2brain/raylib-go/raylib"

type ComportamentoIA func(gato *Inimigo, alvo rl.Vector2, dt float32)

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
