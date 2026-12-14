package entidades

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/sprites"
)

type entidade struct {
	Box   rl.Rectangle
	Morto bool

	cor   rl.Color
	atlas *sprites.Atlas
}

func novaEntidade(box rl.Rectangle, cor rl.Color, atlas *sprites.Atlas) entidade {
	return entidade{
		Box:   box,
		cor:   cor,
		atlas: atlas,
	}
}

func (b *entidade) Carregar(atlas *sprites.Atlas) {
	b.atlas = atlas

}
func (b *entidade) EstaMorto() bool {
	return b.Morto
}

func (b *entidade) Matar() {
	b.Morto = true
}

func (b *entidade) Posicao() rl.Vector2 {
	return rl.Vector2{X: b.Box.X, Y: b.Box.Y}
}

func (b *entidade) SetPosicao(posX, posY float32) {
	b.Box.X = posX
	b.Box.Y = posY
}

func (b *entidade) AreaColisao() rl.Rectangle {
	return b.Box
}

func (b *entidade) ChecarColisao(alvo *Jogador) bool {
	return rl.CheckCollisionRecs(
		alvo.AreaColisao(),
		b.AreaColisao(),
	)
}

func (b *entidade) Sombra() {
	rl.DrawCircleLines(
		int32(b.Box.X),
		int32(b.Box.Y),
		8,
		rl.Yellow,
	)
}
