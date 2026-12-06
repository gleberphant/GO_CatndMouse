package entidades

import (
	rl "github.com/gen2brain/raylib-go/raylib"

	"github.com/gleberphant/go-cat-and-mouse/internal/sprites"
)

type objeto struct {
	desenhavel
}

func NovoObjeto(box rl.Rectangle, cor rl.Color, sprite *sprites.Sprite) *objeto {
	return &objeto{
		desenhavel: *NovoDesenhavel(box, cor, sprite),
	}
}

// interfacae objeto
func (o *objeto) AreaColisao() rl.Rectangle {
	return o.Box
}

func (o *objeto) ChecarColisao(alvo IObjeto) bool {

	return rl.CheckCollisionCircles(
		alvo.Posicao(),
		alvo.AreaColisao().Width,
		o.Posicao(),
		o.AreaColisao().Width)

}

func (o *objeto) Reacao(alvo IPersonagem) {
}

func (o *objeto) Atualizar() {
}
