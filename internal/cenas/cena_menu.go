package cenas

import (
	"fmt"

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
	funcao comando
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
	err := c.base.Carregar()

	if err != nil {
		return err
	}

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

func (c *cenaMenu) ControleEntradas() {

	if rl.IsKeyPressed(rl.KeyUp) {
		c.indexOpcao = max(0, c.indexOpcao-1)

	}

	if rl.IsKeyPressed(rl.KeyDown) {
		c.indexOpcao = min(len(c.opcoes)-1, c.indexOpcao+1)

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
	rl.DrawText("GO CAT AND MOUSE ", 20, 100, 60, rl.White)
	rl.DrawText("Feito por Handerson Gleber", 20, int32(c.gc.AlturaTela-100), 20, rl.White)

	var corTexto rl.Color
	var rotulo string

	for i := range c.opcoes {
		corTexto = rl.White

		rotulo = fmt.Sprintf("[ %s ]", c.opcoes[i].texto)

		if i == c.indexOpcao {
			corTexto = rl.Green
			rotulo = fmt.Sprintf(">> [ %s ]", c.opcoes[i].texto)
		}

		if !c.opcoes[i].valido {
			corTexto = rl.Gray

		}

		rl.DrawText(rotulo, 30, 260+int32(i*40), 40, corTexto)
	}

	rl.EndDrawing()

}
