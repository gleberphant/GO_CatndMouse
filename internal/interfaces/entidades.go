package interfaces

import rl "github.com/gen2brain/raylib-go/raylib"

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
	Controle(uint8)
}

type IInimigo interface {
	IPersonagem
	ControleIA(alvo IPersonagem)
}

// para checar se as interfaces estao implementadas
