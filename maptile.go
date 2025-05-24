package main

import (
	"encoding/json"
	"fmt"
	"os"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type TilesetJSON struct {
	Columns     int64  `json:"columns"`
	Image       string `json:"image"`
	Imageheight int64  `json:"imageheight"`
	Imagewidth  int64  `json:"imagewidth"`
	Margin      int64  `json:"margin"`
	Name        string `json:"name"`
	Spacing     int64  `json:"spacing"`
	Tilecount   int64  `json:"tilecount"`
	Tileheight  int64  `json:"tileheight"`
	Tilewidth   int64  `json:"tilewidth"`
	Type        string `json:"type"`
}

type TilemapJSON struct {
	Layer []struct {
		Cols int    `json:"width"`
		Rows int    `json:"height"`
		Name string `json:"name"`
		Type string `json:"type"`
		Data []int  `json:"data,omitempty"`

		Objects []struct {
			Gid    int    `json:"gid"`
			Id     int    `json:"id"`
			Name   string `json:"name"`
			Type   string `json:"type"`
			X      int    `json:"x"`
			Y      int    `json:"y"`
			Width  int    `json:"width"`
			Height int    `json:"height"`
		} `json:"objects,omitempty"`
	} `json:"layers"`

	Tilesets []struct {
		Firstgid int64  `json:"firstgid"`
		Source   string `json:"source"`
	} `json:"tilesets"`

	Tileheight int64 `json:"tileheight"`
	Tilewidth  int64 `json:"tilewidth"`
	Cols       int   `json:"width"`
	Rows       int   `json:"height"`
}

type Tilemap struct {
	tilemap                    TilemapJSON
	tilesets                   []TilesetJSON
	tilesheet                  *rl.Texture2D
	numCols, numRows, tileSize int
	Width, Height              int
}

func (m *Tilemap) GetItens() []ObjectBase {

	var itens []ObjectBase

	for _, layer := range m.tilemap.Layer {
		if layer.Type != "objectgroup" {
			continue
		}

		for i, obj := range layer.Objects {

			itens = append(itens, ObjectBase{
				box: rl.Rectangle{
					X:      float32(obj.X),
					Y:      float32(obj.Y),
					Width:  float32(obj.Width),
					Height: float32(obj.Height)},
				dead: false})

			rl.TraceLog(rl.LogDebug, "obj>>>  %v", itens[i].box)
		}

	}
	return itens
}

func (m *Tilemap) Unload() {
	rl.UnloadTexture(*m.tilesheet)
	m.tilesheet = nil
	m.tilesets = nil
	m.tilemap = TilemapJSON{}
}

func (m *Tilemap) Load(name string) {

	m.LoadTilemapJSON("resources/" + name + ".tmj")

	for i := range m.tilemap.Tilesets {
		m.LoadTileSet(m.tilemap.Tilesets[i].Source)
	}

	temp := rl.LoadTexture("resources/" + m.tilesets[0].Image)
	m.LoadTilesheet(&temp)

	fmt.Println()

	m.tileSize = 32
	m.numCols, m.numRows = m.tilemap.Cols, m.tilemap.Rows

	m.Width = m.numCols * m.tileSize
	m.Height = m.numRows * m.tileSize

}
func (m *Tilemap) LoadTileSet(filepath string) error {

	var temp TilesetJSON

	if file, err := os.ReadFile("resources/" + filepath); err != nil {
		rl.TraceLog(rl.LogDebug, "Erro ao carregar tilemap: %v", err)
		return err
	} else {

		//defer file.Close()

		if err := json.Unmarshal(file, &temp); err != nil {
			rl.TraceLog(rl.LogDebug, "Erro ao carregar tilemap: %v", err)
			return err
		}
	}

	m.tilesets = append(m.tilesets, temp)

	return nil
}

func (m *Tilemap) LoadTilesheet(tilesheet *rl.Texture2D) {
	m.tilesheet = tilesheet

}

func (m *Tilemap) LoadTilemapJSON(filepath string) error {

	if file, err := os.ReadFile(filepath); err != nil {
		rl.TraceLog(rl.LogDebug, "Erro ao carregar tilemap: %v", err)
		return err
	} else {
		//defer file.Close()
		if err := json.Unmarshal(file, &m.tilemap); err != nil {
			rl.TraceLog(rl.LogDebug, "Erro ao carregar tilemap: %v", err)
			return err
		}
	}

	return nil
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
		if layer.Type != "tilelayer" {
			continue
		}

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
				*m.tilesheet,
				source,
				dest,
				rl.Vector2{X: 0, Y: 0},
				0,
				rl.White)

		}
	}

}
