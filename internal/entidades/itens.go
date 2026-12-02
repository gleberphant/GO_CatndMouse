package entidades

type Item struct {
	Objeto
}

func (s *Item) CollisionReact() {
	s.Matar()
}
