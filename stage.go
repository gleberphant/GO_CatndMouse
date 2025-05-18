package main

import rl "github.com/gen2brain/raylib-go/raylib"

type Stage struct {
	itens      []item
	enemies    []character
	maptile    MapTile
	numItens   int
	numEnemies int
	background rl.Color
	mapName    string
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
	s.LoadItens(numItens)

	s.background = rl.Gray
}

func (s *Stage) LoadMap(name string) {
	s.maptile.Load(name)
}

func (s *Stage) LoadItens(numItens int) {
	s.numItens = numItens
	s.itens = make([]item, s.numItens)
	for i := range s.itens {
		s.itens[i].Load()

		for {
			s.itens[i].RandomPosition(
				int32(s.maptile.sizeX),
				int32(s.maptile.sizeY))

			if s.maptile.CheckCollision(s.itens[i].box) == 0 {
				break
			}
		}

	}

}
func (s *Stage) LoadEnemies(numEnemies int) {
	s.numEnemies = numEnemies
	s.enemies = make([]character, s.numEnemies)
	for i := range s.enemies {
		s.enemies[i].Load()
		s.enemies[i].box.Width = 24

		for {
			s.enemies[i].RandomPosition(
				int32(s.maptile.sizeX),
				int32(s.maptile.sizeY))

			if s.maptile.CheckCollision(s.enemies[i].box) == 0 {
				break
			}
		}

		s.enemies[i].velocity = rl.Vector2{X: -1.0, Y: 1.0}

	}

}
