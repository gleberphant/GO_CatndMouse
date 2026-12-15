package fases

import rl "github.com/gen2brain/raylib-go/raylib"

type DadosNivel struct {
	Inimigos []rl.Vector2
	Itens    []rl.Vector2
}

func gerarListaPosicoesAleatorias(quantidade int) []rl.Vector2 {

	var listaPosicoes []rl.Vector2

	for range quantidade {
		listaPosicoes = append(
			listaPosicoes,
			rl.Vector2{
				X: float32(rl.GetRandomValue(0, int32(rl.GetScreenWidth()))),
				Y: float32(rl.GetRandomValue(0, int32(rl.GetScreenHeight()))),
			},
		)

	}
	return listaPosicoes
}

func carregarDadosFase(nivel int) DadosNivel {
	if nivel == 0 {
		return DadosNivel{
			Inimigos: []rl.Vector2{{X: 100, Y: 200}, {X: 200, Y: 520}},
			Itens:    []rl.Vector2{{X: 520, Y: 200}, {X: 200, Y: 100}},
		}
	}
	// Níveis >= 1: gera aleatoriamente a cada partida
	return DadosNivel{
		Inimigos: gerarListaPosicoesAleatorias(nivel*2 + 1),
		Itens:    gerarListaPosicoesAleatorias(nivel + 2),
	}

}
