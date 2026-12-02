package cenas

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

type SceneMenu struct {
	config      *GameConfig
	proximaCena string
	sair        bool
}

func NovaCenaMenu(config *GameConfig) *SceneMenu {
	return &SceneMenu{config: config}
}

func (s *SceneMenu) Carregar() {
	s.sair = false

}

func (s *SceneMenu) Controle() {

	if rl.IsKeyDown(rl.KeyEnter) {
		s.proximaCena = "jogar"
		s.sair = true
	}
	if rl.IsKeyDown(rl.KeyEscape) {
		s.proximaCena = "fechar"
		s.sair = true
	}

}

func (s *SceneMenu) Update() {

}
func (s *SceneMenu) Desenhar() {
	rl.BeginDrawing()

	rl.ClearBackground(rl.Black)

	rl.DrawText("GAME CAT AND MOUSE GO:", 20, 100, 60, rl.White)
	rl.DrawText("", 20, 200, 60, rl.White)
	rl.DrawText("- PRESS ENTER TO PLAY ", 20, 270, 40, rl.White)
	rl.DrawText("- PRESS  ESC  TO QUIT ", 20, 310, 40, rl.White)

	rl.EndDrawing()
}

func (s *SceneMenu) Sair() bool {
	return s.sair
}

func (s *SceneMenu) Finalizar() {}

func (s *SceneMenu) ProximaCena() string {
	return s.proximaCena
}
