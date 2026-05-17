package generator

import "math/rand"

// DFS は深さ優先探索（再帰的バックトラック）方式で迷路を生成する
// スタックで掘り進み、行き詰まったらバックトラックする
// 長くうねる通路が特徴的な迷路を生成する
type DFS struct{}

func (d *DFS) Generate(w, h int) [][]byte {
	m := initGrid(w, h)

	start := Pos{X: rand.Intn(w), Y: rand.Intn(h)}
	m[start.Y][start.X] = 1
	stack := []Pos{start}

	for len(stack) > 0 {
		curr := stack[len(stack)-1]

		// 掘り進める候補: 壁かつ通路隣接数 == 1 (現在地のみ) → ループ防止
		var carvable []Pos
		for _, n := range wallNeighbors(m, curr) {
			if roadNeighborCount(m, n) == 1 {
				carvable = append(carvable, n)
			}
		}

		if len(carvable) == 0 {
			stack = stack[:len(stack)-1] // バックトラック
			continue
		}

		next := carvable[rand.Intn(len(carvable))]
		m[next.Y][next.X] = 1
		stack = append(stack, next)
	}

	setStartGoal(m)
	return m
}
