package main

import rl "github.com/gen2brain/raylib-go/raylib"

type tile struct {
	position rl.Vector2
	color    rl.Color
	size     int
	visible  bool
}
