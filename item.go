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
	s.color = rl.Color{
		R: uint8(rl.GetRandomValue(1, 255)),
		G: uint8(rl.GetRandomValue(1, 255)),
		B: uint8(rl.GetRandomValue(1, 255)),
		A: 255,
	}
}
func (s *item) CollisionEffect(target *character) {
	s.Kill()
	target.score++
}
