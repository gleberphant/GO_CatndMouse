package main

import rl "github.com/gen2brain/raylib-go/raylib"

type tile struct {
	position rl.Vector2
	size     int
	color    rl.Color
	visible  bool
	value    uint8
}
