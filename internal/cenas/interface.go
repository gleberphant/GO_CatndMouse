package cenas

type ICena interface {
	//metodos públicos
	Carregar() error
	Descarregar() error
	Sair() bool
	ProximaCenaTipo() CenaTipo

	// metodo de execução da cena
	ControleEntradas() error
	AtualizacaoEntidades() error
	DesenhoCena() error
	ChecarCondicoes() error
}
