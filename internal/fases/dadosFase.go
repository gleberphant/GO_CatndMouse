package fases

import rl "github.com/gen2brain/raylib-go/raylib"

func gerarListaPosicoesAleatorias(quantidade int) []rl.Vector2 {

	var listaPosicoes []rl.Vector2

	for i := 0; i < quantidade; i++ {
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

const (
	IndexInimigos int = iota
	IndexItens
)

func gerarDadosFase(nivel int) ([]rl.Vector2, []rl.Vector2) {
	var listaPosicoesInimigos, listaPosicoesItens []rl.Vector2

	posicoes, ok := dadosFase[nivel]

	if ok {
		listaPosicoesInimigos = posicoes[IndexInimigos]
		listaPosicoesItens = posicoes[IndexItens]
	} else {

		listaPosicoesInimigos = gerarListaPosicoesAleatorias(nivel)
		listaPosicoesItens = gerarListaPosicoesAleatorias(nivel)
	}

	return listaPosicoesInimigos, listaPosicoesItens

}

var dadosFase = map[int][][]rl.Vector2{
	0: {
		IndexInimigos: {
			rl.Vector2{X: 100, Y: 200}, //inimigos
			rl.Vector2{X: 200, Y: 520},
		},
		IndexItens: {
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))}, //itens

		},
	},
	1: {
		IndexInimigos: {
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))},
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))},
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))},
		},
		IndexItens: {
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))}, //itens
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))}, //itens
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))}, //itens
		},
	},
	2: {
		IndexInimigos: {
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))},
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))},
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))},
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))},
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))}},
		IndexItens: {
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))}, //itens
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))}, //itens
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))}, //itens
		},
	},
	3: {
		IndexInimigos: {
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))},
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))},
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))},
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))},
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))},
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))},
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))},
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))},
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))}},
		IndexItens: {
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))}, //itens
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))}, //itens
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))}, //itens
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))}, //itens
			rl.Vector2{X: float32(rl.GetRandomValue(0, 800)), Y: float32(rl.GetRandomValue(0, 800))}, //itens
		},
	},
}
