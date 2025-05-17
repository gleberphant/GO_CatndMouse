package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type OBJECT interface {
	Load()
	Move()
	Draw()
	CheckCollision(target *character)
	CollisionEffect(target *character)
	Kill()
}

type ObjectBase struct {
	box   rl.Rectangle
	color rl.Color
	dead  bool
}

func (o *ObjectBase) Load() {
	o.box = rl.Rectangle{X: 0, Y: 0, Width: 32, Height: 32}
	o.color = rl.Color{
		R: uint8(rl.GetRandomValue(1, 255)),
		G: uint8(rl.GetRandomValue(1, 255)),
		B: uint8(rl.GetRandomValue(1, 255)),
		A: 255}
	o.dead = false
}

func (o *ObjectBase) Move() {

}

func (o *ObjectBase) Draw() {
	rl.DrawRectangle(
		int32(o.box.X),
		int32(o.box.Y),
		int32(o.box.Width),
		int32(o.box.Height),
		o.color)

}

func (o *ObjectBase) CheckCollision(target *character) bool {

	return rl.CheckCollisionCircles(
		rl.Vector2{
			X: target.box.X,
			Y: target.box.Y},
		target.box.Width/2,

		rl.Vector2{
			X: o.box.X + (o.box.Width / 2),
			Y: o.box.Y + (o.box.Width / 2)},
		o.box.Width/2)

}

func (o *ObjectBase) CollisionEffect(target *character) {

}

func (o *ObjectBase) Kill() {
	o.dead = true
}

func (o *ObjectBase) RandomPosition(maxX int32, maxY int32) {
	o.dead = false

	o.box.X = float32(rl.GetRandomValue(1, maxX) * 32)
	o.box.Y = float32(rl.GetRandomValue(1, maxY) * 32)

}
