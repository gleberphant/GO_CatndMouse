package entidades

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	ACTION_IDLE   = 0
	ACTION_MOVE   = 1
	ACTION_ATTACK = 2
)

type Character struct {
	ObjetoBase
	Direcao, Velocidade float64
	Movimento           bool
	Acao                uint8
	VetorVelocidade     rl.Vector2
	Vida                int8
	Pontuacao           int
	CampoVisao          float32
}

func (c *Character) Load() {
	c.ObjetoBase.Load()
	c.Velocidade = 4.0
	c.Acao = ACTION_IDLE

	c.Vida = 10
}

func (c *Character) Move() {

	// moving
	if c.Movimento {
		// calculate direction
		c.Rotate()

		//change position
		c.Box.X += float32(c.Velocidade * math.Sin(c.Direcao))
		c.Box.Y += float32(c.Velocidade * math.Cos(c.Direcao))

	}
}

func (c *Character) UndoMove() {
	c.Box.X -= float32(c.Velocidade * math.Sin(c.Direcao))
	c.Box.Y -= float32(c.Velocidade * math.Cos(c.Direcao))

}

func (c *Character) Rotate() {
	c.Direcao = float64(rl.Vector2LineAngle(
		rl.Vector2Zero(),
		c.VetorVelocidade)) + float64(rl.Deg2rad*90)
}

func (c *Character) MoveX() {
	c.Box.X += float32(c.Velocidade * math.Sin(c.Direcao))
}

func (c *Character) MoveY() {
	c.Box.Y += float32(c.Velocidade * math.Cos(c.Direcao))
}

func (c *Character) UndoX() {
	c.Box.X -= float32(c.Velocidade * math.Sin(c.Direcao))

}
func (c *Character) UndoY() {
	c.Box.Y -= float32(c.Velocidade * math.Cos(c.Direcao))

}

func (c *Character) Draw() {
	rl.DrawCircle(
		int32(c.Box.X),
		int32(c.Box.Y),
		c.Box.Width/2,
		rl.Red)

}

func (c *Character) CollisionReact(target *Character) {
	target.Vida -= 2
}
