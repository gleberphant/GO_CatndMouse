package entidades

import (
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	CIMA int8 = iota
	BAIXO
	ESQUERDA
	DIREITA
)

type Personagem struct {
	objeto

	MoverBool bool
	AcaoTipo  uint8
	Direcao   rl.Vector2

	AnguloDirecao float64 // angulo da direção
	Velocidade    float64

	posicaoAnterior rl.Vector2
	posicaoProxima  rl.Vector2

	Vidas           int
	dano            int
	invencivel      bool
	tempoInvencível float32
}

func NovoPersonagem(box rl.Rectangle, cor rl.Color) *Personagem {
	return &Personagem{
		objeto: objeto{
			Box:    box,
			sprite: nil,
			cor:    cor,
			Morto:  false,
		},
		posicaoAnterior: rl.Vector2{X: box.X, Y: box.Y},
		Vidas:           3,
		Velocidade:      220,
		invencivel:      false,
		dano:            1,
	}
}

func (o *Personagem) CausarDano(alvo IPersonagem) {
	alvo.SofrerDano(o.dano)
}

func (o *Personagem) SofrerDano(dano int) {
	if o.invencivel {
		return
	}
	o.Vidas -= min(o.Vidas, dano)

	rl.TraceLog(rl.LogDebug, "Sofreu dano %T > %d", o, dano)

	o.invencivel = true
	o.tempoInvencível = 2.0

}

func (o *Personagem) AumentarVida() {
	o.Vidas++
}
func (o *Personagem) GanharPonto() {

}

func (o *Personagem) SetPosicao(posX float32, posY float32) {
	o.objeto.SetPosicao(posX, posY)
	o.posicaoAnterior.X = o.Box.X
	o.posicaoAnterior.Y = o.Box.Y
}

func (o *Personagem) Mover(direcao int8) {
	o.MoverBool = true
	switch direcao {
	case CIMA:
		o.Direcao.Y -= 1

	case BAIXO:
		o.Direcao.Y += 1

	case ESQUERDA:
		o.Direcao.X -= 1

	case DIREITA:
		o.Direcao.X += 1

	}

}

func (o *Personagem) Atualizar() {

	// diminuir o coold down da invencilibildiade
	if o.invencivel {
		o.tempoInvencível -= rl.GetFrameTime()
		if o.tempoInvencível < 0 {
			o.invencivel = false
		}

	}

	if o.Vidas < 1 {
		rl.TraceLog(rl.LogDebug, "morreu %T", o)
		o.Morto = true
	}

	o.AnguloDirecao = math.Atan2(float64(o.Direcao.X), float64(o.Direcao.Y))

	if o.Direcao.X != 0 || o.Direcao.Y != 0 {
		// calcula angulo direção

		o.posicaoAnterior.X = o.Box.X
		o.posicaoAnterior.Y = o.Box.Y

		o.Box.X += float32(o.Velocidade*math.Sin(o.AnguloDirecao)) * rl.GetFrameTime()
		o.Box.Y += float32(o.Velocidade*math.Cos(o.AnguloDirecao)) * rl.GetFrameTime()

		o.Direcao.X = 0
		o.Direcao.Y = 0
	}

	o.MoverBool = false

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
