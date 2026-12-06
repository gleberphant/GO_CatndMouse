package comportamentos

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/gleberphant/go-cat-and-mouse/internal/interfaces"
)

// comportamentos

// interface
type IComportamentos interface {
	Executar(inimigo interfaces.IInimigo, pontoAlvo rl.Vector2, dt float32)
}
