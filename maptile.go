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
				solid: false}

			if value == 1 {
				temp[r][c].solid = true
			}

		}
	}

	m.numCols, m.numRows, m.tileSize = numCols, numRows, sizeTile
	m.sizeX, m.sizeY = float32(m.numCols*sizeTile), float32(m.numRows*sizeTile)
	m.tiles = temp

}

func (m *MapTile) openFileMap(mapName string) [][]string {
	file, err := os.Open("maps/" + mapName + ".map")
	if err != nil {
		fmt.Println("Error:", err)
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

func (m *MapTile) CheckCollision(box rl.Rectangle) int8 {
	col := int(box.X / float32(m.tileSize))
	row := int(box.Y / float32(m.tileSize))

	if col < 0 || col >= m.numCols-1 || row < 0 || row >= m.numRows-1 {
		return 1
	}

	return m.tiles[row][col].value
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
