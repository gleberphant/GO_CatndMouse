package main

import rl "github.com/gen2brain/raylib-go/raylib"

type MapTile struct {
	tiles [][]tile
	size  int
}

func (m *MapTile) Load(size int) {

	temp := make([][]tile, size)

	for i := range temp {
		temp[i] = make([]tile, size)
		for j := range temp[i] {
			temp[i][j] = tile{
				color:   rl.LightGray,
				size:    32,
				visible: true,
			}

			temp[i][j].position.X = float32(i * temp[i][j].size)
			temp[i][j].position.Y = float32(j * temp[i][j].size)
		}
	}

	m.size = size
	m.tiles = temp

}

func (m *MapTile) Draw() {
	for i := range m.tiles {
		for j := range m.tiles[i] {
			rl.DrawRectangleLines(
				int32(m.tiles[i][j].position.X),
				int32(m.tiles[i][j].position.Y),
				int32(m.tiles[i][j].size),
				int32(m.tiles[i][j].size),
				m.tiles[i][j].color,
			)
		}
	}

}
