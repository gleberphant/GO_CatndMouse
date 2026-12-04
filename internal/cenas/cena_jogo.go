package cenas

import (
	"strconv"

	rl "github.com/gen2brain/raylib-go/raylib"
	"github.com/gleberphant/go-cat-and-mouse/internal/entidades"
	"github.com/gleberphant/go-cat-and-mouse/internal/fases"
)

type estadoJogo uint8

const (
	jogando estadoJogo = iota
	pausado
	vitoria
)

type CenaJogo struct {
	base
	jogador *entidades.Jogador
	fase    *fases.Fase
	vitoria bool
	nivel   int
	estado  estadoJogo
	tela    func()
	camera  rl.Camera2D
}

func novaCenaJogo(ctx *ContextoJogo) ICena {
	return &CenaJogo{
		base: base{
			cenaTipo:        JOGO,
			proximaCenaTipo: GAMEOVER,
			corFundo:        rl.Green,
		},
		jogador: entidades.NovoJogador(),
		fase:    nil,
		nivel:   1,
		estado:  jogando,
		camera: rl.Camera2D{
			Offset:   rl.Vector2{X: float32(rl.GetRenderWidth() / 2), Y: float32(rl.GetRenderHeight() / 2)},
			Rotation: 0.0,
			Zoom:     1.0,
		},
	}
}

func (c *CenaJogo) Carregar() error {
	_ = c.base.Carregar()
	c.carregarFase()
	return nil
}

func (c *CenaJogo) Descarregar() error {
	return nil
}

func (c *CenaJogo) ControleEntradas() error {

	_ = c.base.ControleEntradas()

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
			c.vitoria = true
		}

		if rl.IsKeyPressed(rl.KeyZ) {
			c.camera.Zoom += 0.1

		}

		if rl.IsKeyPressed(rl.KeyX) {

			c.camera.Zoom -= 0.1

			rl.TraceLog(rl.LogDebug, "ZOOM [%f] ", c.camera.Zoom)

			if c.camera.Zoom < 1 {
				c.camera.Zoom = 1
			}

		}

	case vitoria:
		if rl.IsKeyPressed(rl.KeySpace) {
			c.proximaFase()
		}
	}

	return nil
}

func (c *CenaJogo) DesenhoCena() error {

	switch c.estado {

	case pausado:
		c.tela = c.telaPause
	case jogando:
		c.tela = c.telaJogo
	case vitoria:
		c.tela = c.telaVitoria
	default:
		c.tela = c.telaJogo
	}

	c.tela()

	return nil
}

func (c *CenaJogo) ChecarCondicoes() error {

	if c.vitoria {
		c.estado = vitoria
	}

	return nil
}

// metodos privados

// desenhos
func (c *CenaJogo) telaPause() {
	rl.BeginDrawing()
	rl.DrawText("nivel: "+strconv.Itoa(c.nivel), 20, 300, 60, rl.Red)
	rl.EndDrawing()

}

func (c *CenaJogo) telaJogo() {
	rl.BeginDrawing()
	rl.ClearBackground(rl.Black)

	rl.BeginMode2D(c.camera)
	c.camera.Target = c.jogador.Posicao()
	c.jogador.Desenhar()

	c.fase.Desenhar(c.camera)

	rl.EndMode2D()

	// parte da interface hud
	rl.DrawText("Nivel: "+strconv.Itoa(c.nivel), 20, 100, 60, rl.White)

	rl.EndDrawing()
}

func (c *CenaJogo) telaVitoria() {
	rl.BeginDrawing()
	rl.ClearBackground(rl.Black)
	rl.DrawText("PARABENS VOCÊ VENCEU", 20, 300, 60, rl.Green)
	rl.EndDrawing()

}

func (c *CenaJogo) carregarFase() {
	rl.TraceLog(rl.LogDebug, "Carregar Fase Nivel: %d ", c.nivel)

	c.jogador.SetPosicao(
		float32(rl.GetRandomValue(0, 800)),
		float32(rl.GetRandomValue(0, 800)),
	)

	c.camera.Target = c.jogador.Posicao()

	c.vitoria = false

	c.fase = fases.NovaFase()
	_ = c.fase.CarregarFase(c.nivel)

}

func (c *CenaJogo) descarregarFase() {
	rl.TraceLog(rl.LogDebug, "Descarregar fase ")
	c.fase = nil

}

func (c *CenaJogo) proximaFase() {
	c.nivel++
	c.descarregarFase()
	c.carregarFase()
	c.estado = jogando
}

/*
type ScenePlay struct {
	SceneBase
	camera rl.Camera2D
	player entidades.Character
	stage  fases.Stage
	level  int
	record int
	lose   bool
}

// Load --------------------------
func (s *ScenePlay) Load() {

	// load Level
	rl.TraceLog(rl.LogDebug, "- loading Level")
	switch s.level {
	case 0:
		s.stage.Load("map01", 2)
	case 1:
		s.stage.Load("map02", 4)
	case 2:
		s.stage.Load("map03", 8)
	case 3:
		s.stage.Load("map04", 12)
	default:
		s.stage.Load("maptest", 8)

	}

	// Load player
	rl.TraceLog(rl.LogDebug, "- loading Player")
	s.player.Load()
	s.player.life = 100
	s.player.vision = float32(math.Sqrt(math.Pow(float64(ScreenWidth), 2)+math.Pow(float64(ScreenHeight), 2)) / 2)

	// Player start location
	for {
		s.player.RandomPosition(
			s.stage.maptile.Width,
			s.stage.maptile.Height)

		if s.stage.maptile.CheckCollision(s.player.box) == 0 {
			break
		}
	}

	// set camera
	rl.TraceLog(rl.LogDebug, "- Setting Camera")
	s.camera = rl.Camera2D{
		Target: rl.Vector2{X: 0, Y: 0},
		Offset: rl.Vector2{
			X: float32(ScreenWidth) / 2,
			Y: float32(ScreenHeight) / 2},
		Rotation: 0.0,
		Zoom:     1.0,
	}

	// start running
	rl.TraceLog(rl.LogDebug, "- Start Play")
	s.running = true
	s.quit = false
	s.lose = false

}

// HandleEvents --------------------------
func (s *ScenePlay) HandleEvents() {

	// control camera
	s.controlCamera(&s.camera)

	// control player
	s.controlPlayer(&s.player)

	// reset itens
	if rl.IsKeyPressed(rl.KeySpace) {
		for i := range s.stage.itens {
			for {
				s.stage.itens[i].RandomPosition(
					s.stage.maptile.numCols,
					s.stage.maptile.numRows)

				if s.stage.maptile.CheckCollision(s.stage.itens[i].box) == 0 {
					break
				}
			}
		}
	}

	// exit
	if rl.WindowShouldClose() {
		s.running = false
		s.quit = true
	}
	// win - for debug
	if rl.IsKeyPressed(rl.KeyEnter) {
		s.Winner()
		return
	}
}
func (s *ScenePlay) Winner() {
	s.running = false
	s.lose = false
	s.quit = false
	s.level++

	if s.level > 3 {
		s.level = 0
	}

}
func (s *ScenePlay) Lose() {
	s.running = false
	s.quit = false
	s.lose = true
	rl.WaitTime(0.5)
}

// UpdateScene --------------------------
func (s *ScenePlay) UpdateScene() {
	// check lose conditions
	if s.player.life < 1 {
		s.Lose()
		return
	}
	// check victory conditions
	if s.stage.CheckVictory(s.player.score - s.record) {
		s.Winner()
		return
	}

	// update camera
	s.camera.Target.X = s.player.box.X
	s.camera.Target.Y = s.player.box.Y

	// set face direction
	s.player.Rotate()

	// move player
	if s.player.move {
		// move axis X
		s.player.MoveX()
		if s.stage.maptile.CheckCollision(s.player.box) == 1 {
			s.player.UndoX()
		}

		// move axis Y
		s.player.MoveY()
		if s.stage.maptile.CheckCollision(s.player.box) == 1 {
			s.player.UndoY()
		}
	}

	//  enemies - check collision and move
	for i := range s.stage.enemies {

		// if s.stage.enemies[i] == nil {
		// 	continue;
		// }

		if !s.stage.enemies[i].dead {
			// check collision with player
			if s.stage.enemies[i].CheckCollision(&s.player) {
				s.stage.enemies[i].CollisionReact(&s.player)
			}

			// enemy rotate face
			s.stage.enemies[i].Rotate()

			// move Axis X
			s.stage.enemies[i].MoveX()
			// check collision with WALL
			if s.stage.maptile.CheckCollision(s.stage.enemies[i].box) == 1 {
				s.stage.enemies[i].UndoX()
				s.stage.enemies[i].velocity.X = -(s.stage.enemies[i].velocity.X)
			}

			// move Axis Y
			s.stage.enemies[i].MoveY()
			// check collision with WALL
			if s.stage.maptile.CheckCollision(s.stage.enemies[i].box) == 1 {
				s.stage.enemies[i].UndoY()
				s.stage.enemies[i].velocity.Y = -(s.stage.enemies[i].velocity.Y)
			}
		}
	}

	// update items - check collision and actions
	for i := range s.stage.itens {
		if !s.stage.itens[i].dead {
			if s.stage.itens[i].CheckCollision(&s.player) {
				s.stage.itens[i].CollisionReact()
				s.player.score++
			}
		}
	}
}

// DrawScene -------------------------
func (s *ScenePlay) DrawScene() {

	rl.BeginDrawing()

	rl.ClearBackground(rl.RayWhite)

	// draw stage
	rl.BeginMode2D(s.camera)

	// draw Tile map
	s.DrawTilemap()
	// draw itens
	s.DrawItens()
	// draw enemies
	s.DrawEnemies()
	// draw player
	s.DrawPlayer()

	rl.EndMode2D()

	// DRAW HUB
	s.DrawHud()

	rl.EndDrawing()
}

// debug UI
func (s *ScenePlay) DrawDebugUI() {
	// draw DEBUG UI
	rl.DrawText("DEBUGS", 5, ScreenHeight-50, 10, rl.Black)
	rl.DrawText("- + Zoom IN / - Zoom OUT", 15, ScreenHeight-40, 10, rl.DarkGray)
	rl.DrawText("- A/W/S/D to Rotate", 15, ScreenHeight-30, 10, rl.DarkGray)
	rl.DrawText(fmt.Sprintf("-- Player Action %d", s.player.action), 15, ScreenHeight-20, 10, rl.DarkGray)

}

// draw Player
func (s *ScenePlay) DrawPlayer() {
	s.player.Draw()
}

// draw Tilemap
func (s *ScenePlay) DrawTilemap() {

	s.stage.maptile.Draw()

}

// draw enemies
func (s *ScenePlay) DrawEnemies() {
	for i := range s.stage.enemies {
		// verifica se vivo
		if s.stage.enemies[i].dead {
			continue
		}
		// verifica se dentro da visão do jogador
		if s.player.vision/s.camera.Zoom < rl.Vector2Distance(s.player.position(), s.stage.enemies[i].position()) {
			continue
		}

		s.stage.enemies[i].Draw()

	}
}

// draw Itens
func (s *ScenePlay) DrawItens() {
	for i := range s.stage.itens {

		if s.stage.itens[i].dead {
			continue
		}
		// verifica se dentro da visão do jogador
		if s.player.vision/s.camera.Zoom < rl.Vector2Distance(s.player.position(), s.stage.itens[i].position()) {
			continue
		}

		s.stage.itens[i].Draw()
	}
}

// draw HUD
func (s *ScenePlay) DrawHud() {
	rl.DrawText("VIDA:", 10, 10, 20, rl.Black)
	rl.DrawRectangleGradientH(
		70,
		10,
		int32(s.player.life)*2,
		15,
		rl.Orange,
		rl.Green)

	rl.DrawRectangleLines(
		70,
		10,
		200,
		15,
		rl.Black)
	// score points
	rl.DrawText(fmt.Sprintf("PONTOS:  %d", s.player.score), 10, 30, 20, rl.Black)
	// Current level
	rl.DrawText(fmt.Sprintf("FASE:  %d", s.level+1), ScreenWidth-160, 30, 30, rl.Black)
	// itens
	rl.DrawText(fmt.Sprintf("Itens:  %d", s.stage.numItems), ScreenWidth-160, 70, 30, rl.Black)
}

// draw Winner Screen
func (s *ScenePlay) DrawWinner() {

	rl.BeginDrawing()

	rl.DrawRectangle(
		50,
		180,
		430,
		160,
		rl.Color{R: 180, G: 180, B: 250, A: 100})
	rl.DrawText("YOU WIN:", 80, 200, 60, rl.Black)
	rl.DrawText("Go to NEXT LEVEL", 80, 280, 40, rl.Black)

	rl.EndDrawing()

}

func (s *ScenePlay) EndScene() {
	s.record = s.player.score
}

func (s *ScenePlay) ShouldQuit() bool {
	return s.quit
}

// -----------------------------------------

func (s *ScenePlay) controlPlayer(targetPlayer *Character) {

	targetPlayer.velocity = rl.Vector2Zero()

	if rl.IsKeyDown(rl.KeyW) {
		targetPlayer.velocity.Y += -1.0
	}
	if rl.IsKeyDown(rl.KeyS) {
		targetPlayer.velocity.Y += 1.0
	}
	if rl.IsKeyDown(rl.KeyA) {
		targetPlayer.velocity.X += -1.0
	}
	if rl.IsKeyDown(rl.KeyD) {
		targetPlayer.velocity.X += 1.0
	}

	// check if moved, else make idle action
	if targetPlayer.velocity != rl.Vector2Zero() {
		targetPlayer.action = ACTION_MOVE
		targetPlayer.move = true
	} else {
		targetPlayer.action = ACTION_IDLE
		targetPlayer.move = false
	}

}

func (s *ScenePlay) controlCamera(targetCam *rl.Camera2D) {

	// offset
	if rl.IsKeyDown(rl.KeyUp) {
		targetCam.Offset.Y += 2
	}
	if rl.IsKeyDown(rl.KeyDown) {
		targetCam.Offset.Y -= 2
	}
	if rl.IsKeyDown(rl.KeyRight) {
		targetCam.Offset.X -= 2
	}
	if rl.IsKeyDown(rl.KeyLeft) {
		targetCam.Offset.X += 2
	}

	// zoom
	if rl.IsKeyDown(rl.KeyKpAdd) {
		targetCam.Zoom -= 0.01
	}
	if rl.IsKeyDown(rl.KeyKpSubtract) {
		targetCam.Zoom += 0.01
	}
}
*/
