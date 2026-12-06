package comportamentos

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/interfaces"
)

// modo função
func PerseguirFunc(inimigo interfaces.IInimigo, pontoAlvo rl.Vector2, dt float32) {

	inimigoPos := inimigo.Posicao()
	if inimigoPos.X < pontoAlvo.X-5 {
		inimigo.Controle(3)
	}
	if inimigoPos.X > pontoAlvo.X+5 {
		inimigo.Controle(2)
	}
	if inimigoPos.Y < pontoAlvo.Y-5 {
		inimigo.Controle(1)
	}
	if inimigoPos.Y > pontoAlvo.Y+5 {
		inimigo.Controle(0)
	}
}

var (
	_ IComportamentos = ComportamentoFunc(PerseguirFunc)
)
