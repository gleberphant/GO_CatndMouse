package cenas

import rl "github.com/gen2brain/raylib-go/raylib"

type SceneOver struct {
	ICena
	config *GameConfig
}

func NovaSceneOver(config *GameConfig) *SceneOver {
	return &SceneOver{config: config}
}

func (s *SceneOver) Draw() {
	rl.BeginDrawing()

	rl.ClearBackground(rl.Black)
	rl.DrawText("GAME OVER:", 20, 200, 60, rl.White)
	rl.DrawText("[ENTER] TO REPLAY [ESC] TO QUIT ", 20, 280, 40, rl.White)

	rl.EndDrawing()
}

func (s *SceneOver) ProximaCena() string {
	return "menu"
}
func (s *SceneOver) Sair() bool {
	return true
}
