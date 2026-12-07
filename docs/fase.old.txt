package fases

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/entidades"
	"github.com/gleberphant/go-cat-and-mouse/internal/interfaces"
)

type Fase struct {
	mapa        *Mapa
	inimigos    []*entidades.Inimigo
	itens       []*entidades.Item
	NumInimigos int
	NumItens    int
}

func NovaFase() *Fase {

	return &Fase{
		mapa:     &Mapa{},
		inimigos: make([]*entidades.Inimigo, 0, 10),
		itens:    make([]*entidades.Item, 0, 10),
	}
}

func (f *Fase) Carregar(nivel int) error {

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

func (f *Fase) ChecarColisoes(ator interfaces.IPersonagem) {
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

func (f *Fase) Controle(alvo interfaces.IPersonagem) {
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

// // TODO refatorar para simplificar carregamento de imagem do mapa
// // TODO COLOCAR SPRITES ANIMADOS PARA PERSONAGENS

// type Stage struct {
// 	itens           []entidades.Item
// 	enemies         []entidades.Character
// 	maptile         Mapa
// 	numItems        int
// 	numEnemies      int
// 	background      rl.Color
// 	mapName         string
// 	itemSpritesheet rl.Texture2D
// 	mapTilesheet    rl.Texture2D
// }

// func (s *Stage) Load(mapName string, numEnemies int) {

// 	// set Maptile
// 	rl.TraceLog(rl.LogDebug, "- loading Map")
// 	s.LoadMap(mapName)
// 	s.mapName = mapName

// 	// set Enemies
// 	rl.TraceLog(rl.LogDebug, "- loading Enemies")
// 	s.LoadEnemies(numEnemies)

// 	// set Itens
// 	rl.TraceLog(rl.LogDebug, "- loading Itens")
// 	s.LoadItems()

// 	s.background = rl.Gray
// }

// func (s *Stage) LoadMap(name string) {

// 	s.maptile.Load(name)
// 	s.mapTilesheet = *s.maptile.tilesheet[0]
// }

// func (s *Stage) LoadItems() {

// 	objetos := s.maptile.LoadItems()
// 	s.numItems = len(objetos)
// 	s.itens = make([]entidades.Item, s.numItems)

// 	for i := range objetos {
// 		s.itens[i] = entidades.Item{ObjectBase: objetos[i]}
// 	}

// }
// func (s *Stage) LoadEnemies(numEnemies int) {
// 	s.numEnemies = numEnemies
// 	s.enemies = make([]entidades.Character, s.numEnemies)
// 	for i := range s.enemies {
// 		s.enemies[i].Load()
// 		s.enemies[i].box.Width = 24

// 		for {
// 			s.enemies[i].RandomPosition(
// 				s.maptile.Width,
// 				s.maptile.Height)

// 			if s.maptile.CheckCollision(s.enemies[i].box) == 0 {
// 				break
// 			}
// 		}

// 		s.enemies[i].velocity = rl.Vector2{X: -1.0, Y: 1.0}

// 	}

// }

// func (s *Stage) Unload() {
// 	rl.UnloadTexture(s.itemSpritesheet)
// 	rl.UnloadTexture(s.mapTilesheet)
// 	s.maptile.Unload()
// }

// func (s *Stage) CheckVictory(victoryPoints int) bool {
// 	return (victoryPoints >= s.numItems)
// }
