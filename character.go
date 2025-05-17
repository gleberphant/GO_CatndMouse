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
	ObjectBase
	dir, speed float64
	move       bool
	action     uint8
	moveTarget rl.Vector2
	life       int8
	score      int
}

func (c *character) Load() {
	c.box = rl.Rectangle{X: 0, Y: 0, Width: 40, Height: 40}
	c.color = rl.Red
	c.dir, c.speed = 0.0, 4.0
	c.moveTarget = rl.Vector2{X: 1.0, Y: 1.0}
	c.move = false
	c.dead = false
	c.life = 100
	c.score = 0
}

func (c *character) Update() {

	// moving
	if c.move {
		// calculate direction
		c.dir = float64(rl.Vector2LineAngle(
			rl.Vector2Zero(),
			c.moveTarget) * -1.0)

		//change position
		c.box.X += float32(c.speed * math.Sin(c.dir))
		c.box.Y += float32(c.speed * math.Cos(c.dir))

		//c.moveTarget = rl.Vector2Zero()
		//c.move = false
	}
}

func (c *character) Draw() {
	rl.DrawCircle(
		int32(c.box.X),
		int32(c.box.Y),
		c.box.Width/2,
		c.color)
}

func (c *character) CollisionEffect(target *character) {
	target.life -= 3
}
