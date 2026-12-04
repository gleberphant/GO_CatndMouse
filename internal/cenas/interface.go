package cenas

type ICena interface {
	//metodos públicos
	Carregar() error
	Descarregar() error
	Sair() bool
	ProximaCenaTipo() CenaTipo

	// metodo de execução da cena
	ControleEntradas()
	AtualizacaoEntidades()
	DesenhoCena()
	ChecarCondicoes()
}

// para checar se as interfaces estao implementadas
var (
	_ ICena = (*cenaIntro)(nil)

	_ ICena = (*cenaMenu)(nil)

	_ ICena = (*cenaJogo)(nil)
	_ ICena = (*cenaGameOver)(nil)
)
