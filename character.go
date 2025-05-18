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
	directionAngle, speed float64
	move                  bool
	action                uint8
	velocity              rl.Vector2
	life                  int8
	score                 int
}

func (c *character) Load() {
	c.ObjectBase.Load()
	c.directionAngle, c.speed = 0.0, 4.0
	c.move = false
	c.action = ACTION_IDLE
	c.velocity = rl.Vector2{X: 0.0, Y: 0.0}
	c.color = rl.Red
	c.life = 10
	// c.score = 0
}

func (c *character) Move() {

	// moving
	if c.move {
		// calculate direction
		c.Rotate()

		//change position
		c.box.X += float32(c.speed * math.Sin(c.directionAngle))
		c.box.Y += float32(c.speed * math.Cos(c.directionAngle))

	}
}

func (c *character) UndoMove() {
	c.box.X -= float32(c.speed * math.Sin(c.directionAngle))
	c.box.Y -= float32(c.speed * math.Cos(c.directionAngle))

}

func (c *character) Rotate() {
	c.directionAngle = float64(rl.Vector2LineAngle(
		rl.Vector2Zero(),
		c.velocity)) + float64(rl.Deg2rad*90)
}

func (c *character) MoveX() {
	c.box.X += float32(c.speed * math.Sin(c.directionAngle))
}

func (c *character) MoveY() {
	c.box.Y += float32(c.speed * math.Cos(c.directionAngle))
}

func (c *character) UndoX() {
	c.box.X -= float32(c.speed * math.Sin(c.directionAngle))

}
func (c *character) UndoY() {
	c.box.Y -= float32(c.speed * math.Cos(c.directionAngle))

}

func (c *character) Draw() {
	rl.DrawCircle(
		int32(c.box.X),
		int32(c.box.Y),
		c.box.Width/2,
		c.color)

	rl.DrawCircleLines(
		int32(c.box.X),
		int32(c.box.Y),
		c.box.Width/2,
		rl.Black)
}

func (c *character) CollisionEffect(target *character) {
	target.life -= 3
}
