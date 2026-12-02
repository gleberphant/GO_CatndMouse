package fases

import (
	"example.com/gosnake/internals/entidades"
	"example.com/gosnake/internals/mapas"
	rl "github.com/gen2brain/raylib-go/raylib"
)

type Stage struct {
	Itens       []entidades.Item
	Inimigos    []entidades.Character
	Maptile     mapas.Tilemap
	NumItens    int
	NumInimigos int
	Backgroun   rl.Color
	MapName     string
}

func (s *Stage) Load(mapName string, numEnemies int) {

	// set Maptile
	rl.TraceLog(rl.LogDebug, "- loading Map")
	s.LoadMap(mapName)
	s.MapName = mapName

	// set Enemies
	rl.TraceLog(rl.LogDebug, "- loading Enemies")
	s.LoadEnemies(numEnemies)

	// set Itens
	rl.TraceLog(rl.LogDebug, "- loading Itens")
	s.LoadItems()

	s.Backgroun = rl.Gray
}

func (s *Stage) LoadMap(name string) {
	s.Maptile.Load(name)
}

func (s *Stage) LoadItems() {

	objetos := s.Maptile.LoadItems()
	s.NumItens = len(objetos)
	s.Itens = make([]entidades.Item, s.NumItens)

	for i := range objetos {
		s.Itens[i] = entidades.Item{ObjetoBase: objetos[i]}
	}

}
func (s *Stage) LoadEnemies(numEnemies int) {
	s.NumInimigos = numEnemies
	s.Inimigos = make([]entidades.Character, s.NumInimigos)
	for i := range s.Inimigos {
		s.Inimigos[i].Load()
		s.Inimigos[i].Box.Width = 24

		for {
			s.Inimigos[i].RandomPosition(
				s.Maptile.NumCols-1,
				s.Maptile.NumRows-1)

			if s.Maptile.CheckCollision(s.Inimigos[i].Box) == 0 {
				break
			}
		}

		s.Inimigos[i].VetorVelocidade = rl.Vector2{X: -1.0, Y: 1.0}

	}

}

func (s *Stage) Unload() {
	s.Maptile.Unload()
}

func (s *Stage) CheckVictory(victoryPoints int) bool {
	return (victoryPoints >= s.NumItens)
}
