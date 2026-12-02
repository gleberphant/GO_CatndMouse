package mapas

import (
	"encoding/json"
	"os"

	"example.com/gosnake/internals/entidades"
	"example.com/gosnake/internals/sprites"
	rl "github.com/gen2brain/raylib-go/raylib"
)

type TilesetJSON struct {
	Columns     int    `json:"columns"`
	Image       string `json:"image"`
	Imageheight int    `json:"imageheight"`
	Imagewidth  int    `json:"imagewidth"`
	Margin      int    `json:"margin"`
	Name        string `json:"name"`
	Spacing     int    `json:"spacing"`
	Tilecount   int    `json:"tilecount"`
	Tileheight  int    `json:"tileheight"`
	Tilewidth   int    `json:"tilewidth"`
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
		Firstgid int    `json:"firstgid"`
		Source   string `json:"source"`
	} `json:"tilesets"`

	Tileheight int `json:"tileheight"`
	Tilewidth  int `json:"tilewidth"`
	Cols       int `json:"width"`
	Rows       int `json:"height"`
}

type Tilemap struct {
	tilemap                    TilemapJSON
	tilesets                   []TilesetJSON
	tilesheet                  []*rl.Texture2D
	NumCols, NumRows, TileSize int
	Width, Height              int
}

func (m *Tilemap) Load(name string) {
	if len(m.tilesheet) > 0 {
		m.Unload()
	}

	if err := m.LoadTilemapJSON(name); err != nil {
		return
	}

	for i := range m.tilemap.Tilesets {
		m.LoadTileSet(m.tilemap.Tilesets[i].Source)
	}

	m.TileSize = m.tilemap.Tilewidth
	m.NumCols, m.NumRows = m.tilemap.Cols, m.tilemap.Rows

	m.Width = m.NumCols * m.TileSize
	m.Height = m.NumRows * m.TileSize

}

func (m *Tilemap) LoadTilemapJSON(filepath string) error {

	if file, err := os.ReadFile("resources/" + filepath + ".tmj"); err != nil {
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

func (m *Tilemap) LoadTileSet(filepath string) error {

	var tileset TilesetJSON

	if file, err := os.ReadFile("resources/" + filepath); err != nil {
		rl.TraceLog(rl.LogDebug, "Erro ao carregar tilemap: %v", err)
		return err
	} else {

		if err := json.Unmarshal(file, &tileset); err != nil {
			rl.TraceLog(rl.LogDebug, "Erro ao carregar tilemap: %v", err)
			return err
		}
	}

	m.tilesets = append(m.tilesets, tileset)

	tilesheet := rl.LoadTexture("resources/" + tileset.Image)

	m.tilesheet = append(m.tilesheet, &tilesheet)

	return nil
}

func (m *Tilemap) LoadItems() []entidades.ObjetoBase {

	var objs []entidades.ObjetoBase

	if len(m.tilemap.Tilesets) < 2 || len(m.tilesets) < 2 || len(m.tilesheet) < 2 {
		return objs
	}

	for _, layer := range m.tilemap.Layer {
		if layer.Type != "objectgroup" {
			continue
		}

		for _, obj := range layer.Objects {

			srcX := float32((obj.Gid - m.tilemap.Tilesets[1].Firstgid) % int(m.tilesets[1].Columns) * m.tilesets[1].Tilewidth)
			srcY := float32((obj.Gid - m.tilemap.Tilesets[1].Firstgid) / int(m.tilesets[1].Columns) * m.tilesets[1].Tileheight)

			box := rl.Rectangle{
				X:      float32(obj.X),
				Y:      float32(obj.Y),
				Width:  float32(obj.Width / 2),
				Height: float32(obj.Height / 2),
			}
			source := rl.Rectangle{
				X:      srcX,
				Y:      srcY,
				Width:  float32(obj.Width),
				Height: float32(obj.Height),
			}
			sprite := sprites.NewSprite(m.tilesheet[1], source)

			objs = append(objs, entidades.NewObjetoBase(box, sprite))

		}

	}
	return objs
}

func (m *Tilemap) CheckCollision(box rl.Rectangle) int8 {
	if m.TileSize == 0 {
		return 1
	}

	col := int(box.X / float32(m.TileSize))
	row := int(box.Y / float32(m.TileSize))

	if col < 0 || col >= m.NumCols || row < 0 || row >= m.NumRows {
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
	if len(m.tilesets) == 0 || len(m.tilesheet) == 0 {
		return
	}

	var srcX, srcY, destX, destY float32

	for _, layer := range m.tilemap.Layer {
		if layer.Type != "tilelayer" {
			continue
		}

		for i, id := range layer.Data {

			if id == 0 {
				continue
			}

			srcX = float32((id - 1) % int(m.tilesets[0].Columns) * m.tilesets[0].Tilewidth)
			srcY = float32((id - 1) / int(m.tilesets[0].Columns) * m.tilesets[0].Tileheight)

			destX = float32((i % layer.Cols) * m.TileSize)
			destY = float32((i / layer.Cols) * m.TileSize)

			source := rl.Rectangle{
				X:      srcX,
				Y:      srcY,
				Width:  float32(m.TileSize),
				Height: float32(m.TileSize)}

			dest := rl.Rectangle{
				X:      destX,
				Y:      destY,
				Width:  float32(m.TileSize),
				Height: float32(m.TileSize)}

			rl.DrawTexturePro(
				*m.tilesheet[0],
				source,
				dest,
				rl.Vector2{X: 0, Y: 0},
				0,
				rl.White)

			// rl.DrawRectangleLines(
			// 	dest.ToInt32().X,
			// 	dest.ToInt32().Y,
			// 	dest.ToInt32().Width,
			// 	dest.ToInt32().Height,
			// 	rl.Lime)

		}
	}

}

func (m *Tilemap) Unload() {
	for i := range m.tilesheet {
		rl.UnloadTexture(*m.tilesheet[i])
	}
	m.tilesheet = nil
	m.tilesets = nil
	m.tilemap = TilemapJSON{}
}
