package entidades

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/sprites"
)

type base struct {
	Box    rl.Rectangle
	Morto  bool
	sprite *sprites.Sprite
	cor    rl.Color
}

func novaBase(box rl.Rectangle, cor rl.Color, sprite *sprites.Sprite) base {
	return base{
		Box:    box,
		sprite: sprite,
		cor:    cor,
	}
}

func (b *base) Posicao() rl.Vector2 {
	return rl.Vector2{X: b.Box.X, Y: b.Box.Y}
}

func (b *base) SetPosicao(posX, posY float32) {
	b.Box.X = posX
	b.Box.Y = posY
}

func (b *base) AreaColisao() rl.Rectangle {
	return b.Box
}

func (b *base) ChecarColisao(alvo Colidivel) bool {
	return rl.CheckCollisionCircles(
		alvo.Posicao(),
		alvo.AreaColisao().Width,
		b.Posicao(),
		b.AreaColisao().Width,
	)
}

func (b *base) Atualizar() {}

func (b *base) Desenhar() {
	rl.DrawCircle(
		int32(b.Box.X),
		int32(b.Box.Y),
		2,
		rl.White,
	)
}

func (b *base) Sombra() {
	rl.DrawCircleLines(
		int32(b.Box.X),
		int32(b.Box.Y),
		8,
		rl.Yellow,
	)
}
