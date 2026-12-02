package entidades

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/sprites"
)

type Objeto struct {
	box    rl.Rectangle
	sprite sprites.Sprite
	dead   bool
}

func NovoObjetoBase(box rl.Rectangle, sprite sprites.Sprite) *Objeto {
	return &Objeto{
		box:    box,
		sprite: sprite,
		dead:   true,
	}

}

func (o *Objeto) Mover() {

}

func (o *Objeto) Desenhar() {
	rl.DrawCircleGradient(o.box.ToInt32().X, o.box.ToInt32().Y, 32, rl.Black, rl.Blue)
	//o.sprite.Draw(o.box)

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

}

func (o *Objeto) Matar() {
	o.dead = true

}

func (o *Objeto) RandomPosition(maxX int, maxY int) {
	o.dead = false

	o.box.X = float32(rl.GetRandomValue(1, int32(maxX)) * 32)
	o.box.Y = float32(rl.GetRandomValue(1, int32(maxY)) * 32)

}
