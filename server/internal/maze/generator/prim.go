package generator

import "math/rand"

// Prim はプリム法で迷路を生成する
// フロンティア（通路と隣接する壁セット）からランダムに選択して掘り進む
// 短い行き止まりが多く、樹状構造の迷路を生成する
type Prim struct{}

func (p *Prim) Generate(w, h int) [][]byte {
	m := initGrid(w, h)

	start := Pos{X: rand.Intn(w), Y: rand.Intn(h)}
	m[start.Y][start.X] = 1

	frontier := wallNeighbors(m, start)

	for len(frontier) > 0 {
		idx := rand.Intn(len(frontier))
		cell := frontier[idx]
		frontier = append(frontier[:idx], frontier[idx+1:]...)

		// 既に通路になっている場合はスキップ
		if m[cell.Y][cell.X] != 0 {
			continue
		}
		// 通路隣接数 == 1 のセルのみ掘る → ループ防止
		if roadNeighborCount(m, cell) != 1 {
			continue
		}

		m[cell.Y][cell.X] = 1
		frontier = append(frontier, wallNeighbors(m, cell)...)
	}

	setStartGoal(m)
	return m
}
