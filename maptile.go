package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type MapTile struct {
	tiles                  [][]tile
	sizeX, sizeY, sizeTile int
}

func (m *MapTile) Load(sizeX int, sizeY int, sizeTile int) {

	temp := make([][]tile, sizeX)

	for i := range temp {
		temp[i] = make([]tile, sizeY)
		for j := range temp[i] {
			temp[i][j] = tile{
				position: rl.Vector2{
					X: float32(i * sizeTile),
					Y: float32(j * sizeTile),
				},
				size:    sizeTile,
				color:   rl.Blue,
				visible: true,
			}

		}
	}

	m.sizeX, m.sizeY, m.sizeTile = sizeX, sizeY, sizeTile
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

			// 	rl.DrawText(
			// 		fmt.Sprintf("i%d j%d ", i, j),
			// 		int32(i*32),
			// 		int32(j*32),
			// 		10,
			// 		rl.Green)
		}
	}

}
