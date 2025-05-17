package main

import "fmt"

type TestApp struct {
}

func (t *TestApp) TestMaptile() {

	fmt.Println("- loading MapTile")
	var maptile MapTile
	maptile.Load("map01.map")

	for i := range maptile.tiles {
		for j := range maptile.tiles[i] {
			fmt.Print(maptile.tiles[i][j].value)
		}
		fmt.Println()
	}

}
