package entidades

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/sprites"
)

type Object interface {
	Load()
	Move()
	Draw()
	Kill()

	CheckCollision(target *Character)
	CollisionReact()
}

type ObjectBase struct {
	box    rl.Rectangle
	dead   bool
	sprite sprites.Sprite
}

func NovoObjetoBase(box rl.Rectangle, dead bool, sprite sprites.Sprite) *ObjectBase {
	return &ObjectBase{
		box:    box,
		dead:   dead,
		sprite: sprite,
	}

}

func (o *ObjectBase) Load() {

	o.box = rl.Rectangle{X: 0, Y: 0, Width: 32, Height: 32}
}

func (o *ObjectBase) Move() {

}

func (o *ObjectBase) Draw() {

	o.sprite.Draw(o.box)

}

func (o *ObjectBase) CheckCollision(target *Character) bool {

	return rl.CheckCollisionCircles(
		rl.Vector2{
			X: target.box.X,
			Y: target.box.Y},
		target.box.Width/2,

		rl.Vector2{
			X: o.box.X,
			Y: o.box.Y},
		o.box.Width/2)

}

func (o *ObjectBase) CollisionReact() {

}

func (o *ObjectBase) Kill() {
	o.dead = true
}

func (o *ObjectBase) RandomPosition(maxX int, maxY int) {
	o.dead = false

	o.box.X = float32(rl.GetRandomValue(1, int32(maxX)) * 32)
	o.box.Y = float32(rl.GetRandomValue(1, int32(maxY)) * 32)

}

func (o *ObjectBase) position() rl.Vector2 {

	return rl.Vector2{X: o.box.X, Y: o.box.Y}
}
