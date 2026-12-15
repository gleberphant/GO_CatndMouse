package mapas

import (
	"fmt"
	"path/filepath"

	rl "github.com/gen2brain/raylib-go/raylib"
	tm "github.com/gleberphant/go-carregar-tilemap"
)

type Mapa struct {
	tilemap  tm.TilemapJSON
	textura  *rl.Texture2D
	tilesize int
}

func NovoMapa(arquivo string) (*Mapa, error) {

	tm, err := tm.NewTilemap(arquivo)
	if err != nil {
		return nil, fmt.Errorf("Error leitura tilemap: %w", err)
	}
	return &Mapa{
		tilemap: *tm,
		textura: nil,
	}, nil
}

func (m *Mapa) Carregar(arquivo string) error {

	err := m.tilemap.Load(arquivo)

	if err != nil {
		return fmt.Errorf("Error leitura tilemap: %w", err)
	}

	dir := filepath.Dir(arquivo)
	textura := rl.LoadTexture(filepath.Join(dir, m.tilemap.Tilesets[0].Json.Image))
	m.textura = &textura

	m.tilesize = m.tilemap.Tilewidth * 2
	return nil
}

func (m *Mapa) Descarregar() {
	if m.textura != nil {
		rl.UnloadTexture(*m.textura)
	}
}

func (m *Mapa) Desenhar() {

	var srcX, srcY, destX, destY float32
	tileset := m.tilemap.Tilesets[0].Json

	// interar sobre todo array de dados
	for _, layer := range m.tilemap.Layer {

		if layer.Type != "tilelayer" {
			continue
		}

		for i, id := range layer.Data {

			if id == 0 {
				continue
			}

			srcX = float32((id - 1) % int(tileset.Columns) * tileset.Tilewidth)
			srcY = float32((id - 1) / int(tileset.Columns) * tileset.Tileheight)

			destX = float32((i % layer.Width) * m.tilesize)
			destY = float32((i / layer.Width) * m.tilesize)

			source := rl.Rectangle{
				X:      srcX,
				Y:      srcY,
				Width:  float32(tileset.Tilewidth),
				Height: float32(tileset.Tileheight)}

			dest := rl.Rectangle{
				X:      destX,
				Y:      destY,
				Width:  float32(m.tilesize),
				Height: float32(m.tilesize)}

			rl.DrawTexturePro(
				*m.textura,
				source,
				dest,
				rl.Vector2{X: 0, Y: 0},
				0,
				rl.White)

			// rl.DrawText(strconv.Itoa(id), int32(destX), int32(destY), 10, rl.Black)
			// rl.DrawRectangleLines(
			// 	dest.ToInt32().X,
			// 	dest.ToInt32().Y,
			// 	dest.ToInt32().Width,
			// 	dest.ToInt32().Height,
			// 	rl.Lime)

		}
	}

}
