package sprites

import rl "github.com/gen2brain/raylib-go/raylib"

type Sprite struct {
	spritesheet *rl.Texture2D
	//sourceX, sourceY, sourceWidth, sourceHeight float32
	source, dest    rl.Rectangle
	totalFrames     int
	totalAnimations int
	currentFrame    int
	currentAnime    int
	rotation        float32
}

func NewSprite(spritesheet *rl.Texture2D, source rl.Rectangle) Sprite {
	var s Sprite
	s.Load(spritesheet, source)
	return s
}

func (s *Sprite) Load(spritesheet *rl.Texture2D, source rl.Rectangle) {
	s.totalAnimations = 1
	s.totalFrames = 1

	s.currentAnime = 0
	s.currentFrame = 0
	s.source = source
	s.spritesheet = spritesheet
}

func (s *Sprite) Draw(box rl.Rectangle) {
	if s.spritesheet == nil {
		return
	}

	//get current animation and frame
	source := rl.Rectangle{
		X:      s.source.X + (float32(s.currentFrame * int(s.source.Width))),
		Y:      s.source.Y + (float32(s.currentAnime * int(s.source.Height))),
		Width:  s.source.Width,
		Height: s.source.Height}

	// set destination
	dest := rl.Rectangle{
		X:      box.X,
		Y:      box.Y,
		Width:  source.Width,
		Height: source.Height,
	}

	s.dest = dest

	//Draw
	//	rl.DrawCircleLines(int32(box.X), int32(box.Y), box.Width/2, rl.Lime)

	rl.DrawTexturePro(
		*s.spritesheet,
		source,
		dest,
		rl.Vector2{X: s.source.Width / 2, Y: s.source.Height / 2},
		s.rotation,
		rl.White)
}
