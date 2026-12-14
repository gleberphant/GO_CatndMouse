package entidades

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/sprites"
)

type Item struct {
	Objeto
}

func NovoItem(box rl.Rectangle, atlas *sprites.Atlas) *Item {
	return &Item{
		Objeto: NovoObjeto(box, rl.Green, "itens/queijo/0", atlas),
	}
}

func (i *Item) Reacao(alvo *Personagem) {
	i.Matar()
	alvo.GanharPonto()
}

func (i *Item) Atualizar(dt float32) {}
func (i *Item) Desenhar() {

	atlas := i.atlas
	rl.DrawCircleLines(
		i.Box.ToInt32().X,
		i.Box.ToInt32().Y,
		i.Box.Width/2,
		rl.Gray,
	)

	chave := i.sprite

	frame := atlas.AtlasDados.Frames[chave]

	//i.Box.Width = frame.Frame.W / 2
	//i.Box.Height = frame.Frame.H / 2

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
		0,        //rotacao
		rl.White, //tint
	)

}
