package main

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)


const (
	ACTION_IDLE   = 0
	ACTION_MOVE   = 1
	ACTION_ATTACK = 2
)

type character struct {
	collision  rl.Rectangle
	color      rl.Color
	dir, speed float64
	move       bool
	action     uint8
	moveTarget rl.Vector2
}

func (c *character) initChar() {
	c.collision = rl.Rectangle{X: 400, Y: 280, Width: 40, Height: 40}
	c.color = rl.Red
	c.dir, c.speed = 0.0, 3.0
	c.moveTarget = rl.Vector2{X: 1.0, Y: 1.0}
	c.move = false
}

func (c *character) randomPosition() {
	c.collision.X = float32(rl.GetRandomValue(40, int32(rl.GetScreenWidth())-40))
	c.collision.Y = float32(rl.GetRandomValue(40, int32(rl.GetScreenHeight())-40))
	c.collision.Width = float32(20)
	c.collision.Height = float32(20)

	c.color.R = uint8(rl.GetRandomValue(100, 200))
	c.color.G = uint8(rl.GetRandomValue(100, 200))
	c.color.B = uint8(rl.GetRandomValue(100, 200))
	c.color.A = 255
}

func (c *character) updateCharacter() {
	
	// moving
	if c.move {
		// calculate direction
		c.dir = float64(rl.Vector2LineAngle(
			rl.Vector2Zero(),
			c.moveTarget) * -1.0)

		//change position
		c.collision.X += float32(c.speed * math.Sin(c.dir))
		c.collision.Y += float32(c.speed * math.Cos(c.dir))

		//c.moveTarget = rl.Vector2Zero()
		//c.move = false
	}
}

func (c *character) drawCharacter() {
	rl.DrawCircle(
		int32(c.collision.X),
		int32(c.collision.Y),
		c.collision.Width/2,
		c.color)
}
