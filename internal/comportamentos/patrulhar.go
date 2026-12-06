package comportamentos

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/interfaces"
)

type IAPatrulhar struct {
	Pontos      []rl.Vector2
	indiceAtual int
}

func (p *IAPatrulhar) Executar(inimigo interfaces.IInimigo, pontoAlvo rl.Vector2, dt float32) {

	if len(p.Pontos) == 0 {
		return
	}
	destino := p.Pontos[p.indiceAtual]
	if rl.Vector2Distance(inimigo.Posicao(), destino) < 10 {
		p.indiceAtual = (p.indiceAtual + 1) % len(p.Pontos)
	}

	// move gato em direção a destino...
	PerseguirFunc(inimigo, destino, dt)
}

var (
	_ IComportamentos = (*IAPatrulhar)(nil)
)
