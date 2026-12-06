package cenas

import (
	"fmt"

	"github.com/gleberphant/go-cat-and-mouse/internal/config"
)

type construtorCenaFunc func(*config.GameConfig, *DadosTransicao, *config.ProgressoJogo) ICena

func FabricarCena(gc *config.GameConfig, dt *DadosTransicao, progresso *config.ProgressoJogo) (ICena, error) {

	if gc == nil || dt == nil || progresso == nil {
		return nil, fmt.Errorf("Contexto do jogo não pode ser nulo")
	}

	var construtor construtorCenaFunc

	switch dt.ProximoTipo {
	case INTRO:
		construtor = novaCenaIntro
	case MENU:
		construtor = novaCenaMenu
	case JOGO:
		construtor = novaCenaJogo
	case GAMEOVER:
		construtor = novaCenaGameOver
	default:
		return nil, fmt.Errorf("tipo de cena desconhecido: %s", dt.ProximoTipo)
	}

	return construtor(gc, dt, progresso), nil

}

// var mapaCenas = map[CenaTipo]construtorCenaFunc{
// 	INTRO:    novaCenaIntro,
// 	MENU:     novaCenaMenu,
// 	JOGO:     novaCenaJogo,
// 	GAMEOVER: novaCenaGameOver,
// }

// func FabricarCena(tipo CenaTipo, gc *config.GameConfig) (ICena, error) {
// 	construtor, ok := mapaCenas[tipo]
// 	if !ok {
// 		return nil, fmt.Errorf("tipo de cena desconhecido: %s", tipo)
// 	}
// 	return construtor(gc), nil
// }
