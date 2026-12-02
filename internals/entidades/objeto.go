package entidades

import (
	"example.com/gosnake/internals/sprites"
	rl "github.com/gen2brain/raylib-go/raylib"
)

type ObjetoBase struct {
	Box    rl.Rectangle
	Dead   bool
	Sprite sprites.Sprite
}

func NewObjetoBase(box rl.Rectangle, sprite sprites.Sprite) ObjetoBase {
	return ObjetoBase{
		Box:    box,
		Dead:   false,
		Sprite: sprite,
	}
}

func (o *ObjetoBase) Load() {

	o.Box = rl.Rectangle{X: 0, Y: 0, Width: 32, Height: 32}
}

func (o *ObjetoBase) Move() {

}

func (o *ObjetoBase) Draw() {

	o.Sprite.Draw(o.Box)

}

func (o *ObjetoBase) CheckCollision(target *Character) bool {

	return rl.CheckCollisionCircles(
		rl.Vector2{
			X: target.Box.X,
			Y: target.Box.Y},
		target.Box.Width/2,

		rl.Vector2{
			X: o.Box.X,
			Y: o.Box.Y},
		o.Box.Width/2)

}

func (o *ObjetoBase) CollisionReact() {

}

func (o *ObjetoBase) Kill() {
	o.Dead = true
}

func (o *ObjetoBase) RandomPosition(maxX int, maxY int) {
	o.Dead = false
	if maxX < 1 {
		maxX = 1
	}
	if maxY < 1 {
		maxY = 1
	}

	o.Box.X = float32(rl.GetRandomValue(1, int32(maxX)) * 32)
	o.Box.Y = float32(rl.GetRandomValue(1, int32(maxY)) * 32)

}

func (o *ObjetoBase) Position() rl.Vector2 {

	return rl.Vector2{X: o.Box.X, Y: o.Box.Y}
}
