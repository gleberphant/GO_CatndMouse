package cenas

var (
	ScreenWidth  int32 = 1024
	ScreenHeight int32 = 768
)

type GameConfig struct {
	ScreenWidth  int32
	ScreenHeight int32
	Debug        bool
	Teste        bool
}

type ICena interface {
	Carregar()
	Controle()
	Update()
	Desenhar()
	Finalizar()

	ProximaCena() string
	Sair() bool
}
