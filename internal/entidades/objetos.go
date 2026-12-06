package entidades

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/gleberphant/go-cat-and-mouse/internal/sprites"
)

type objeto struct {
	Box    rl.Rectangle
	Morto  bool
	sprite *sprites.Sprite
	cor    rl.Color
}

func (o *objeto) SetPosicao(posX float32, posY float32) {
	o.Box.X = posX
	o.Box.Y = posY
}

func (o *objeto) AreaColisao() rl.Rectangle {
	return o.Box
}

func (o *objeto) Posicao() rl.Vector2 {
	return rl.Vector2{X: o.Box.X, Y: o.Box.Y}
}

func (o *objeto) ChecarColisao(alvo Colidivel) bool {

	return rl.CheckCollisionCircles(
		alvo.Posicao(),
		alvo.AreaColisao().Width/2,
		o.Posicao(),
		o.AreaColisao().Width/2)

}

func (o *objeto) Reacao(alvo IPersonagem) {

}

func (o *objeto) Atualizar() {}

func (o *objeto) Desenhar() {
	rl.DrawCircle(
		int32(o.Box.X),
		int32(o.Box.Y),
		2,
		rl.White)

}
