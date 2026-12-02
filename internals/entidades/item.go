package entidades

type Item struct {
	ObjetoBase
}

func (s *Item) CollisionReact() {
	s.Kill()
}
