package fases

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/entidades"
)

const (
	IndexInimigos int = iota
	IndexItens
)

type Fase struct {
	mapa     *Mapa
	inimigos []entidades.Inimigo
	itens    []entidades.Item
}

func NovaFase() *Fase {
	return &Fase{
		mapa:     &Mapa{},
		inimigos: []entidades.Inimigo{},
		itens:    []entidades.Item{},
	}
}

func (f *Fase) CarregarFase(nivel int) error {

	//var posicoes [][]rl.Vector2
	var listaPosicoesInimigos, listaPosicoesItens []rl.Vector2
	var cor rl.Color = rl.Red

	posicoes := gerarDadosFase(nivel)
	listaPosicoesInimigos = posicoes[IndexInimigos]
	listaPosicoesItens = posicoes[IndexItens]

	for _, posicao := range listaPosicoesInimigos {

		f.AdicionarInimigo(
			entidades.NovoInimigo(
				rl.Rectangle{X: posicao.X, Y: posicao.Y, Width: 16, Height: 16},
				cor,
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

func (f *Fase) AdicionarInimigo(inimigo *entidades.Inimigo) {
	f.inimigos = append(f.inimigos, *inimigo)

}

func (f *Fase) AdicionarItem(item *entidades.Item) {
	f.itens = append(f.itens, *item)

}

func (f *Fase) Desenhar() {
	for _, inimigo := range f.inimigos {
		inimigo.Desenhar()

	}

	for _, item := range f.itens {
		item.Desenhar()
	}

	f.mapa.Desenhar()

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
