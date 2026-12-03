package entidades

import rl "github.com/gen2brain/raylib-go/raylib"

type Personagem struct {
	objeto

	MoverBool bool
	Acao      uint8

	Direcao    float32
	Velocidade float32
}

func NovoPersonagem(box rl.Rectangle, cor rl.Color) *Personagem {
	return &Personagem{
		objeto: objeto{
			Box:    box,
			sprite: nil,
			cor:    cor,
		},
	}
}

func (o *Personagem) Mover() {

}

// const (
// 	ACTION_IDLE   = 0
// 	ACTION_MOVE   = 1
// 	ACTION_ATTACK = 2
// )

// type Character struct {
// 	Objeto
// 	AngloDirecao, speed float64
// 	MoverBool           bool
// 	Acao                uint8
// 	Velocidade          rl.Vector2
// 	Vida                int8
// 	Pontuacao           int
// 	Visao               float32
// }

// func (c *Character) Load() {
// 	c.ObjectBase.Load()
// 	c.speed = 4.0
// 	c.Acao = ACTION_IDLE

// 	c.Vida = 10
// }

// func (c *Character) Move() {

// 	// moving
// 	if c.MoverBool {
// 		// calculate directrl.Rectangle{}
// 		c.Rotate()

// 		//change position
// 		c.box.X += float32(c.speed * math.Sin(c.AngloDirecao))
// 		c.box.Y += float32(c.speed * math.Cos(c.AngloDirecao))

// 	}
// }

// func (c *Character) UndoMove() {
// 	c.box.X -= float32(c.speed * math.Sin(c.AngloDirecao))
// 	c.box.Y -= float32(c.speed * math.Cos(c.AngloDirecao))

// }

// func (c *Character) Rotate() {
// 	c.AngloDirecao = float64(rl.Vector2LineAngle(
// 		rl.Vector2Zero(),
// 		c.Velocidade)) + float64(rl.Deg2rad*90)
// }

// func (c *Character) MoveX() {
// 	c.box.X += float32(c.speed * math.Sin(c.AngloDirecao))
// }

// func (c *Character) MoveY() {
// 	c.box.Y += float32(c.speed * math.Cos(c.AngloDirecao))
// }

// func (c *Character) UndoX() {
// 	c.box.X -= float32(c.speed * math.Sin(c.AngloDirecao))

// }
// func (c *Character) UndoY() {
// 	c.box.Y -= float32(c.speed * math.Cos(c.AngloDirecao))

// }

// func (c *Character) Draw() {
// 	rl.DrawCircle(
// 		int32(c.box.X),
// 		int32(c.box.Y),
// 		c.box.Width/2,
// 		rl.Red)

// }

// func (c *Character) CollisionReact(target *Character) {
// 	target.Vida -= 2
// }
