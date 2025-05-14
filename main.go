package main

import rl "github.com/gen2brain/raylib-go/raylib"

var (
	screenWidth  int32 = 800
	screenHeight int32 = 600
	numBuilds    int   = 10
	numEnemies   int   = 3
)

// type tile struct {
// 	rec   rl.Rectangle
// 	color rl.Color
// 	size  int
// }

type build struct {
	rec   rl.Rectangle
	color rl.Color
}

func (b *build) initBuild() {
	b.rec = rl.Rectangle{X: 0, Y: 0, Width: 0, Height: 0}
	b.color = rl.Color{R: 0, G: 0, B: 0, A: 255}
}

func (b *build) randomPosition() {
	b.rec.X = float32(rl.GetRandomValue(10, screenWidth-20))
	b.rec.Y = float32(rl.GetRandomValue(10, screenHeight-20))
	b.rec.Width = float32(20)
	b.rec.Height = float32(20)

	b.color.R = uint8(rl.GetRandomValue(150, 250))
	b.color.G = uint8(rl.GetRandomValue(150, 250))
	b.color.B = uint8(rl.GetRandomValue(150, 250))
	b.color.A = 255
}

type character struct {
	collision  rl.Rectangle
	color      rl.Color
	dirX, dirY int
}

func (c *character) initChar() {
	c.collision = rl.Rectangle{X: 400, Y: 280, Width: 40, Height: 40}
	c.color = rl.Color{R: 0, G: 0, B: 0, A: 255}
	c.dirX, c.dirY = 1, 1
}

func (c *character) randomPosition() {
	c.collision.X = float32(rl.GetRandomValue(40, screenWidth-40))
	c.collision.Y = float32(rl.GetRandomValue(40, screenHeight-40))
	c.collision.Width = float32(20)
	c.collision.Height = float32(20)

	c.color.R = uint8(rl.GetRandomValue(100, 200))
	c.color.G = uint8(rl.GetRandomValue(100, 200))
	c.color.B = uint8(rl.GetRandomValue(100, 200))
	c.color.A = 255
}

func main() {
	rl.InitWindow(screenWidth, screenHeight, "GO RAYLIB")

	defer rl.CloseWindow()

	player := character{
		collision: rl.Rectangle{X: 400, Y: 280, Width: 40, Height: 40},
		color:     rl.Color{R: 0, G: 0, B: 0, A: 255},
	}

	enemies := make([]character, numEnemies)
	for i := range enemies {
		enemies[i].initChar()
		enemies[i].randomPosition()
	}

	builds := make([]build, numBuilds)
	for i := range builds {
		builds[i].initBuild()
		builds[i].randomPosition()
	}

	camera := rl.Camera2D{}

	camera.Target = rl.NewVector2(float32(0), float32(0))
	camera.Offset = rl.NewVector2(float32(0), float32(0))
	camera.Rotation = 0.0
	camera.Zoom = 1.0

	rl.SetTargetFPS(60)

	for !rl.WindowShouldClose() {
		// Handle event
		// control player
		if rl.IsKeyDown(rl.KeyW) {
			player.collision.Y -= 2
		}
		if rl.IsKeyDown(rl.KeyS) {
			player.collision.Y += 2
		}
		if rl.IsKeyDown(rl.KeyA) {
			player.collision.X -= 2
		}
		if rl.IsKeyDown(rl.KeyD) {
			player.collision.X += 2
		}

		// control camera
		if rl.IsKeyDown(rl.KeyUp) {
			camera.Offset.Y += 2
		}
		if rl.IsKeyDown(rl.KeyDown) {
			camera.Offset.Y -= 2
		}
		if rl.IsKeyDown(rl.KeyRight) {
			camera.Offset.X -= 2
		}
		if rl.IsKeyDown(rl.KeyLeft) {
			camera.Offset.X += 2
		}

		if rl.IsKeyDown(rl.KeyKpAdd) {
			camera.Zoom -= 0.01
		}

		if rl.IsKeyDown(rl.KeyKpSubtract) {
			camera.Zoom += 0.01
		}

		// reset builds
		if rl.IsKeyPressed(rl.KeySpace) {
			for i := range builds {
				builds[i].randomPosition()
			}
		}

		// update scene
		camera.Target = rl.NewVector2(0, 0)

		// update enemies
		for i := range enemies {

			if enemies[i].collision.X > float32(screenWidth) {
				enemies[i].dirX = -enemies[i].dirX
			} else if enemies[i].collision.X < float32(10) {
				enemies[i].dirX = -enemies[i].dirX
			}

			if enemies[i].collision.Y > float32(screenHeight) {
				enemies[i].dirY = -enemies[i].dirY
			} else if enemies[i].collision.Y < float32(10) {
				enemies[i].dirY = -enemies[i].dirY
			}

			enemies[i].collision.X += 2*float32(enemies[i].dirX)
			enemies[i].collision.Y += 2*float32(enemies[i].dirY)

		}

		// draw
		rl.BeginDrawing()

		rl.ClearBackground(rl.RayWhite)

		// draw scenario
		rl.BeginMode2D(camera)

		for i := range numBuilds {
			rl.DrawRectangle(
				builds[i].rec.ToInt32().X,
				builds[i].rec.ToInt32().Y,
				builds[i].rec.ToInt32().Width,
				builds[i].rec.ToInt32().Height,
				builds[i].color)
		}

		// draw enemies
		for i := range enemies {
			rl.DrawCircle(
				enemies[i].collision.ToInt32().X,
				enemies[i].collision.ToInt32().Y,
				enemies[i].collision.Width,
				enemies[i].color)
		}

		// draw player
		rl.DrawCircle(player.collision.ToInt32().X, player.collision.ToInt32().Y, player.collision.Width/3, rl.Red)

		rl.EndMode2D()

		// draw ui
		rl.DrawText("CONTROLS:", 10, 10, 10, rl.Black)
		rl.DrawText("- Up/Down/Right/Left to move Offset", 20, 20, 10, rl.DarkGray)
		rl.DrawText("- A/W/S/D to Rotate", 20, 30, 10, rl.DarkGray)

		rl.EndDrawing()
	}
}
