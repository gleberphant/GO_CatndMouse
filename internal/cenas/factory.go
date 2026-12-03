package cenas

import "fmt"

type ContextoJogo struct {
	LarguraTela int
	AlturaTela  int
	Pontuacao   int
	NivelAtual  int
	Debug       bool
}

type ConstrutorDeCena func(ctx *ContextoJogo) ICena

var mapaDeCenas = map[CenaTipo]ConstrutorDeCena{
	INTRO:    novaCenaIntro,
	MENU:     novaCenaMenu,
	JOGO:     novaCenaJogo,
	GAMEOVER: novaCenaGameOver,
}

// Cena  Factory
func FabricarCena(tipo CenaTipo, ctx *ContextoJogo) (ICena, error) {

	construtor, ok := mapaDeCenas[tipo]

	if !ok {
		return nil, fmt.Errorf("tipo de cena desconhecido: %s", tipo)
	}
	return construtor(ctx), nil

}
