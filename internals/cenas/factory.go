package cenas

// Cena Abstract Factory
func CenaFactory(tipo CenaTipo) ICena {

	switch tipo {
	case INTRO:
		return NovaCenaIntro()
	case MENU:
		return NovaCenaIntro()
	case JOGO:
		return NovaCenaIntro()
	case GAMEOVER:
		return NovaCenaIntro()
	default:
		return nil
	}

}
