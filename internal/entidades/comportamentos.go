package entidades

import rl "github.com/gen2brain/raylib-go/raylib"

type ComportamentoTipo uint8

const (
	PERSEGUIR ComportamentoTipo = iota
	PATRULHAR
	DESCANSAR
)

func (c ComportamentoTipo) String() string {
	switch c {
	case PERSEGUIR:
		return "PERSEGUIR"
	case PATRULHAR:
		return "PATRULHAR"
	case DESCANSAR:
		return "DESCANSAR"
	default:
		return "DESCONHECIDO"
	}
}

type ComportamentoFactory func(inimigo *Inimigo, pontoAlvo rl.Vector2) ComportamentoFunc

var FabricaComportamentos = [...]ComportamentoFactory{
	PERSEGUIR: PerseguirFactory,
	PATRULHAR: PatrulharFactory,
	DESCANSAR: DescansarFactory,
}

type ComportamentoFunc func(inimigo *Inimigo, pontoAlvo rl.Vector2)

// patrulhar é uma closure para armazenar os estados
func PatrulharFactory(inimigo *Inimigo, pontoAlvo rl.Vector2) ComportamentoFunc {

	valorRandom := float32(rl.GetRandomValue(50, 300))
	initX := pontoAlvo.X + float32(rl.GetRandomValue(-300, 300))
	initY := pontoAlvo.Y + float32(rl.GetRandomValue(-300, 300))

	var Pontos = []rl.Vector2{
		{X: initX, Y: initY},
		{X: initX + valorRandom, Y: initY},
		{X: initX + valorRandom, Y: initY + valorRandom},
		{X: initX, Y: initY + valorRandom},
	}

	inimigo.pontosPatrulha = Pontos

	var indiceAtual int

	var comportamento ComportamentoFunc = PerseguirFactory(inimigo, inimigo.pontosPatrulha[0])

	return func(inimigo *Inimigo, pontoAlvo rl.Vector2) {
		if len(Pontos) == 0 {
			return
		}

		destino := Pontos[indiceAtual]

		if rl.Vector2Distance(inimigo.Posicao(), destino) < 10 {
			indiceAtual = (indiceAtual + 1) % len(Pontos)
			destino = Pontos[indiceAtual]
		}

		comportamento(inimigo, destino)
		inimigo.acao = ANDAR
	}

}

func DescansarFactory(inimigo *Inimigo, pontoAlvo rl.Vector2) ComportamentoFunc {
	// não se move
	return func(inimigo *Inimigo, pontoAlvo rl.Vector2) {
		inimigo.acao = DORMIR
	}
}

func PerseguirFactory(inimigo *Inimigo, pontoAlvo rl.Vector2) ComportamentoFunc {

	return func(inimigo *Inimigo, pontoAlvo rl.Vector2) {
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
		inimigo.acao = CORRER
	}
}
