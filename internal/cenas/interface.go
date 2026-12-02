package cenas

type ICena interface {
	//metodos públicos

	ProximaCenaTipo() CenaTipo

	Carregar() error
	Executar() error
	Descarregar() error

	// metodos privados
	// controleEntradas() error
	// atualizarEntidades() error
	// desenharCena() error
}
