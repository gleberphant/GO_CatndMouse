package sprites

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-carregador-atlas/atlas"
)

type Atlas struct {
	AtlasDados   *atlas.PackageData
	AtlasTextura *rl.Texture2D
}

func NovoAtlas(pasta string, arquivo string) *Atlas {

	var atlasDados atlas.PackageData

	atlasDados.LoadAtlas(pasta + arquivo)
	atlasTextura := rl.LoadTexture(pasta + atlasDados.Meta.Image)

	return &Atlas{
		AtlasDados:   &atlasDados,
		AtlasTextura: &atlasTextura,
	}
}
