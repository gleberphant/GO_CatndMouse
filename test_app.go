package main

import "fmt"

type TestApp struct {
}

func (t *TestApp) TestMaptile() {

	fmt.Println("- loading MapTile")
	var maptile MapTile
	maptile.Load("map01.map")

}
