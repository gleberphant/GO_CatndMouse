package cenas

import (
	"fmt"
	"strconv"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/config"
	"github.com/gleberphant/go-cat-and-mouse/internal/entidades"
	"github.com/gleberphant/go-cat-and-mouse/internal/fases"
)

type cenaJogo struct {
	base
	jogador  *entidades.Jogador
	fase     *fases.Fase
	vitoria  bool
	derrota  bool
	tela     func()
	camera   rl.Camera2D
	comandos []comando
}

func novaCenaJogo(gc *config.GameConfig, dt *DadosTransicao, progresso *config.ProgressoJogo) ICena {
	dt.ProximoTipo = GAMEOVER
	return &cenaJogo{
		base: base{
			cenaTipo:  JOGO,
			corFundo:  rl.Green,
			gc:        gc,
			dt:        dt,
			progresso: progresso,
		},
		jogador: entidades.NovoJogador(),
		fase:    nil,
		camera: rl.Camera2D{
			Offset:   rl.Vector2{X: float32(gc.LarguraTela / 2), Y: float32(gc.AlturaTela / 2)},
			Rotation: 0.0,
			Zoom:     1.0,
		},
	}
}

func (c *cenaJogo) Carregar() error {
	_ = c.base.Carregar()
	rl.TraceLog(rl.LogDebug, "Carregar Fase Nivel: %d ", c.progresso.NivelAtual)
	c.jogador.SetPosicao(
		float32(rl.GetRandomValue(0, 800)),
		float32(rl.GetRandomValue(0, 800)),
	)

	c.jogador.Pontos = c.progresso.Pontuacao
	c.camera.Target = c.jogador.Posicao()

	c.dt.Vitoria = false

	c.fase = fases.NovaFase()
	_ = c.fase.CarregarFase(c.progresso.NivelAtual)
	return nil
}

func (c *cenaJogo) Descarregar() error {
	err := c.base.Descarregar()

	rl.TraceLog(rl.LogDebug, "[Descarregar fase]")
	c.fase.LimparDados()
	c.fase = nil

	return err
}

func (c *cenaJogo) ControleEntradas() {

	c.base.ControleEntradas()

	if c.pause {
		return
	}

	// simula vitoria para debug
	if rl.IsKeyPressed(rl.KeySpace) && c.gc.Debug {
		rl.TraceLog(rl.LogDebug, "VITORIA !! Proxima Fase >> ")
		c.vitoria = true

	}

	if rl.IsKeyDown(rl.KeyW) {
		c.comandos = append(c.comandos,
			func() { c.jogador.Mover(entidades.CIMA) })
	}
	if rl.IsKeyDown(rl.KeyS) {
		c.comandos = append(c.comandos,
			func() { c.jogador.Mover(entidades.BAIXO) })
	}
	if rl.IsKeyDown(rl.KeyA) {
		c.comandos = append(c.comandos,
			func() { c.jogador.Mover(entidades.ESQUERDA) })
	}

	if rl.IsKeyDown(rl.KeyD) {
		c.comandos = append(c.comandos,
			func() { c.jogador.Mover(entidades.DIREITA) })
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

}
func (c *cenaJogo) AtualizacaoEntidades() {

	if c.pause {
		return
	}

	// executa fila de comandos
	for i := range c.comandos {
		c.comandos[i]()
	}
	// zera comandos
	c.comandos = c.comandos[:0]

	//se  checar condições de derrota
	if c.derrota {
		c.dt.Vitoria = false
		c.dt.ProximoTipo = GAMEOVER
		c.progresso.NivelAtual = 0
		c.progresso.Pontuacao = 0
		c.sairDaCena = true
		return
	}
	// checar condições de vitoria
	if c.vitoria {
		c.dt.Vitoria = true
		c.dt.ProximoTipo = GAMEOVER
		c.progresso.Pontuacao = c.jogador.Pontos
		c.progresso.NivelAtual++
		c.sairDaCena = true
		return
	}

	c.jogador.Atualizar()

	c.fase.ChecarColisoes(c.jogador)
	c.fase.Atualizar()

	c.verificarVitoriaOuDerrota()
}

func (c *cenaJogo) verificarVitoriaOuDerrota() {

	if c.fase.NumItens < 1 {
		c.vitoria = true
	}
	if c.jogador.Morto {
		c.derrota = true
	}
}

func (c *cenaJogo) DesenhoCena() {

	if c.pause {
		c.tela = c.telaPause
	} else {
		c.tela = c.telaJogo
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
	if c.gc.Debug {
		c.debugCameraEVisao(raioVisaoJogador, limitesX, limitesY)
	}

	rl.EndMode2D()

	c.interfaceHUD()

	rl.EndDrawing()
}

func (c *cenaJogo) interfaceHUD() {
	// parte da interface hud

	rl.DrawText(fmt.Sprintf("Nivel: %02d", c.progresso.NivelAtual), 20, 20, 20, rl.White)
	rl.DrawText(fmt.Sprintf("Pontuação: %02d", c.jogador.Pontos), 20, 40, 20, rl.White)
	rl.DrawText(fmt.Sprintf("Itens restantes:  %02d", c.fase.NumItens), 20, 60, 20, rl.White)
	rl.DrawText(fmt.Sprintf("Vidas: %s", strings.Repeat(" * ", c.jogador.Vidas)), 20, 80, 20, rl.White)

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
	rl.DrawText("nivel: "+strconv.Itoa(c.progresso.NivelAtual), 20, 300, 60, rl.Red)
	rl.EndDrawing()
}
