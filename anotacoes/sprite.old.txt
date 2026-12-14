package sprites

import rl "github.com/gen2brain/raylib-go/raylib"

type Sprite struct {
	Spritesheet *rl.Texture2D
	//sourceX, sourceY, sourceWidth, sourceHeight float32
	Source, Dest    rl.Rectangle
	totalFrames     int
	totalAnimations int
	currentFrame    int
	currentAnime    int
	rotation        float32
}

func NovoSprite(spritesheet *rl.Texture2D, source rl.Rectangle) *Sprite {
	return &Sprite{Spritesheet: spritesheet, Source: source}
}

func (s *Sprite) Load(spritesheet *rl.Texture2D, source rl.Rectangle) {
	s.totalAnimations = 1
	s.totalFrames = 1

	s.currentAnime = 0
	s.currentFrame = 0
	s.Source = source
	s.Spritesheet = spritesheet
}

func (s *Sprite) Draw(box rl.Rectangle) {
	//get current animation and frame
	source := rl.Rectangle{
		X:      s.Source.X + (float32(s.currentFrame * int(s.Source.Width))),
		Y:      s.Source.Y + (float32(s.currentAnime * int(s.Source.Height))),
		Width:  s.Source.Width,
		Height: s.Source.Height}

	// set destination
	dest := rl.Rectangle{
		X:      box.X,
		Y:      box.Y,
		Width:  source.Width,
		Height: source.Height,
	}

	s.Dest = dest

	//Draw
	//	rl.DrawCircleLines(int32(box.X), int32(box.Y), box.Width/2, rl.Lime)

	rl.DrawTexturePro(
		*s.Spritesheet,
		source,
		dest,
		rl.Vector2{X: s.Source.Width / 2, Y: s.Source.Height / 2},
		s.rotation,
		rl.White)
}
