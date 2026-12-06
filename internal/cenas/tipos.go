package cenas

// tipos comandos
const (
	CIMA uint8 = iota
	BAIXO
	ESQUERDA
	DIREITA
	ACAO
	ZOOM_IN
	ZOOM_OUT
)

type Comando struct {
	teclas  []int32
	comando func()
}

// type comando func()
type DadosTransicao struct {
	ProximoTipo CenaTipo
	Vitoria     bool
}

func NovoDadosTransicao(tipo CenaTipo, vitoria bool) *DadosTransicao {
	return &DadosTransicao{
		ProximoTipo: tipo,
		Vitoria:     vitoria,
	}
}

type CenaTipo uint8

func (s CenaTipo) String() string {
	switch s {
	case INTRO:
		return "INTRO"
	case MENU:
		return "MENU"
	case JOGO:
		return "JOGO"
	case GAMEOVER:
		return "GAMEOVER"
	case SAIR:
		return "SAIR"
	default:
		return "DESCONHECIDA"
	}
}

// func (s CenaTipo) String() string {
// 	return [...]string{"VAZIO", "INTRO", "MENU", "JOGO", "GAMEOVER", "SAIR"}[s]
// }

const (
	VAZIO    CenaTipo = iota // 0
	INTRO                    // 1
	MENU                     // 2
	JOGO                     // 3
	GAMEOVER                 // 4
	SAIR                     // 5
)
