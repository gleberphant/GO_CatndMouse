package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type item struct {
	rec   rl.Rectangle
	color rl.Color
}

func (b *item) initItem() {
	b.rec = rl.Rectangle{X: 0, Y: 0, Width: 0, Height: 0}
	b.color = rl.Color{R: 0, G: 0, B: 0, A: 255}
}

func (b *item) randomPosition() {
	b.rec.X = float32(rl.GetRandomValue(40, int32(rl.GetScreenWidth())-40))
	b.rec.Y = float32(rl.GetRandomValue(40, int32(rl.GetScreenHeight())-40))
	b.rec.Width = float32(20)
	b.rec.Height = float32(20)

	b.color.R = uint8(rl.GetRandomValue(150, 250))
	b.color.G = uint8(rl.GetRandomValue(150, 250))
	b.color.B = uint8(rl.GetRandomValue(150, 250))
	b.color.A = 255
}

func (b *item) drawItem() {
	rl.DrawRectangle(
		int32(b.rec.X),
		int32(b.rec.Y),
		int32(b.rec.Width),
		int32(b.rec.Height),
		b.color)
}

func (b *item) checkCollision(target *character) {

}
