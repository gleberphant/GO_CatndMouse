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
