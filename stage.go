//TODO:  carregar itens a partir do mapa

package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type Stage struct {
	itens           []Item
	enemies         []Character
	maptile         Tilemap
	numItems        int
	numEnemies      int
	background      rl.Color
	mapName         string
	itemSpritesheet rl.Texture2D
	mapTilesheet    rl.Texture2D
}

func (s *Stage) Load(mapName string, numEnemies int, numItens int) {

	// set Maptile
	rl.TraceLog(rl.LogDebug, "- loading Map")
	s.LoadMap(mapName)
	s.mapName = mapName

	// set Enemies
	rl.TraceLog(rl.LogDebug, "- loading Enemies")
	s.LoadEnemies(numEnemies)

	// set Itens
	rl.TraceLog(rl.LogDebug, "- loading Itens")
	s.LoadItems(numItens)

	s.background = rl.Gray
}

func (s *Stage) LoadMap(name string) {
	s.mapTilesheet = rl.LoadTexture("resources/images/mapset.png")

	s.maptile.Load(name)
	s.maptile.LoadTileset(&s.mapTilesheet)
}

func (s *Stage) LoadItems(numItems int) {
	//TODO:  carregar itens a partir do mapa
	s.itemSpritesheet = rl.LoadTexture("resources/images/itemsheet.png")
	s.numItems = numItems
	s.itens = make([]Item, s.numItems)

	for i := range s.itens {
		s.itens[i].Load()

		s.itens[i].LoadSprite(&s.itemSpritesheet)

		for {
			s.itens[i].RandomPosition(
				s.maptile.Width,
				s.maptile.Height)

			if s.maptile.CheckCollision(s.itens[i].box) == 0 {
				break
			}
		}

	}

}
func (s *Stage) LoadEnemies(numEnemies int) {
	s.numEnemies = numEnemies
	s.enemies = make([]Character, s.numEnemies)
	for i := range s.enemies {
		s.enemies[i].Load()
		s.enemies[i].box.Width = 24

		for {
			s.enemies[i].RandomPosition(
				s.maptile.Width,
				s.maptile.Height)

			if s.maptile.CheckCollision(s.enemies[i].box) == 0 {
				break
			}
		}

		s.enemies[i].velocity = rl.Vector2{X: -1.0, Y: 1.0}

	}

}

func (s *Stage) Unload() {
	rl.UnloadTexture(s.itemSpritesheet)
}

func (s *Stage) CheckVictory(victoryPoints int) bool {
	return (victoryPoints >= s.numItems)
}
