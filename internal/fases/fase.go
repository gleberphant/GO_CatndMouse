package fases

// // TODO refatorar para simplificar carregamento de imagem do mapa
// // TODO COLOCAR SPRITES ANIMADOS PARA PERSONAGENS

// import (
// 	rl "github.com/gen2brain/raylib-go/raylib"
// 	"github.com/gleberphant/go-cat-and-mouse/internals/entidades"
// )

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
// 	s.itens = make([]Item, s.numItems)

// 	for i := range objetos {
// 		s.itens[i] = Item{ObjectBase: objetos[i]}
// 	}

// }
// func (s *Stage) LoadEnemies(numEnemies int) {
// 	s.numEnemies = numEnemies
// 	s.enemies = make([]Character, s.numEnemies)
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
