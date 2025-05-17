package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	rl "github.com/gen2brain/raylib-go/raylib"
)

type MapTile struct {
	tiles                          [][]tile
	numTilesX, numTilesY, tileSize int
}

func (m *MapTile) openFileMap(filepath string) [][]string {
	file, err := os.Open(filepath)
	if err != nil {
		fmt.Println("Erro ao abrir o arquivo:", err)
		return nil
	}
	defer file.Close()

	fileReader := bufio.NewReader(file)

	var values [][]string
	for {

		bytes, err := fileReader.ReadString('\n')

		if err != nil && err != io.EOF {
			fmt.Println("Erro na leitura do arquivo: ", err.Error())
			break
		}

		array := strings.Split(strings.TrimSpace(string(bytes)), ",")

		values = append(values, array)

		if err == io.EOF {
			break
		}

	}
	return values
}

func (m *MapTile) Load(filepath string) {

	values := m.openFileMap(filepath)

	sizeTile, sizeY, sizeX := 32, len(values), len(values[0])

	temp := make([][]tile, sizeY)

	for i := range temp {

		temp[i] = make([]tile, sizeX)
		for j := range temp[i] {
			value, _ := strconv.Atoi(values[i][j])
			temp[i][j] = tile{
				position: rl.Vector2{
					X: float32(j * sizeTile),
					Y: float32(i * sizeTile),
				},
				size:  sizeTile,
				color: rl.LightGray,
				value: int8(value),
			}
		}
	}

	m.numTilesX, m.numTilesY, m.tileSize = sizeX, sizeY, sizeTile
	m.tiles = temp

}

func (m *MapTile) Draw() {

	var tileSprite rl.Color = rl.Black

	for i := range m.tiles {
		for j := range m.tiles[i] {

			switch m.tiles[i][j].value {
			case 0:
				tileSprite = rl.Green
			case 1:
				tileSprite = rl.Red
			case 2:
				tileSprite = rl.Blue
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
