package cenas

import (
	"fmt"
	"math"

	"example.com/gosnake/internals/entidades"
	"example.com/gosnake/internals/fases"
	rl "github.com/gen2brain/raylib-go/raylib"
)

type ScenePlay struct {
	camera rl.Camera2D
	player entidades.Character
	stage  fases.Stage
	level  int
	record int
	Lose   bool

	executando bool
	sair       bool
	perdeu     bool

	config *GameConfig
}

func NovaCenaPlay(config *GameConfig) *ScenePlay {
	return &ScenePlay{config: config}
}

// Load --------------------------
func (s *ScenePlay) Carregar() {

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
		s.stage.Load("mapTest32", 8)

	}

	screenWidth := s.config.ScreenWidth
	screenHeight := s.config.ScreenHeight

	// Load player
	rl.TraceLog(rl.LogDebug, "- loading Player")
	s.player.Load()
	s.player.Vida = 100
	s.player.CampoVisao = float32(math.Sqrt(math.Pow(float64(screenWidth), 2)+math.Pow(float64(screenHeight), 2)) / 2)

	// Player start location
	for {
		s.player.RandomPosition(
			s.stage.Maptile.NumCols-1,
			s.stage.Maptile.NumRows-1)

		if s.stage.Maptile.CheckCollision(s.player.Box) == 0 {
			break
		}
	}

	// set camera
	rl.TraceLog(rl.LogDebug, "- Setting Camera")
	s.camera = rl.Camera2D{
		Target: rl.Vector2{X: 0, Y: 0},
		Offset: rl.Vector2{
			X: float32(screenWidth) / 2,
			Y: float32(screenHeight) / 2},
		Rotation: 0.0,
		Zoom:     1.0,
	}

	// start running
	rl.TraceLog(rl.LogDebug, "- Start Play")
	s.executando = true
	s.sair = false
	s.perdeu = false

}

// HandleEvents --------------------------
func (s *ScenePlay) Controle() {

	// control camera
	s.controlCamera(&s.camera)

	// control player
	s.controlPlayer(&s.player)

	// reset itens
	if rl.IsKeyPressed(rl.KeySpace) {
		for i := range s.stage.Itens {
			for {
				s.stage.Itens[i].RandomPosition(
					s.stage.Maptile.NumCols-1,
					s.stage.Maptile.NumRows-1)

				if s.stage.Maptile.CheckCollision(s.stage.Itens[i].Box) == 0 {
					break
				}
			}
		}
	}

	// exit
	if rl.WindowShouldClose() {
		s.executando = false
		s.sair = true
	}
	// vencer instantaneo para  debug
	if rl.IsKeyPressed(rl.KeyEnter) {
		s.vencer()
		return
	}
}

// UpdateScene --------------------------
func (s *ScenePlay) Update() {
	// check lose conditions
	if s.player.Vida < 1 {
		s.perder()
		return
	}
	// check victory conditions
	if s.stage.CheckVictory(s.player.Pontuacao - s.record) {
		s.vencer()
		return
	}

	// update camera
	s.camera.Target.X = s.player.Box.X
	s.camera.Target.Y = s.player.Box.Y

	// atualizar direcao do jogador
	s.player.Rotate()

	// jogador agir
	if s.player.Movimento {
		// move axis X
		s.player.MoveX()
		if s.stage.Maptile.CheckCollision(s.player.Box) == 1 {
			s.player.UndoX()
		}

		// move axis Y
		s.player.MoveY()
		if s.stage.Maptile.CheckCollision(s.player.Box) == 1 {
			s.player.UndoY()
		}
	}

	// inimigos checam colisao e executa ações
	for i := range s.stage.Inimigos {

		// if s.stage.Inimigos[i] == nil {
		// 	continue;
		// }

		if !s.stage.Inimigos[i].Dead {
			// check collision with player
			if s.stage.Inimigos[i].CheckCollision(&s.player) {
				s.stage.Inimigos[i].CollisionReact(&s.player)
			}

			// enemy rotate face
			s.stage.Inimigos[i].Rotate()

			// move Axis X
			s.stage.Inimigos[i].MoveX()
			// check collision with WALL
			if s.stage.Maptile.CheckCollision(s.stage.Inimigos[i].Box) == 1 {
				s.stage.Inimigos[i].UndoX()
				s.stage.Inimigos[i].VetorVelocidade.X = -(s.stage.Inimigos[i].VetorVelocidade.X)
			}

			// move Axis Y
			s.stage.Inimigos[i].MoveY()
			// check collision with WALL
			if s.stage.Maptile.CheckCollision(s.stage.Inimigos[i].Box) == 1 {
				s.stage.Inimigos[i].UndoY()
				s.stage.Inimigos[i].VetorVelocidade.Y = -(s.stage.Inimigos[i].VetorVelocidade.Y)
			}
		}
	}

	// items checam colisao e executa ações
	for i := range s.stage.Itens {
		if !s.stage.Itens[i].Dead {
			if s.stage.Itens[i].CheckCollision(&s.player) {
				s.stage.Itens[i].CollisionReact()
				s.player.Pontuacao++
			}
		}
	}
}

// Desenha o resultado final -------------------------
func (s *ScenePlay) Desenhar() {
	rl.BeginDrawing()

	rl.ClearBackground(rl.RayWhite)

	if s.executando == false && s.perdeu == false {
		s.desenharVitoria()
		return
	}

	// draw stage
	rl.BeginMode2D(s.camera)

	// draw Tile map
	s.stage.Maptile.Draw()
	s.desenharItens()
	s.desenharInimigos()
	s.desenharJogador()
	s.desenharHUDJogador()
	rl.EndMode2D()

	rl.EndDrawing()
}

func (s *ScenePlay) Sair() bool {
	return !s.executando
}

func (s *ScenePlay) Finalizar() {}

func (s *ScenePlay) ProximaCena() string {
	if s.perdeu {
		return "gameover"
	}
	if s.sair {
		return "menu"
	}
	return "proximafase"
}

//// metodos privados

func (s *ScenePlay) vencer() {
	s.executando = false
	s.perdeu = false
	s.sair = false
	s.level++

	if s.level > 3 {
		s.level = 0
	}

}
func (s *ScenePlay) perder() {
	s.executando = false
	s.sair = false
	s.perdeu = true
	rl.WaitTime(0.5)
}

func (s *ScenePlay) encerrar() {
	s.executando = false
	s.sair = true
	s.perdeu = false
	rl.WaitTime(0.5)
}

func (s *ScenePlay) desenharJogador() {
	s.player.Draw()

}

func (s *ScenePlay) desenharItens() {
	for i := range s.stage.Itens {

		if s.stage.Itens[i].Dead {
			continue
		}
		// verifica se dentro da visão do jogador
		if s.player.CampoVisao/s.camera.Zoom < rl.Vector2Distance(s.player.Position(), s.stage.Itens[i].Position()) {
			continue
		}

		s.stage.Itens[i].Draw()
	}
}
func (s *ScenePlay) desenharInimigos() {
	// draw Inimigos
	for i := range s.stage.Inimigos {
		// verifica se vivo
		if s.stage.Inimigos[i].Dead {
			continue
		}
		// verifica se dentro da visão do jogador
		if s.player.CampoVisao/s.camera.Zoom < rl.Vector2Distance(s.player.Position(), s.stage.Inimigos[i].Position()) {
			continue
		}

		s.stage.Inimigos[i].Draw()

	}

}

func (s *ScenePlay) desenharHUDJogador() {

	// DRAW INTERFACES HUB
	screenWidth := s.config.ScreenWidth
	rl.DrawText("VIDA:", 10, 10, 20, rl.Black)
	rl.DrawRectangleGradientH(
		70,
		10,
		int32(s.player.Vida)*2,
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
	rl.DrawText(fmt.Sprintf("PONTOS:  %d", s.player.Pontuacao), 10, 30, 20, rl.Black)
	// Current level
	rl.DrawText(fmt.Sprintf("FASE:  %d", s.level+1), screenWidth-160, 30, 30, rl.Black)
	// itens
	rl.DrawText(fmt.Sprintf("Itens:  %d", s.stage.NumItens), screenWidth-160, 70, 30, rl.Black)

}

// desenha interface de debug UI
func (s *ScenePlay) desenharUIDebug() {
	screenHeight := s.config.ScreenHeight
	// draw DEBUG UI
	rl.DrawText("DEBUGS", 5, screenHeight-50, 10, rl.Black)
	rl.DrawText("- + Zoom IN / - Zoom OUT", 15, screenHeight-40, 10, rl.DarkGray)
	rl.DrawText("- A/W/S/D to Rotate", 15, screenHeight-30, 10, rl.DarkGray)
	rl.DrawText(fmt.Sprintf("-- Player Action %d", s.player.Acao), 15, screenHeight-20, 10, rl.DarkGray)

}

// -----------------------------------------

func (s *ScenePlay) desenharVitoria() {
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

func (s *ScenePlay) controlPlayer(targetPlayer *entidades.Character) {

	targetPlayer.VetorVelocidade = rl.Vector2Zero()

	if rl.IsKeyDown(rl.KeyW) {
		targetPlayer.VetorVelocidade.Y += -1.0
	}
	if rl.IsKeyDown(rl.KeyS) {
		targetPlayer.VetorVelocidade.Y += 1.0
	}
	if rl.IsKeyDown(rl.KeyA) {
		targetPlayer.VetorVelocidade.X += -1.0
	}
	if rl.IsKeyDown(rl.KeyD) {
		targetPlayer.VetorVelocidade.X += 1.0
	}

	// check if moved, else make idle action
	if targetPlayer.VetorVelocidade != rl.Vector2Zero() {
		targetPlayer.Acao = entidades.ACTION_MOVE
		targetPlayer.Movimento = true
	} else {
		targetPlayer.Acao = entidades.ACTION_IDLE
		targetPlayer.Movimento = false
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
		targetCam.Zoom += 0.01
	}
	if rl.IsKeyDown(rl.KeyKpSubtract) {
		targetCam.Zoom -= 0.01
		if targetCam.Zoom < 0.2 {
			targetCam.Zoom = 0.2
		}
	}
}
