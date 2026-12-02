package cenas

var mapa = map[CenaTipo]func() ICena{
	INTRO:    novaCenaIntro,
	MENU:     novaCenaMenu,
	JOGO:     novaCenaJogo,
	GAMEOVER: novaCenaGameOver,
}

// Cena Abstract Factory
func FabricarCena(tipo CenaTipo) ICena {

	switch tipo {
	case INTRO:
		return novaCenaIntro()
	case MENU:
		return novaCenaMenu()
	case JOGO:
		return novaCenaJogo()
	case GAMEOVER:
		return novaCenaGameOver()
	default:
		return nil
	}

}
