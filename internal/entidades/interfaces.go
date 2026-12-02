package entidades

type IObjeto interface {
	Mover()
	Desenhar()
	Matar()

	ChecarColisao(alvo *Objeto) bool
	Reacao()
}
