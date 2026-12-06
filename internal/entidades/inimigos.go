package entidades

import rl "github.com/gen2brain/raylib-go/raylib"

type Inimigo struct {
	Personagem
}

func NovoInimigo(box rl.Rectangle, cor rl.Color) *Inimigo {
	return &Inimigo{
		Personagem: *NovoPersonagem(box, cor),
	}
}
func (i *Inimigo) Reacao(alvo IPersonagem) {
	alvo.SofrerDano(i.dano)
}

func (i *Inimigo) Desenhar() {
	i.Personagem.Desenhar()
	rl.DrawRectangle(i.Box.ToInt32().X-(i.Box.ToInt32().Width/2), i.Box.ToInt32().Y-(i.Box.ToInt32().Height/2), i.Box.ToInt32().Width, i.Box.ToInt32().Height, i.cor)
	//i.objeto.Desenhar()
	//o.sprite.Draw(o.box)

}
func (i *Inimigo) Sombra() {
	rl.DrawRectangleLines(i.Box.ToInt32().X-(i.Box.ToInt32().Width/2), i.Box.ToInt32().Y-(i.Box.ToInt32().Height/2), i.Box.ToInt32().Width, i.Box.ToInt32().Height, i.cor)

}
