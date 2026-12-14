package cenas

type ICena interface {
	//metodos públicos
	Carregar() error
	Descarregar() error
	DeveSairDaCena() bool
	ProximaCenaTipo() CenaTipo

	// metodo de execução da cena
	ControleEntradas()
	AtualizacaoCena()
	DesenhoCena()
}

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
	ProximaCenaTipo CenaTipo
	Vitoria         bool
}

func NovoDadosTransicao(tipo CenaTipo, vitoria bool) *DadosTransicao {
	return &DadosTransicao{
		ProximaCenaTipo: tipo,
		Vitoria:         vitoria,
	}
}

const (
	VAZIO    CenaTipo = iota // 0
	INTRO                    // 1
	MENU                     // 2
	JOGO                     // 3
	GAMEOVER                 // 4
	SAIR                     // 5
)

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
