package entidades

import rl "github.com/gen2brain/raylib-go/raylib"

type IAPatrulhar struct {
	Pontos      []rl.Vector2
	indiceAtual int
}

func (p *IAPatrulhar) Executar(inimigo *Inimigo, pontoAlvo rl.Vector2, dt float32) {
	if len(p.Pontos) == 0 {
		return
	}

	destino := p.Pontos[p.indiceAtual]
	if rl.Vector2Distance(inimigo.Posicao(), destino) < 10 {
		p.indiceAtual = (p.indiceAtual + 1) % len(p.Pontos)
		destino = p.Pontos[p.indiceAtual]
	}

	PerseguirFunc(inimigo, destino, dt)
}

func DescansarFunc(inimigo *Inimigo, pontoAlvo rl.Vector2, dt float32) {
	// não se move
}

func PerseguirFunc(inimigo *Inimigo, pontoAlvo rl.Vector2, dt float32) {
	inimigoPos := inimigo.Posicao()
	if inimigoPos.X < pontoAlvo.X-5 {
		inimigo.Controle(DIREITA)
	}
	if inimigoPos.X > pontoAlvo.X+5 {
		inimigo.Controle(ESQUERDA)
	}
	if inimigoPos.Y < pontoAlvo.Y-5 {
		inimigo.Controle(BAIXO)
	}
	if inimigoPos.Y > pontoAlvo.Y+5 {
		inimigo.Controle(CIMA)
	}
}

var _ ComportamentoIA = ComportamentoFunc(PerseguirFunc)

var _ ComportamentoIA = ComportamentoFunc(DescansarFunc)

var _ ComportamentoIA = (*IAPatrulhar)(nil)
