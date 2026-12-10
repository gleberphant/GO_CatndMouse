package entidades

import (
	"fmt"
	"math"
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/sprites"
)

type Personagem struct {
	base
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
	Estados []Estado

	acaoString   string
	spriteString string
	indexFrame   int
	tempoFrame   float32
}

func NovoPersonagem(
	box rl.Rectangle,
	velocidade float32,
	raiovisao float32,
	cor rl.Color,
	sprite string,
) *Personagem {

	return &Personagem{
		base:            novaBase(box, cor, nil),
		posicaoAnterior: rl.Vector2{X: box.X, Y: box.Y},
		Vidas:           3,
		RaioVisao:       raiovisao,
		Velocidade:      velocidade,
		dano:            1,
		Estados: []Estado{
			INVENCIVEL: {Tempo: -1, Cor: rl.Yellow},
			FOME:       {Tempo: 100, Cor: rl.Red},
			FRACO:      {Tempo: -1, Cor: rl.White},
			ARMADURA:   {Tempo: -1, Cor: rl.Blue},
		},
		spriteString: sprite,
	}
}

// metodos da interface PERSONAGEM
func (o *Personagem) SofrerDano(dano int) {
	if o.Estados[INVENCIVEL].Tempo > 0 {
		return
	}
	o.Vidas = max(0, o.Vidas-dano)

	o.Estados[INVENCIVEL].Tempo = 2.0

}

func (o *Personagem) AumentarVida() {
	o.Vidas = min(o.Vidas+1, 10)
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

// sobrescreve metodos da base
func (o *Personagem) SetPosicao(posX float32, posY float32) {
	o.base.SetPosicao(posX, posY)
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
	for t := range o.Estados {

		switch t {
		// FOME REDUZ POR GASTO CALÓRICO
		case FOME:
			var gastoCalorico float32 = 1
			if o.MoverBool {
				gastoCalorico += 2.2
			}
			o.Estados[FOME].Tempo = max(
				0,
				o.Estados[FOME].Tempo-(gastoCalorico*frameTime),
			)
		// DEMAIS ESTADOS REDUZEM POR TEMPO
		default:
			if o.Estados[t].Tempo > 0 {
				o.Estados[t].Tempo -= 1 * frameTime
			}
		}
	}

	// controlar o fram das animacoes

	o.acaoString = "parado/"
	// movimentar
	if o.MoverBool {
		o.acaoString = "correr/"
		o.AnguloDirecao = math.Atan2(float64(o.Direcao.X), float64(o.Direcao.Y))
		// calcula angulo direção
		o.posicaoAnterior.X = o.Box.X
		o.posicaoAnterior.Y = o.Box.Y

		//cacula velocidade em cada eixo
		velocidade := o.Velocidade

		if o.Estados[FOME].Tempo < 80 {
			velocidade += 100 - o.Estados[FOME].Tempo + 1
		}

		o.Box.X += velocidade * float32(math.Sin(o.AnguloDirecao)) * frameTime
		o.Box.Y += velocidade * float32(math.Cos(o.AnguloDirecao)) * frameTime

		o.Direcao.X = 0
		o.Direcao.Y = 0
		o.MoverBool = false

	}

}

func (o *Personagem) Desenhar(atlas *sprites.Atlas) {

	// sombra do personagem; serve para demarcar area de colisao tb
	rl.DrawCircleLines(
		o.Box.ToInt32().X,
		o.Box.ToInt32().Y,
		o.Box.Width,
		rl.Gray,
	)

	o.desenhaEfeitosVisuaisEstados()

	chave := o.spriteString + o.acaoString + strconv.Itoa(o.indexFrame)

	frame, ok := atlas.AtlasDados.Frames[chave]

	if !ok {
		o.indexFrame = 0
		chave = o.spriteString + o.acaoString + strconv.Itoa(o.indexFrame)
		frame = atlas.AtlasDados.Frames[chave]
	}

	o.tempoFrame += rl.GetFrameTime()

	if o.tempoFrame > 0.1 {
		o.tempoFrame = 0
		o.indexFrame++
	}

	o.Box.Width = frame.Frame.W / 2
	o.Box.Height = frame.Frame.H / 2

	var origin = rl.Vector2{
		X: frame.Frame.W / 2,
		Y: frame.Frame.H / 3,
	}

	var dest = rl.Rectangle{
		X:      o.Box.X,
		Y:      o.Box.Y,
		Width:  frame.Frame.W,
		Height: frame.Frame.H,
	}

	rl.DrawTexturePro(*atlas.AtlasTextura,
		rl.Rectangle{X: frame.Frame.X, Y: frame.Frame.Y, Width: frame.Frame.W, Height: frame.Frame.H}, //source,
		dest,   //dest
		origin, //origin
		-float32(o.AnguloDirecao*rl.Rad2deg)-180, //rotatior float
		rl.White, //tint
	)

}

// / desenha efeitos de status
func (o *Personagem) desenhaEfeitosVisuaisEstados() {

	rl.DrawText(
		fmt.Sprintf("%.4f   frame: %d", o.tempoFrame, o.indexFrame),
		o.Box.ToInt32().X, o.Box.ToInt32().Y+o.Box.ToInt32().Height,
		10,
		rl.White)

	var ordem int32 = 1

	for index, estado := range o.Estados {

		if estado.Tempo < 0 {
			continue
		}

		if index == FOME && estado.Tempo > 80 {
			continue
		}

		// texto com nome do estado
		rl.DrawText(
			fmt.Sprintf("%s %02.02f", EstadoTipo(index), estado.Tempo),
			o.Box.ToInt32().X, o.Box.ToInt32().Y-(ordem*16),
			10,
			estado.Cor)

		//centroX := int32(o.Box.Width / 2)
		//centroY := int32(o.Box.Height / 2)

		// aura com cor  do estado
		rl.DrawCircleLines(
			o.Box.ToInt32().X,
			o.Box.ToInt32().Y,
			o.Box.Width+float32(4*ordem),
			estado.Cor)

		ordem++
	}
}
