package main

import (
	"encoding/json"
	"fmt"
	"os"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type TilemapJSON struct {
	Layer []struct {
		Data []int  `json:"data"`
		Cols int    `json:"width"`
		Rows int    `json:"height"`
		Name string `json:"name"`
	} `json:"layers"`
	Tileset []struct {
		Cols      int    `json:"columns"`
		Imagepath string `json:"image"`
	} `json:"tilesets"`
	Cols int `json:"width"`
	Rows int `json:"height"`
}

type Tilemap struct {
	tilemap                    TilemapJSON
	tileset                    *rl.Texture2D
	numCols, numRows, tileSize int
	Width, Height              int
}

func (m *Tilemap) Load(name string) {

	if err := m.LoadTilemapJSON("resources/" + name + ".tmj"); err != nil {
		rl.TraceLog(rl.LogDebug, "Erro ao carregar tilemap: %v", err)
	}

	//m.tileset = rl.LoadTexture("resources/" + m.tilemap.Tileset[0].Imagepath)
	fmt.Println()

	m.tileSize = 32
	m.numCols, m.numRows = m.tilemap.Cols-1, m.tilemap.Rows-1

	m.Width = m.numCols * m.tileSize
	m.Height = m.numRows * m.tileSize

}
func (m *Tilemap) LoadTileset(tileset *rl.Texture2D) {
	m.tileset = tileset

}
func (m *Tilemap) LoadTilemapJSON(filepath string) error {

	if file, err := os.ReadFile(filepath); err != nil {
		return err
	} else {
		return json.Unmarshal(file, &m.tilemap)
	}
}

func (m *Tilemap) CheckCollision(box rl.Rectangle) int8 {
	col := int(box.X / float32(m.tileSize))
	row := int(box.Y / float32(m.tileSize))

	if col < 0 || col >= m.numCols || row < 0 || row >= m.numRows {
		return 1
	}

	for _, layer := range m.tilemap.Layer {

		if layer.Name != "walls" {
			continue
		}

		if layer.Data[(row*layer.Cols)+col] != 0 {
			return 1
		} else {
			return 0
		}

	}

	return 0
}

func (m *Tilemap) Draw() {
	var srcX, srcY, destX, destY float32

	for _, layer := range m.tilemap.Layer {
		for i, id := range layer.Data {

			if id == 0 {
				continue
			}

			destX = float32((i % layer.Cols) * m.tileSize)
			destY = float32((i / layer.Cols) * m.tileSize)

			srcX = float32((id-1)%34) * 32
			srcY = float32((id-1)/34) * 32

			source := rl.Rectangle{
				X:      srcX,
				Y:      srcY,
				Width:  float32(m.tileSize),
				Height: float32(m.tileSize)}

			dest := rl.Rectangle{
				X:      destX,
				Y:      destY,
				Width:  float32(m.tileSize),
				Height: float32(m.tileSize)}

			rl.DrawTexturePro(
				*m.tileset,
				source,
				dest,
				rl.Vector2{X: 0, Y: 0},
				0,
				rl.White)

		}
	}

}
