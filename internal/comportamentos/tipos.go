package comportamentos

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/interfaces"
)

type ComportamentoFunc func(inimigo interfaces.IInimigo, pontoAlvo rl.Vector2, dt float32)

func (f ComportamentoFunc) Executar(inimigo interfaces.IInimigo, pontoAlvo rl.Vector2, dt float32) {
	f(inimigo, pontoAlvo, dt)
}
