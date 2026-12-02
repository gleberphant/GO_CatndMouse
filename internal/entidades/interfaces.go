package entidades

type IObjeto interface {
	Mover()

	ChecarColisao(alvo *Objeto) bool

	Reacao()

	Desenhar()
}
