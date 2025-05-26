package main

import rl "github.com/gen2brain/raylib-go/raylib"

type Sprite struct {
	spritesheet      *rl.Texture2D
	source           rl.Rectangle
	dest             rl.Rectangle
	totalFrames      int
	totalAnimations  int
	currentFrame     int
	currentAnimation int
	rotation         float32
}

func (s *Sprite) Load(spritesheet *rl.Texture2D, source rl.Rectangle) {
	s.totalAnimations = 1
	s.totalFrames = 1

	s.currentAnimation = 0
	s.currentFrame = 0
	s.spritesheet = spritesheet
}

func (s *Sprite) Draw(position rl.Vector2) {
	//get current animation and frame
	s.source.X = float32(s.currentFrame) * s.source.Width
	s.source.Y = float32(s.currentAnimation) * s.source.Height

	// set destination
	s.dest.X = position.X
	s.dest.Y = position.Y

	// fix origin axis
	s.dest.X += s.dest.Width / 2
	s.dest.Y += s.dest.Height / 2

	//Draw
	rl.DrawTexturePro(
		*s.spritesheet,
		s.source,
		s.dest,
		rl.Vector2{X: s.dest.Width / 2, Y: s.dest.Height / 2},
		s.rotation,
		rl.White)

}
