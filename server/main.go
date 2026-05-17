package main

import (
	"flag"
	"log"

	"github.com/rssh-jp/game-maze/server/internal/maze"
)

func main() {
	algo := flag.String("algo", "randomwalk", "迷路生成アルゴリズム (randomwalk|dfs|prim|division)")
	out := flag.String("out", "", "PNG 出力ファイルパス（省略時はターミナル表示のみ）")
	width := flag.Int("w", 40, "迷路の横サイズ")
	height := flag.Int("h", 40, "迷路の縦サイズ")
	flag.Parse()

	log.Printf("Algorithm: %s, Size: %dx%d", *algo, *width, *height)
	log.Println("START")
	defer log.Println("END")

	m := maze.New(*width, *height, *algo)
	m.Print()

	if *out != "" {
		if err := m.SavePNG(*out); err != nil {
			log.Fatalf("PNG 出力エラー: %v", err)
		}
		log.Printf("PNG 出力: %s", *out)
	}
}
