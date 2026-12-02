package cenas

type ICena interface {
	//metodos públicos

	ProximaCenaTipo() CenaTipo

	Carregar() error
	Descarregar() error

	// metodos privados
	ControleEntradas() error
	AtualizacaoEntidades() error
	DesenhoCena() error
	ModoPause()

	Sair() bool
	Pause() bool
}
