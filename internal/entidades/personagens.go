package entidades

import (
	"fmt"
	"math"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/sprites"
)

type Personagem struct {
	objeto
	MoverBool bool
	AcaoTipo  uint8

	RaioVisao       float32
	Direcao         rl.Vector2
	AnguloDirecao   float64
	Velocidade      float32
	posicaoAnterior rl.Vector2
	posicaoProxima  rl.Vector2

	Vidas   int
	dano    int
	estados []float32
}

func NovoPersonagem(
	box rl.Rectangle,
	velocidade float32,
	raiovisao float32,
	cor rl.Color,
	sprite *sprites.Sprite,
) *Personagem {

	return &Personagem{
		objeto:          *NovoObjeto(box, cor, sprite),
		posicaoAnterior: rl.Vector2{X: box.X, Y: box.Y},
		Vidas:           3,
		RaioVisao:       raiovisao,
		Velocidade:      velocidade,
		dano:            1,
		estados: []float32{
			INVENCIVEL: -1,
			FOME:       100,
			FRACO:      -1,
			ARMADURA:   -1,
		},
	}
}

// metodos da interface PERSONAGEM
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
	o.estados[FOME] = min(o.estados[FOME]+10, 100)
}

func (o *Personagem) Controle(direcao uint8) {

	//	o.movimentos[direcao](o)
	switch direcao {
	case CIMA:
		o.Direcao.Y -= 1

	case BAIXO:
		o.Direcao.Y += 1

	case ESQUERDA:
		o.Direcao.X -= 1

	case DIREITA:
		o.Direcao.X += 1

	default:

	}

	if o.Direcao.X != 0 || o.Direcao.Y != 0 {
		o.MoverBool = true
	}
}

// sobrescreve metodos da interface IOBJETOS
func (o *Personagem) SetPosicao(posX float32, posY float32) {
	o.objeto.SetPosicao(posX, posY)
	o.posicaoAnterior.X = o.Box.X
	o.posicaoAnterior.Y = o.Box.Y
}
func (o *Personagem) Atualizar() {

	frameTime := rl.GetFrameTime()
	if o.Vidas < 1 {
		o.Morto = true
		return
	}
	// diminuir o coold down de todos estados. e remover quando chegar a zero
	for t := range o.estados {

		switch EstadoTipo(t) {
		// FOME REDUZ POR GASTO CALÓRICO
		case FOME:
			var gastoCalorico float32 = 1
			if o.MoverBool {
				gastoCalorico += 2.2
			}
			o.estados[FOME] = max(
				0,
				o.estados[FOME]-(gastoCalorico*frameTime),
			)
		// DEMAIS ESTADOS REDUZEM POR TEMPO
		default:
			if o.estados[t] > 0 {
				o.estados[t] -= 1 * frameTime
			}
		}
	}

	// movimentar
	o.AnguloDirecao = math.Atan2(float64(o.Direcao.X), float64(o.Direcao.Y))

	if o.MoverBool {
		// calcula angulo direção
		o.posicaoAnterior.X = o.Box.X
		o.posicaoAnterior.Y = o.Box.Y
		//cacula velocidade em cada eixo

		velocidade := o.Velocidade

		if o.estados[FOME] < 80 {
			velocidade += 100 - o.estados[FOME] + 1
		}

		o.Box.X += velocidade * float32(math.Sin(o.AnguloDirecao)) * frameTime
		o.Box.Y += velocidade * float32(math.Cos(o.AnguloDirecao)) * frameTime

		o.Direcao.X = 0
		o.Direcao.Y = 0
		o.MoverBool = false
	}

}

func (o *Personagem) Desenhar() {
	var ordem uint8 = 1

	/// desenha efeitos de status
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
