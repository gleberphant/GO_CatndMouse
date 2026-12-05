package cenas

import (
	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/config"
)

const (
	opcaoJogar int = iota
	opcaoSalvar
	opcaoSair
)

type opcaoMenu struct {
	texto  string
	valido bool
	funcao func()
}

type cenaMenu struct {
	base
	opcoes     []opcaoMenu
	indexOpcao int
	executar   comando
}

func novaCenaMenu(gc *config.GameConfig, dt *DadosTransicao, progresso *config.ProgressoJogo) ICena {
	dt.ProximoTipo = JOGO
	return &cenaMenu{
		base: base{
			cenaTipo:  MENU,
			corFundo:  rl.Blue,
			gc:        gc,
			dt:        dt,
			progresso: progresso,
		},
		executar:   nil,
		indexOpcao: 0,
	}
}

func (c *cenaMenu) Carregar() error {

	c.opcoes = []opcaoMenu{
		opcaoJogar: {
			texto:  "JOGAR",
			valido: true,
			funcao: func() {
				c.sairDaCena = true
				c.dt.ProximoTipo = JOGO
			}},
		opcaoSalvar: {
			texto:  "SALVAR",
			valido: false,
			funcao: func() {
				c.sairDaCena = true
				c.dt.ProximoTipo = MENU
			}},
		opcaoSair: {
			texto:  "SAIR",
			valido: true,
			funcao: func() {
				c.sairDaCena = true
				c.dt.ProximoTipo = SAIR
			}}}

	return nil
}

func (c *cenaMenu) Descarregar() error {
	return nil
}

func (c *cenaMenu) ControleEntradas() {

	if rl.IsKeyPressed(rl.KeyUp) {
		c.indexOpcao--
		if c.indexOpcao < 0 {
			c.indexOpcao = len(c.opcoes) - 1
		}

	}

	if rl.IsKeyPressed(rl.KeyDown) {
		c.indexOpcao++
		if c.indexOpcao > len(c.opcoes)-1 {
			c.indexOpcao = 0
		}

	}

	if rl.IsKeyPressed(rl.KeyEnter) {
		if c.opcoes[c.indexOpcao].valido {
			c.executar = c.opcoes[c.indexOpcao].funcao
		}

	}

	if rl.IsKeyPressed(rl.KeyEscape) || rl.WindowShouldClose() {

		c.executar = c.opcoes[opcaoSair].funcao

	}

}

func (c *cenaMenu) AtualizacaoEntidades() {

	if c.executar != nil {
		c.executar()
		c.executar = nil
	}
}

func (c *cenaMenu) DesenhoCena() {

	rl.BeginDrawing()
	rl.ClearBackground(c.corFundo)
	rl.DrawText("CENA :"+c.cenaTipo.String()+" ", 20, 100, 60, rl.White)
	rl.DrawText(" [ "+c.opcoes[c.indexOpcao].texto+" ] ", 30, 260, 40, rl.White)
	rl.EndDrawing()

}
