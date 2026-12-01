package cenas

type ICena interface {
	//metodos públicos
	CenaTipo() CenaTipo
	ProximaCenaTipo() CenaTipo
	Pause() bool
	Sair() bool
	Carregar() error
	Executar() error
	Descarregar() error

	// metodos privados
	// controleEntradas() error
	// atualizarEntidades() error
	// desenharCena() error
}
