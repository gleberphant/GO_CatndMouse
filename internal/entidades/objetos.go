package entidades

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/sprites"
)

type Objeto struct {
	box    rl.Rectangle
	sprite *sprites.Sprite
	Morto  bool
	cor    rl.Color
}

func (o *Objeto) Mover() {

}

func (o *Objeto) ChecarColisao(alvo *Objeto) bool {

	return rl.CheckCollisionCircles(
		rl.Vector2{
			X: alvo.box.X,
			Y: alvo.box.Y},
		alvo.box.Width/2,

		rl.Vector2{
			X: o.box.X,
			Y: o.box.Y},
		o.box.Width/2)

}

func (o *Objeto) Reacao() {
	o.Morto = true
}

func (o *Objeto) Desenhar() {
	rl.DrawRectangle(o.box.ToInt32().X, o.box.ToInt32().Y, o.box.ToInt32().Width, o.box.ToInt32().Height, o.cor)

	//o.sprite.Draw(o.box)

}
