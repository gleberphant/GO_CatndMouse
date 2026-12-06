package entidades

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/interfaces"
)

type Item struct {
	objeto
}

func NovoItem(box rl.Rectangle) *Item {
	return &Item{
		objeto: *NovoObjeto(box, rl.Green, nil),
	}
}
func (i *Item) Reacao(alvo interfaces.IPersonagem) {
	i.Morto = true
	alvo.GanharPonto()

}

func (i *Item) Desenhar() {

	rl.DrawTriangle(
		rl.Vector2{X: i.Box.X - (i.Box.Width / 2), Y: i.Box.Y + (i.Box.Height / 2)},
		rl.Vector2{X: i.Box.X + (i.Box.Width / 2), Y: i.Box.Y + (i.Box.Height / 2)},
		rl.Vector2{X: i.Box.X, Y: i.Box.Y - (i.Box.Height * .5)},
		i.cor,
	)

	//o.sprite.Draw(o.box)

}
