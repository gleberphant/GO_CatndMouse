package entidades

type Object interface {
	Load()
	Move()
	Draw()
	Kill()

	CheckCollision(target *Character) bool
	CollisionReact()
}
