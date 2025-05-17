package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type item struct {
	ObjectBase
}

func (s *item) Load() {
	s.ObjectBase.Load()
	s.box.Width = 16
	s.box.Height = 16
}
func (s *item) Draw() {
	rl.DrawRectangle(
		int32(s.box.X),
		int32(s.box.Y),
		int32(s.box.Width),
		int32(s.box.Height),
		s.color)

}

func (s *item) CollisionEffect(target *character) {
	s.Kill()
	target.score++
}
