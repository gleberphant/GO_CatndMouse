package cenas

import (
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/config"
	"github.com/gleberphant/go-cat-and-mouse/internal/entidades"
	"github.com/gleberphant/go-cat-and-mouse/internal/fases"
)

type estadoJogo uint8

const (
	jogando estadoJogo = iota
	pausado
	vitoria
	derrota
)

type cenaJogo struct {
	base
	jogador   *entidades.Jogador
	fase      *fases.Fase
	continuar bool
	nivel     int
	estado    estadoJogo
	tela      func()
	camera    rl.Camera2D
}

func novaCenaJogo(gc *config.GameConfig) ICena {
	return &cenaJogo{
		base: base{
			cenaTipo:        JOGO,
			proximaCenaTipo: GAMEOVER,
			corFundo:        rl.Green,
			gc:              gc,
		},
		jogador: entidades.NovoJogador(),
		fase:    nil,
		nivel:   1,
		estado:  jogando,
		camera: rl.Camera2D{
			Offset:   rl.Vector2{X: float32(gc.LarguraTela / 2), Y: float32(gc.AlturaTela / 2)},
			Rotation: 0.0,
			Zoom:     1.0,
		},
	}
}

func (c *cenaJogo) Carregar() error {
	_ = c.base.Carregar()
	c.carregarFase() // fase inicial
	return nil
}

func (c *cenaJogo) Descarregar() error {
	c.descarregarFase()
	return nil
}

func (c *cenaJogo) ControleEntradas() {

	c.base.ControleEntradas()

	if c.pause {
		c.estado = pausado
	} else {
		if c.estado != vitoria {
			c.estado = jogando
		}
	}

	switch c.estado {
	case jogando:
		if rl.IsKeyPressed(rl.KeySpace) {
			rl.TraceLog(rl.LogDebug, "VITORIA !! Proxima Fase >> ")
			c.estado = vitoria
			c.continuar = false
		}

		if rl.IsKeyDown(rl.KeyW) {
			c.jogador.Mover(entidades.CIMA)
		}
		if rl.IsKeyDown(rl.KeyS) {
			c.jogador.Mover(entidades.BAIXO)
		}
		if rl.IsKeyDown(rl.KeyA) {
			c.jogador.Mover(entidades.ESQUERDA)
		}

		if rl.IsKeyDown(rl.KeyD) {
			c.jogador.Mover(entidades.DIREITA)
		}

		// controle da cmaera
		if rl.IsKeyPressed(rl.KeyZ) {
			c.camera.Zoom += 0.1
		}

		if rl.IsKeyPressed(rl.KeyX) {
			c.camera.Zoom -= 0.1
		}
		if c.camera.Zoom < 1 {
			c.camera.Zoom = 1
		}

	case vitoria:
		if rl.IsKeyPressed(rl.KeySpace) {
			c.continuar = true
		}
	}

}
func (c *cenaJogo) AtualizacaoEntidades() {

	switch c.estado {
	case jogando:
		if c.jogador.Morto {
			c.estado = derrota
		}

		c.jogador.Atualizar()
		c.fase.Atualizar()
	case derrota:
		c.sair = true

	case vitoria:
		if c.continuar {
			c.proximaFase()
		}
	}
}

func (c *cenaJogo) DesenhoCena() {

	switch c.estado {

	case jogando:
		c.tela = c.telaJogo
	case pausado:
		c.tela = c.telaPause
	case vitoria:
		c.tela = c.telaVitoria
	default:
		c.tela = c.telaPause
	}

	c.tela()

}

// metodos privados -----------------------------
// desenhos
func (c *cenaJogo) telaJogo() {
	rl.BeginDrawing()
	rl.ClearBackground(rl.Black)

	rl.BeginMode2D(c.camera)
	c.camera.Target = c.jogador.Posicao()
	c.jogador.Desenhar()

	// desenhar a fase e os inimigos
	raioVisaoJogador := c.camera.Offset.X / 3

	limitesX := c.camera.Offset.X - 50
	limitesY := c.camera.Offset.Y - 50

	c.fase.Desenhar(c.camera, raioVisaoJogador, limitesX, limitesY)
	// debug
	c.debugCameraEVisao(raioVisaoJogador, limitesX, limitesY)

	rl.EndMode2D()

	// parte da interface hud
	rl.DrawText("Nivel: "+strconv.Itoa(c.nivel), 20, 20, 20, rl.White)
	rl.DrawText("nº Inimigos: "+strconv.Itoa(int(c.fase.NumInimigos)), 20, 40, 20, rl.White)
	rl.DrawText("nº Itens: "+strconv.Itoa(int(c.fase.NumItens)), 20, 60, 20, rl.White)

	rl.EndDrawing()
}

func (c *cenaJogo) debugCameraEVisao(raioVisaoJogador float32,
	limitesX float32,
	limitesY float32) {
	// desenha campo de visão jogador
	rl.DrawCircleLines(
		int32(c.camera.Target.X),
		int32(c.camera.Target.Y),
		raioVisaoJogador,
		rl.Red,
	)
	// desenha campo de visão da camera
	rl.DrawRectangleLines(
		int32(c.camera.Target.X-limitesX),
		int32(c.camera.Target.Y-limitesY),
		int32(limitesX)*2,
		int32(limitesY)*2,
		rl.Red,
	)
}

func (c *cenaJogo) telaPause() {
	rl.BeginDrawing()
	rl.DrawText("nivel: "+strconv.Itoa(c.nivel), 20, 300, 60, rl.Red)
	rl.EndDrawing()

}
func (c *cenaJogo) telaVitoria() {
	rl.BeginDrawing()
	rl.ClearBackground(rl.Black)
	rl.DrawText("PARABENS VOCÊ VENCEU", 20, 300, 60, rl.Green)
	rl.EndDrawing()

}

func (c *cenaJogo) carregarFase() {
	rl.TraceLog(rl.LogDebug, "Carregar Fase Nivel: %d ", c.nivel)

	c.jogador.SetPosicao(
		float32(rl.GetRandomValue(0, 800)),
		float32(rl.GetRandomValue(0, 800)),
	)

	c.camera.Target = c.jogador.Posicao()

	c.continuar = false

	c.fase = fases.NovaFase()
	_ = c.fase.CarregarFase(c.nivel)

}

func (c *cenaJogo) descarregarFase() {
	rl.TraceLog(rl.LogDebug, "Descarregar fase ")
	c.fase.LimparDados()
	c.fase = nil

}

func (c *cenaJogo) proximaFase() {
	c.nivel++
	c.descarregarFase()
	c.carregarFase()
	c.estado = jogando
}
