package main

import (
	"encoding/json"
	"fmt"
	"os"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type TilemapLayerJSON struct {
	Data []int  `json:"data"`
	Cols int    `json:"width"`
	Rows int    `json:"height"`
	Name string `json:"name"`
}

type TilemapJSON struct {
	Layer []TilemapLayerJSON `json:"layers"`
}

func LoadTilemapJSON(filepath string) (*TilemapJSON, error) {
	fmt.Println("----- carregando json map ==============")
	file, err := os.ReadFile(filepath)

	if err != nil {
		fmt.Println("ERROR: ", err)
		return nil, err
	}
	var t TilemapJSON

	err = json.Unmarshal(file, &t)

	if err != nil {
		fmt.Println("ERROR: ", err)
		return nil, err
	}

	return &t, nil
}

type MapTile struct {
	tilemap                    TilemapJSON
	numCols, numRows, tileSize int
	width, height              float32
	tileset                    rl.Texture2D
}

func (m *MapTile) Load(filepath string) {

	//---
	m.tileset = rl.LoadTexture("resources/images/mapset.png")

	temp, err := LoadTilemapJSON("resources/map01.tmj")

	if err != nil {
		fmt.Println("ERRO MAPATILE JSON", err)
	}
	m.tilemap = *temp
	m.tileSize = 32
	m.numCols, m.numRows = m.tilemap.Layer[0].Cols-1, m.tilemap.Layer[0].Rows-1

	m.width = float32(m.numCols) * float32(m.tileSize)
	m.height = float32(m.numRows) * float32(m.tileSize)

}

func (m *MapTile) CheckCollision(box rl.Rectangle) int8 {
	col := int(box.X / float32(m.tileSize))
	row := int(box.Y / float32(m.tileSize))

	if col < 0 || col >= m.numCols-1 || row < 0 || row >= m.numRows-1 {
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

func (m *MapTile) Draw() {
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
				m.tileset,
				source,
				dest,
				rl.Vector2{X: 0, Y: 0},
				0,
				rl.White)

		}
	}

}
