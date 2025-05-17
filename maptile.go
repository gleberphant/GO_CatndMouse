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
	tiles                      [][]tile
	numCols, numRows, tileSize int
	sizeX, sizeY               float32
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

	sizeTile, numRows, numCols := 32, len(values), len(values[0])

	temp := make([][]tile, numRows)

	for r := range temp {

		temp[r] = make([]tile, numCols)
		for c := range temp[r] {
			value, _ := strconv.Atoi(values[r][c])
			temp[r][c] = tile{
				position: rl.Vector2{
					X: float32(c * sizeTile),
					Y: float32(r * sizeTile),
				},
				size:  sizeTile,
				color: rl.LightGray,
				value: int8(value),
			}
		}
	}

	m.numCols, m.numRows, m.tileSize = numCols, numRows, sizeTile
	m.sizeX, m.sizeY = float32(m.numCols*sizeTile), float32(m.numRows*sizeTile)
	m.tiles = temp

}

func (m *MapTile) CheckCollision(box rl.Rectangle) int8 {
	targetX := int(box.X / float32(m.tileSize))
	targetY := int(box.Y / float32(m.tileSize))

	if targetX < 0 ||
		targetX > m.numCols-1 ||
		targetY < 0 ||
		targetY > m.numRows-1 {

		return 1
	}

	return m.tiles[targetY][targetX].value
}

func (m *MapTile) Draw() {

	var tileSprite rl.Color = rl.Black

	for i := range m.tiles {
		for j := range m.tiles[i] {

			switch m.tiles[i][j].value {
			case 0:
				tileSprite = rl.DarkGreen
			case 1:
				tileSprite = rl.DarkBrown
			case 2:
				tileSprite = rl.Blue
			default:
				tileSprite = m.tiles[i][j].color
			}

			rl.DrawRectangle(
				int32(m.tiles[i][j].position.X),
				int32(m.tiles[i][j].position.Y),
				int32(m.tiles[i][j].size),
				int32(m.tiles[i][j].size),
				tileSprite,
			)
		}
	}

}
