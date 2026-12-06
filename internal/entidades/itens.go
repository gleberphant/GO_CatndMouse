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
func (i *Item) Reacao(alvo IPersonagem) {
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
func (i *Item) Sombra() {

	rl.DrawTriangleLines(
		rl.Vector2{X: i.Box.X - (i.Box.Width / 2), Y: i.Box.Y + (i.Box.Height / 2)},
		rl.Vector2{X: i.Box.X + (i.Box.Width / 2), Y: i.Box.Y + (i.Box.Height / 2)},
		rl.Vector2{X: i.Box.X, Y: i.Box.Y - (i.Box.Height * .5)},
		i.cor,
	)

}
