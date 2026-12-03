package entidades

import rl "github.com/gen2brain/raylib-go/raylib"

type Item struct {
	objeto
}

func NovoItem(box rl.Rectangle) *Item {
	return &Item{
		objeto: objeto{
			Box:    box,
			sprite: nil,
			cor:    rl.Green,
		},
	}
}

func (i *Item) Desenhar() {

	rl.DrawTriangle(
		rl.Vector2{X: i.Box.X, Y: i.Box.Y},

		rl.Vector2{X: i.Box.X + 16, Y: i.Box.Y},
		rl.Vector2{X: i.Box.X + 8, Y: i.Box.Y - 16},
		i.cor,
	)
	//o.sprite.Draw(o.box)

}
