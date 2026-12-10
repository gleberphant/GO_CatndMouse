package fases

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/entidades"
	"github.com/gleberphant/go-cat-and-mouse/internal/sprites"
)

type Fase struct {
	mapa        *Mapa
	inimigos    []*entidades.Inimigo
	itens       []*entidades.Item
	NumInimigos int
	NumItens    int
	atlas       *sprites.Atlas
}

func NovaFase() *Fase {

	return &Fase{
		mapa:     &Mapa{},
		inimigos: make([]*entidades.Inimigo, 0, 10),
		itens:    make([]*entidades.Item, 0, 10),
	}
}

func (f *Fase) Carregar(nivel int, atlas *sprites.Atlas) error {

	f.atlas = atlas
	//var posicoes [][]rl.Vector2
	var listaPosicoesInimigos, listaPosicoesItens []rl.Vector2

	listaPosicoesInimigos, listaPosicoesItens = gerarDadosFase(nivel)

	for _, posicao := range listaPosicoesInimigos {

		f.AdicionarInimigo(
			entidades.NovoInimigo(
				rl.Rectangle{X: posicao.X, Y: posicao.Y, Width: 16, Height: 16},
			),
		)
	}

	for _, posicao := range listaPosicoesItens {
		f.AdicionarItem(
			entidades.NovoItem(
				rl.Rectangle{X: posicao.X, Y: posicao.Y, Width: 16, Height: 16},
			),
		)
	}
	return nil
}

// limpar dados da fase
func (f *Fase) DescarregarFase() {
	clear(f.inimigos)
	clear(f.itens)
	f.inimigos = nil
	f.itens = nil

}

func (f *Fase) AdicionarInimigo(inimigo *entidades.Inimigo) {
	f.inimigos = append(f.inimigos, inimigo)
	f.NumInimigos = len(f.inimigos)

}

func (f *Fase) AdicionarItem(item *entidades.Item) {
	f.itens = append(f.itens, item)
	f.NumItens = len(f.itens)

}

func (f *Fase) ChecarColisoes(ator *entidades.Jogador) {
	for i := range f.inimigos {
		inimigo := f.inimigos[i]

		if inimigo.ChecarColisao(ator) {
			inimigo.Reacao(ator)
		}

	}

	for i := range f.itens {
		item := f.itens[i]

		if item.ChecarColisao(ator) {
			item.Reacao(ator)
		}

	}

}

func (f *Fase) Controle(alvo *entidades.Jogador) {
	for i := len(f.inimigos) - 1; i >= 0; i-- {

		f.inimigos[i].ControleIA(alvo)

	}

}

func (f *Fase) Atualizar() {

	for i := len(f.inimigos) - 1; i >= 0; i-- {

		f.inimigos[i].Atualizar()

		if f.inimigos[i].Morto {
			ultimo := len(f.inimigos) - 1
			f.inimigos[i] = f.inimigos[ultimo]
			f.inimigos[ultimo] = nil
			f.inimigos = f.inimigos[:ultimo]
			f.NumInimigos = len(f.inimigos)
			continue
		}

	}

	for i := len(f.itens) - 1; i >= 0; i-- {

		item := f.itens[i]

		item.Atualizar()

		if item.Morto {
			ultimo := len(f.itens) - 1
			f.itens[i] = f.itens[ultimo]
			f.itens[ultimo] = nil
			f.itens = f.itens[:ultimo]
			f.NumItens = len(f.itens)
			continue
		}

	}

}

func (f *Fase) Desenhar(camera rl.Camera2D, raioVisao float32) {

	camRect := rl.Rectangle{
		X:      camera.Target.X - camera.Offset.X,
		Y:      camera.Target.Y - camera.Offset.Y,
		Width:  camera.Offset.X * 2,
		Height: camera.Offset.Y * 2,
	}

	centroVisao := rl.Vector2{
		X: camera.Target.X,
		Y: camera.Target.Y,
	}

	for i := range f.inimigos {

		pos := f.inimigos[i].Posicao()

		// verifica se esta fora do campo de visão da camera ; fora da camera; não desenha
		if !rl.CheckCollisionPointRec(pos, camRect) {
			// rl.DrawCircleLines(int32(pos.X), int32(pos.Y), 8, rl.Gray) // vulto para teste
			continue
		}

		// verifica agora se esta dentro da visão do jogador; senao desenha o vulto apenas
		if !rl.CheckCollisionCircles(centroVisao, raioVisao, pos, 16) {
			f.inimigos[i].Sombra()
			continue

		}

		// se dentro da camera  e do campo visão do jogador desenha normel e continua loop
		f.inimigos[i].Desenhar(f.atlas)

	}

	for i := range f.itens {

		pos := f.itens[i].Posicao()

		// verifica se esta fora do campo de visão da camera ; fora da camera; não desenha
		if !rl.CheckCollisionPointRec(pos, camRect) {
			continue
		}

		// verifica agora se esta dentro da visão do jogador; senao desenha o vulto apenas
		if !rl.CheckCollisionCircles(centroVisao, raioVisao, pos, 16) {

			f.itens[i].Sombra()
			continue

		}
		// se dentro da camera  e do campo visão do jogador desenha normel e continua loop
		f.itens[i].Desenhar(f.atlas)
	}

	f.mapa.Desenhar()

}

func (f *Fase) DebugMatarTodosItens() {
	for i := range f.itens {
		f.itens[i].Morto = true
	}
}

func (f *Fase) DebugMatarTodosInimigos() {
	for i := range f.inimigos {
		f.inimigos[i].Morto = true
	}
}
