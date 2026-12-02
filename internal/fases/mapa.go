package fases

// import (
// 	"encoding/json"
// 	"os"

// 	rl "github.com/gen2brain/raylib-go/raylib"
// 	"github.com/gleberphant/go-cat-and-mouse/internals/entidades"
// 	"github.com/gleberphant/go-cat-and-mouse/internals/sprites"
// )

// type TilesetJSON struct {
// 	Columns     int    `json:"columns"`
// 	Image       string `json:"image"`
// 	Imageheight int    `json:"imageheight"`
// 	Imagewidth  int    `json:"imagewidth"`
// 	Margin      int    `json:"margin"`
// 	Name        string `json:"name"`
// 	Spacing     int    `json:"spacing"`
// 	Tilecount   int    `json:"tilecount"`
// 	Tileheight  int    `json:"tileheight"`
// 	Tilewidth   int    `json:"tilewidth"`
// 	Type        string `json:"type"`
// }

// type TilemapJSON struct {
// 	Layer []struct {
// 		Cols int    `json:"width"`
// 		Rows int    `json:"height"`
// 		Name string `json:"name"`
// 		Type string `json:"type"`
// 		Data []int  `json:"data,omitempty"`

// 		Objects []struct {
// 			Gid    int    `json:"gid"`
// 			Id     int    `json:"id"`
// 			Name   string `json:"name"`
// 			Type   string `json:"type"`
// 			X      int    `json:"x"`
// 			Y      int    `json:"y"`
// 			Width  int    `json:"width"`
// 			Height int    `json:"height"`
// 		} `json:"objects,omitempty"`
// 	} `json:"layers"`

// 	Tilesets []struct {
// 		Firstgid int    `json:"firstgid"`
// 		Source   string `json:"source"`
// 	} `json:"tilesets"`

// 	Tileheight int `json:"tileheight"`
// 	Tilewidth  int `json:"tilewidth"`
// 	Cols       int `json:"width"`
// 	Rows       int `json:"height"`
// }

// type Mapa struct {
// 	tilemap                    TilemapJSON
// 	tilesets                   []TilesetJSON
// 	tilesheet                  []*rl.Texture2D
// 	numCols, numRows, tileSize int
// 	Width, Height              int
// }

// func (m *Mapa) Load(name string) {

// 	m.LoadTilemapJSON(name)

// 	for i := range m.tilemap.Tilesets {
// 		m.LoadTileSet(m.tilemap.Tilesets[i].Source)
// 	}

// 	m.tileSize = m.tilemap.Tilewidth
// 	m.numCols, m.numRows = m.tilemap.Cols, m.tilemap.Rows

// 	m.Width = m.numCols * m.tileSize
// 	m.Height = m.numRows * m.tileSize

// }

// func (m *Mapa) LoadTilemapJSON(filepath string) error {

// 	if file, err := os.ReadFile("resources/" + filepath + ".tmj"); err != nil {
// 		rl.TraceLog(rl.LogDebug, "Erro ao carregar tilemap: %v", err)
// 		return err
// 	} else {
// 		//defer file.Close()
// 		if err := json.Unmarshal(file, &m.tilemap); err != nil {
// 			rl.TraceLog(rl.LogDebug, "Erro ao carregar tilemap: %v", err)
// 			return err
// 		}
// 	}

// 	return nil
// }

// func (m *Mapa) LoadTileSet(filepath string) error {

// 	var tileset TilesetJSON

// 	if file, err := os.ReadFile("resources/" + filepath); err != nil {
// 		rl.TraceLog(rl.LogDebug, "Erro ao carregar tilemap: %v", err)
// 		return err
// 	} else {

// 		if err := json.Unmarshal(file, &tileset); err != nil {
// 			rl.TraceLog(rl.LogDebug, "Erro ao carregar tilemap: %v", err)
// 			return err
// 		}
// 	}

// 	m.tilesets = append(m.tilesets, tileset)

// 	tilesheet := rl.LoadTexture("resources/" + tileset.Image)

// 	m.tilesheet = append(m.tilesheet, &tilesheet)

// 	return nil
// }

// func (m *Mapa) LoadItems() []entidades.ObjectBase {

// 	var objs []entidades.ObjectBase

// 	for _, layer := range m.tilemap.Layer {
// 		if layer.Type != "objectgroup" {
// 			continue
// 		}

// 		for _, obj := range layer.Objects {

// 			srcX := float32((obj.Gid - m.tilemap.Tilesets[1].Firstgid) % int(m.tilesets[1].Columns) * m.tilesets[1].Tilewidth)
// 			srcY := float32((obj.Gid - m.tilemap.Tilesets[1].Firstgid) / int(m.tilesets[1].Columns) * m.tilesets[1].Tileheight)

// 			objs = append(objs,
// 				entidades.ObjectBase{
// 					box: rl.Rectangle{
// 						X:      float32(obj.X),
// 						Y:      float32(obj.Y),
// 						Width:  float32(obj.Width / 2),
// 						Height: float32(obj.Height / 2),
// 					},
// 					dead: false,
// 					sprite: sprites.Sprite{
// 						spritesheet: m.tilesheet[0],
// 						source: rl.Rectangle{
// 							X:      srcX,
// 							Y:      srcY,
// 							Width:  float32(obj.Width),
// 							Height: float32(obj.Height)},
// 					},
// 				},
// 			)

// 		}

// 	}
// 	return objs
// }

// func (m *Mapa) CheckCollision(box rl.Rectangle) int8 {
// 	col := int(box.X / float32(m.tileSize))
// 	row := int(box.Y / float32(m.tileSize))

// 	if col < 0 || col >= m.numCols || row < 0 || row >= m.numRows {
// 		return 1
// 	}

// 	for _, layer := range m.tilemap.Layer {

// 		if layer.Name != "walls" {
// 			continue
// 		}

// 		if layer.Data[(row*layer.Cols)+col] != 0 {
// 			return 1
// 		} else {
// 			return 0
// 		}

// 	}

// 	return 0
// }

// func (m *Mapa) Draw() {
// 	var srcX, srcY, destX, destY float32

// 	for _, layer := range m.tilemap.Layer {
// 		if layer.Type != "tilelayer" {
// 			continue
// 		}

// 		for i, id := range layer.Data {

// 			if id == 0 {
// 				continue
// 			}

// 			srcX = float32((id - 1) % int(m.tilesets[0].Columns) * m.tilesets[0].Tilewidth)
// 			srcY = float32((id - 1) / int(m.tilesets[0].Columns) * m.tilesets[0].Tileheight)

// 			destX = float32((i % layer.Cols) * m.tileSize)
// 			destY = float32((i / layer.Cols) * m.tileSize)

// 			source := rl.Rectangle{
// 				X:      srcX,
// 				Y:      srcY,
// 				Width:  float32(m.tileSize),
// 				Height: float32(m.tileSize)}

// 			dest := rl.Rectangle{
// 				X:      destX,
// 				Y:      destY,
// 				Width:  float32(m.tileSize),
// 				Height: float32(m.tileSize)}

// 			rl.DrawTexturePro(
// 				*m.tilesheet[0],
// 				source,
// 				dest,
// 				rl.Vector2{X: 0, Y: 0},
// 				0,
// 				rl.White)

// 			// rl.DrawRectangleLines(
// 			// 	dest.ToInt32().X,
// 			// 	dest.ToInt32().Y,
// 			// 	dest.ToInt32().Width,
// 			// 	dest.ToInt32().Height,
// 			// 	rl.Lime)

// 		}
// 	}

// }

// func (m *Mapa) Unload() {
// 	for i := range m.tilesheet {
// 		rl.UnloadTexture(*m.tilesheet[i])
// 	}
// 	m.tilesheet = nil
// 	m.tilesets = nil
// 	m.tilemap = TilemapJSON{}
// }
