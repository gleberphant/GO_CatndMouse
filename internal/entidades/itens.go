package entidades

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/sprites"
)

type Item struct {
	base
}

func NovoItem(box rl.Rectangle) *Item {
	return &Item{
		base: novaBase(box, rl.Green, nil),
	}
}

func (i *Item) Reacao(alvo *Jogador) {
	i.Morto = true
	alvo.GanharPonto()
}

func (i *Item) Desenhar(atlas *sprites.Atlas) {

	rl.DrawCircleLines(
		i.Box.ToInt32().X,
		i.Box.ToInt32().Y,
		i.Box.Width/2,
		rl.Gray,
	)

	chave := "itens/queijo/0"

	frame := atlas.AtlasDados.Frames[chave]

	i.Box.Width = frame.Frame.W / 2
	i.Box.Height = frame.Frame.H / 2

	var origin = rl.Vector2{
		X: frame.Frame.W / 4,
		Y: frame.Frame.H / 4,
	}

	var dest = rl.Rectangle{
		X:      i.Box.X,
		Y:      i.Box.Y,
		Width:  i.Box.Width,
		Height: i.Box.Height,
	}

	rl.DrawTexturePro(*atlas.AtlasTextura,
		rl.Rectangle{X: frame.Frame.X, Y: frame.Frame.Y, Width: frame.Frame.W, Height: frame.Frame.H}, //source,
		dest,     //dest
		origin,   //origin
		0,        //-float32(i.AnguloDirecao*rl.Rad2deg)-180, //rotatior float
		rl.White, //tint
	)

}
