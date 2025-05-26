package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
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
	sprite Sprite
}

func (o *ObjectBase) Load() {

	o.box = rl.Rectangle{X: 0, Y: 0, Width: 32, Height: 32}
}

func (o *ObjectBase) LoadSprite(spritesheet *rl.Texture2D) {
	o.sprite.Load(spritesheet, o.box)
}

func (o *ObjectBase) Move() {

}

func (o *ObjectBase) Draw() {
	rl.DrawCircleLines(int32(o.box.X), int32(o.box.Y), o.box.Width/2, rl.Black)

	o.sprite.Draw(rl.Vector2{X: o.box.X, Y: o.box.Y})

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
