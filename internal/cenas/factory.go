package cenas

import (
	"fmt"

	"github.com/gleberphant/go-cat-and-mouse/internal/config"
)

type construtorCenaFunc func(gc *config.GameConfig) ICena

// Cena  Factory
func FabricarCena(tipo CenaTipo, gc *config.GameConfig) (ICena, error) {
	if gc == nil {
		return nil, fmt.Errorf("Cointexto do jogo não pode ser nulo")
	}

	var construtor construtorCenaFunc
	switch tipo {
	case INTRO:
		construtor = novaCenaIntro
	case MENU:
		construtor = novaCenaMenu
	case JOGO:
		construtor = novaCenaJogo
	case GAMEOVER:
		construtor = novaCenaGameOver
	default:
		return nil, fmt.Errorf("tipo de cena desconhecido: %s", tipo)
	}

	return construtor(gc), nil

}
