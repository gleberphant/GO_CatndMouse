package sprites

import "strconv"

type Animacao struct {
	Acao         string
	Sprite       string
	FrameNum     int
	TempoFrame   float32
	duracaoFrame float32
}

func NovaAnimacao(sprite string) Animacao {
	return Animacao{
		Sprite:       sprite,
		Acao:         "parado",
		FrameNum:     0,
		duracaoFrame: 0.1,
	}
}

func (a *Animacao) ChaveAtlas() string {
	return a.Sprite + "/" + a.Acao + "/" + strconv.Itoa(a.FrameNum)
}

func (a *Animacao) AtualizarFrame(dt float32) {

	a.TempoFrame += dt

	if a.TempoFrame > a.duracaoFrame {
		a.TempoFrame = 0
		a.FrameNum++
	}

}

func (a *Animacao) DefinirAcao(acao string) {

	if a.Acao != acao {
		a.Acao = acao
		a.FrameNum = 0
		a.TempoFrame = 0
	}
}
func (a *Animacao) Desenhar(acao string) {

}
