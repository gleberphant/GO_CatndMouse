package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type Item struct {
	ObjectBase
}

func (s *Item) Load() {
	s.ObjectBase.Load()
	s.box.Width = 24
	s.box.Height = 16

	s.color = rl.Color{
		R: uint8(rl.GetRandomValue(1, 255)),
		G: uint8(rl.GetRandomValue(1, 255)),
		B: uint8(rl.GetRandomValue(1, 255)),
		A: 255,
	}
}

func (s *Item) CollisionReact() {
	s.Kill()
}
