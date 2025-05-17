package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type MapTile struct {
	tiles                  [][]tile
	sizeX, sizeY, sizeTile int
}

func (m *MapTile) Load(filepath string) {

	file, _ := os.Open(filepath)
	defer file.Close()

	fileReader := bufio.NewReader(file)
	var err error = nil

	for err != io.EOF {

		bytes, err := fileReader.ReadString('\n')

		if err != nil && err != io.EOF {
			fmt.Println("Erro na leitura do arquivo: ", err.Error())
			break
		}

		line := strings.TrimSpace(string(bytes))
		cols := strings.Split(line, ",")

		for i := range cols {
			fmt.Print(cols[i], " ")
		}
		fmt.Println("")

	}

}

func (m *MapTile) LoadEmpty(sizeX int, sizeY int, sizeTile int) {

	temp := make([][]tile, sizeX)

	for i := range temp {
		temp[i] = make([]tile, sizeY)
		for j := range temp[i] {
			temp[i][j] = tile{
				position: rl.Vector2{
					X: float32(i * sizeTile),
					Y: float32(j * sizeTile),
				},
				size:    sizeTile,
				color:   rl.Blue,
				visible: true,
				value:   0,
			}

		}
	}

	m.sizeX, m.sizeY, m.sizeTile = sizeX, sizeY, sizeTile
	m.tiles = temp

}

func (m *MapTile) Draw() {

	var tileSprite rl.Color

	for i := range m.tiles {
		for j := range m.tiles[i] {

			switch m.tiles[i][j].value {
			case 0:
				tileSprite = rl.Blue
			case 1:
				tileSprite = rl.Red
			default:
				tileSprite = m.tiles[i][j].color
			}

			rl.DrawRectangleLines(
				int32(m.tiles[i][j].position.X),
				int32(m.tiles[i][j].position.Y),
				int32(m.tiles[i][j].size),
				int32(m.tiles[i][j].size),
				tileSprite,
			)
		}
	}

}
