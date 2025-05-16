/* TODO
- CRIAR MAP TILE
- CHECAR COLISÃO COM ITENS
*/

package main

import (
	rl "github.com/gen2brain/raylib-go/raylib"
)

var (
	screenWidth  int32 = 800
	screenHeight int32 = 600
	numItens     int   = 10
	numEnemies   int   = 3
)



func main() {
	rl.InitWindow(screenWidth, screenHeight, "GO GAME RAY LIB")
	debug := true
	defer rl.CloseWindow()

	menu := sceneMenu{}
	game := scenePlay{}
	over := sceneOver{}

	for {

		if !debug {
			if !menu.Run() {
				break
			}
		}

		game.Run()

		if !over.Run() {
			break
		}

	}

}
