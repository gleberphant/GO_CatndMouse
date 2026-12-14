package fases

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/entidades"
	"github.com/gleberphant/go-cat-and-mouse/internal/sprites"
)

type Fase struct {
	mapa     *Mapa
	inimigos []*entidades.Inimigo
	itens    []*entidades.Item

	atlas *sprites.Atlas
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

	listaPosicoes := carregarDadosFase(nivel)

	for _, posicao := range listaPosicoes.Inimigos {

		f.AdicionarInimigo(
			entidades.NovoInimigo(
				rl.Rectangle{X: posicao.X, Y: posicao.Y, Width: 32, Height: 32},
				f.atlas,
			),
		)
	}

	for _, posicao := range listaPosicoes.Itens {
		f.AdicionarItem(
			entidades.NovoItem(
				rl.Rectangle{X: posicao.X, Y: posicao.Y, Width: 32, Height: 32},
				f.atlas,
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

func (f *Fase) NumInimigos() int {
	return len(f.inimigos)
}

func (f *Fase) NumItens() int {
	return len(f.itens)
}
func (f *Fase) AdicionarInimigo(inimigo *entidades.Inimigo) {
	f.inimigos = append(f.inimigos, inimigo)

}

func (f *Fase) AdicionarItem(item *entidades.Item) {
	f.itens = append(f.itens, item)

}

func (f *Fase) checarColisoesEntidades[T entidades.Colidivel](lista []T, ator *entidades.Jogador) {
	for i := range lista {

		if lista[i].ChecarColisao(ator) {
			lista[i].Reacao(ator)
		}

	}
}

func (f *Fase) ChecarColisoes(ator *entidades.Jogador) {
	f.checarColisoesEntidades(f.inimigos, ator)
	f.checarColisoesEntidades(f.itens, ator)
}

func (f *Fase) Controle(alvo *entidades.Jogador) {
	for i := len(f.inimigos) - 1; i >= 0; i-- {

		f.inimigos[i].ControleIA(alvo)

	}

}

func (f *Fase) atualizarEntidades[T entidades.Colidivel](lista []T, dt float32) {

	for i := len(lista) - 1; i >= 0; i-- {

		lista[i].Atualizar(dt)

		if lista[i].EstaMorto() {
			ultimo := len(lista) - 1
			lista[i] = lista[ultimo]
			var zero T
			lista[ultimo] = zero
			lista = lista[:ultimo]
		}
	}

	//return lista
}
func (f *Fase) Atualizar(dt float32) {

	f.atualizarEntidades(f.inimigos, dt)
	f.atualizarEntidades(f.itens, dt)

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
		f.inimigos[i].Desenhar()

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
		f.itens[i].Desenhar()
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
