package main

import rl "github.com/gen2brain/raylib-go/raylib"

type tile struct {
	position rl.Vector2
	size     int
	color    rl.Color
	value    int8
	solid    bool
}

func (t *tile) Load() {
	t.position = rl.Vector2{X: 0, Y: 0}
	t.size = 32
	t.color = rl.Black
	t.value = 0
	t.solid = false
}
