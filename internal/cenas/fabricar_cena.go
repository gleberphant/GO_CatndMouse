package cenas

import (
	"fmt"

	"github.com/gleberphant/go-cat-and-mouse/internal/config"
)

type IConstrutorCena interface {
	Executar(*config.GameConfig, *DadosTransicao, *config.ProgressoJogo) ICena
}

type ConstrutorCenaFunc func(*config.GameConfig, *DadosTransicao, *config.ProgressoJogo) ICena

func (f ConstrutorCenaFunc) Executar(gc *config.GameConfig, dt *DadosTransicao, save *config.ProgressoJogo) ICena {
	return f(gc, dt, save)
}

func FabricarCena(gc *config.GameConfig, dt *DadosTransicao, progresso *config.ProgressoJogo) (ICena, error) {

	if gc == nil || dt == nil || progresso == nil {
		return nil, fmt.Errorf("Contexto do jogo não pode ser nulo")
	}

	var construtor ConstrutorCenaFunc

	switch dt.ProximoTipo {
	case INTRO:
		construtor = novaCenaIntro
	case MENU:
		construtor = NovaCenaMenu
	case JOGO:
		construtor = NovaCenaJogo
	case GAMEOVER:
		construtor = novaCenaGameOver
	default:
		return nil, fmt.Errorf("tipo de cena desconhecido: %s", dt.ProximoTipo)
	}

	return construtor(gc, dt, progresso), nil

}

// checa se as interfaces estao implementadas
var (
	_ ICena = (*cenaIntro)(nil)
	_ ICena = (*cenaMenu)(nil)
	_ ICena = (*cenaJogo)(nil)
	_ ICena = (*cenaGameOver)(nil)
)
