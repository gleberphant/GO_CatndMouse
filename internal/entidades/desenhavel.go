package entidades

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/gleberphant/go-cat-and-mouse/internal/sprites"
)

type desenhavel struct {
	Box    rl.Rectangle
	Morto  bool
	sprite *sprites.Sprite
	cor    rl.Color
}

func NovoDesenhavel(box rl.Rectangle, cor rl.Color, sprite *sprites.Sprite) *desenhavel {
	return &desenhavel{
		Box:    box,
		sprite: sprite,
		cor:    cor,
	}
}

// interfacae desenhavel
func (o *desenhavel) Posicao() rl.Vector2 {
	return rl.Vector2{X: o.Box.X, Y: o.Box.Y}
}
func (o *desenhavel) SetPosicao(posX float32, posY float32) {
	o.Box.X = posX
	o.Box.Y = posY
}

func (o *desenhavel) Desenhar() {
	rl.DrawCircle(
		int32(o.Box.X),
		int32(o.Box.Y),
		2,
		rl.White)

}

func (o *desenhavel) Sombra() {
	rl.DrawCircleLines(
		int32(o.Box.X),
		int32(o.Box.Y),
		8,
		rl.Yellow)

}
