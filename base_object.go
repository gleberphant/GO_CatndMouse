package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type OBJECT interface {
	Load()
	Update()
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

func (s *ObjectBase) Load() {
	s.box = rl.Rectangle{X: 0, Y: 0, Width: 0, Height: 0}
	s.color = rl.Color{R: 0, G: 0, B: 0, A: 255}
	s.dead = false
}

func (s *ObjectBase) Update() {

}

func (s *ObjectBase) Draw() {
	rl.DrawRectangle(
		int32(s.box.X),
		int32(s.box.Y),
		int32(s.box.Width),
		int32(s.box.Height),
		s.color)

}

func (s *ObjectBase) CheckCollision(target *character) bool {

	return rl.CheckCollisionCircles(
		rl.Vector2{
			X: target.box.X,
			Y: target.box.Y},
		target.box.Width/2,

		rl.Vector2{
			X: s.box.X + (s.box.Width / 2),
			Y: s.box.Y + (s.box.Width / 2)},
		s.box.Width/2)

}

func (s *ObjectBase) CollisionEffect(target *character) {

}

func (s *ObjectBase) Kill() {
	s.dead = true
}

func (s *ObjectBase) RandomPosition() {
	s.dead = false

	s.box.X = float32(rl.GetRandomValue(40, int32(rl.GetScreenWidth())-40))
	s.box.Y = float32(rl.GetRandomValue(40, int32(rl.GetScreenHeight())-40))
	s.box.Width = float32(20)
	s.box.Height = float32(20)

	s.color.R = uint8(rl.GetRandomValue(150, 250))
	s.color.G = uint8(rl.GetRandomValue(150, 250))
	s.color.B = uint8(rl.GetRandomValue(150, 250))
	s.color.A = 255
}
