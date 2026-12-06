package entidades

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
)

// var estados = map[EstadoTipo]float32{
// 	INVENCIVEL: 0.0,
// 	FOME:       0.0,
// 	FRACO:      0.0,
// 	ARMADURA:   0.0,
// }

type Personagem struct {
	objeto

	MoverBool bool
	AcaoTipo  uint8
	Direcao   rl.Vector2

	AnguloDirecao float64 // angulo da direção
	Velocidade    float64

	posicaoAnterior rl.Vector2
	posicaoProxima  rl.Vector2

	Vidas int
	dano  int

	estados []float32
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
		dano:            1,
		estados: []float32{
			INVENCIVEL: -1,
			FOME:       100,
			FRACO:      -1,
			ARMADURA:   -1,
		},
	}
}

func (o *Personagem) CausarDano(alvo IPersonagem) {
	alvo.SofrerDano(o.dano)
}

func (o *Personagem) SofrerDano(dano int) {

	if o.estados[INVENCIVEL] > 0 {
		return
	}

	o.Vidas = max(0, o.Vidas-dano)
	o.estados[INVENCIVEL] = 2.0

}

func (o *Personagem) AumentarVida() {
	o.Vidas = min(o.Vidas+1, 10)
}
func (o *Personagem) GanharPonto() {

}

func (o *Personagem) SetPosicao(posX float32, posY float32) {
	o.objeto.SetPosicao(posX, posY)
	o.posicaoAnterior.X = o.Box.X
	o.posicaoAnterior.Y = o.Box.Y
}

func (o *Personagem) Mover(direcao int8) {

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
	if o.Direcao.X != 0 || o.Direcao.Y != 0 {
		o.MoverBool = true
	}
}

func (o *Personagem) Atualizar() {

	frameTime := rl.GetFrameTime()

	gastoCalorico := 1

	if o.MoverBool {
		gastoCalorico += 2

	}

	// diminuir o coold down de todos estados. e remover quando chegar a zero
	for t := range o.estados {

		switch EstadoTipo(t) {
		case FOME:

			o.estados[FOME] = max(
				0,
				o.estados[FOME]-float32(gastoCalorico)*frameTime,
			)

		default:
			if o.estados[t] > 0 {
				o.estados[t] -= 1 * frameTime
			}
		}
	}

	if o.Vidas < 1 {
		o.Morto = true
	}

	o.AnguloDirecao = math.Atan2(float64(o.Direcao.X), float64(o.Direcao.Y))

	if o.MoverBool {
		// calcula angulo direção
		o.posicaoAnterior.X = o.Box.X
		o.posicaoAnterior.Y = o.Box.Y

		o.Box.X += float32(o.Velocidade*math.Sin(o.AnguloDirecao)) * frameTime
		o.Box.Y += float32(o.Velocidade*math.Cos(o.AnguloDirecao)) * frameTime

		o.Direcao.X = 0
		o.Direcao.Y = 0
		o.MoverBool = false
	}

}

func (o *Personagem) Desenhar() {
	var ordem uint8 = 1
	for index, tempo := range o.estados {

		if tempo < 0 {
			continue
		}

		if EstadoTipo(index) == FOME && tempo > 80 {
			continue

		}

		rl.DrawText(
			fmt.Sprintf("%s %02.02f", EstadoTipo(index), tempo),
			o.Box.ToInt32().X-o.Box.ToInt32().Width, o.Box.ToInt32().Y-o.Box.ToInt32().Height-int32(ordem*16),
			10,
			CorEstados[index])

		rl.DrawCircleLines(
			o.Box.ToInt32().X,
			o.Box.ToInt32().Y,
			o.Box.Width+(float32(ordem)*2),
			CorEstados[index])
		ordem++
	}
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
