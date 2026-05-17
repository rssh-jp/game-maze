package generator

import "math/rand"

// RandomWalk はランダムウォーク方式で迷路を生成する
// 隣接する通路が2つ以上になるセルへの展開を抑制してループを防ぐ
type RandomWalk struct{}

func (r *RandomWalk) Generate(w, h int) [][]byte {
	m := initGrid(w, h)

	p := Pos{X: rand.Intn(w), Y: rand.Intn(h)}
	m[p.Y][p.X] = 1

	restarts := 1000
	for {
		var candidates []Pos
		for _, n := range wallNeighbors(m, p) {
			if roadNeighborCount(m, n) < 2 {
				candidates = append(candidates, n)
			}
		}

		if len(candidates) > 0 {
			p = candidates[rand.Intn(len(candidates))]
			m[p.Y][p.X] = 1
			continue
		}

		if restarts == 0 {
			break
		}
		roads := roadCells(m)
		if len(roads) == 0 {
			break
		}
		p = roads[rand.Intn(len(roads))]
		restarts--
	}

	setStartGoal(m)
	return m
}
