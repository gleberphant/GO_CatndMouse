package main

import rl "github.com/gen2brain/raylib-go/raylib"

type Sprite struct {
	spritesheet      *rl.Texture2D
	source           rl.Rectangle
	totalFrames      int
	totalAnimations  int
	currentFrame     int
	currentAnimation int
	rotation         float32
}

func (s *Sprite) Load(spritesheet *rl.Texture2D) {
	s.totalAnimations = 2
	s.totalFrames = 1

	s.currentAnimation = 0
	s.currentFrame = 0
	s.spritesheet = spritesheet
}

func (s *Sprite) Draw(dest rl.Rectangle) {
	//get current animation and frame
	s.source.X = float32(s.currentFrame) * s.source.Width
	s.source.Y = float32(s.currentAnimation) * s.source.Height

	// fix origin axis
	dest.X += dest.Width / 2
	dest.Y += dest.Height / 2

	rl.DrawTexturePro(
		*s.spritesheet,
		s.source,
		dest,
		rl.Vector2{X: dest.Width / 2, Y: dest.Height / 2},
		s.rotation,
		rl.White)

}
