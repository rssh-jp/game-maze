package maze

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"strings"

	"github.com/rssh-jp/game-maze/server/internal/maze/generator"
)

type Maze struct {
	w     int
	h     int
	block [][]Block
}

func New(w, h int, algo string) *Maze {
	gen := generator.New(algo)
	raw := gen.Generate(w, h)

	block := make([][]Block, h)
	for y := range raw {
		block[y] = make([]Block, w)
		for x, v := range raw[y] {
			block[y][x] = fromRaw(v)
		}
	}

	return &Maze{
		w:     w,
		h:     h,
		block: block,
	}
}

// fromRaw はジェネレータの出力値 (0=壁, 1=通路, 2=スタート, 3=ゴール) を Block に変換する
func fromRaw(v byte) Block {
	switch v {
	case 1:
		return BlockRoad
	case 2:
		return BlockStart
	case 3:
		return BlockGoal
	default:
		return BlockWall
	}
}

// cellSize は PNG 出力時の 1 セルあたりのピクセル数
const cellSize = 16

// SavePNG は迷路を PNG 画像ファイルとして保存する
func (m *Maze) SavePNG(path string) error {
	width := m.w * cellSize
	height := m.h * cellSize
	img := image.NewRGBA(image.Rect(0, 0, width, height))

	wall := color.RGBA{R: 30, G: 30, B: 30, A: 255}
	road := color.RGBA{R: 240, G: 235, B: 220, A: 255}
	start := color.RGBA{R: 60, G: 180, B: 75, A: 255}
	goal := color.RGBA{R: 220, G: 50, B: 50, A: 255}

	for cy := 0; cy < m.h; cy++ {
		for cx := 0; cx < m.w; cx++ {
			var c color.RGBA
			switch m.block[cy][cx] {
			case BlockWall:
				c = wall
			case BlockRoad:
				c = road
			case BlockStart:
				c = start
			case BlockGoal:
				c = goal
			}
			for py := cy * cellSize; py < (cy+1)*cellSize; py++ {
				for px := cx * cellSize; px < (cx+1)*cellSize; px++ {
					img.SetRGBA(px, py, c)
				}
			}
		}
	}

	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func (m *Maze) Print() {
	sep := strings.Repeat("██", m.w)
	fmt.Println(sep)
	for _, row := range m.block {
		for _, cell := range row {
			var str string
			switch cell {
			case BlockWall:
				str = "██"
			case BlockRoad:
				str = "  "
			case BlockStart:
				str = "ス"
			case BlockGoal:
				str = "ゴ"
			}
			fmt.Printf("%s", str)
		}
		fmt.Println()
	}
	fmt.Println(sep)
}
