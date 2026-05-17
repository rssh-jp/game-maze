package generator

import "math/rand"

// Generator は迷路生成アルゴリズムのインターフェース
type Generator interface {
	Generate(w, h int) [][]byte
}

// New は指定したアルゴリズム名に対応する Generator を返す
// 不明な名前の場合は randomwalk を返す
func New(name string) Generator {
	switch name {
	case "dfs":
		return &DFS{}
	case "prim":
		return &Prim{}
	case "division":
		return &Division{}
	default: // "randomwalk"
		return &RandomWalk{}
	}
}

// Pos は迷路上の座標
type Pos struct {
	X, Y int
}

func initGrid(w, h int) [][]byte {
	m := make([][]byte, h)
	for i := range m {
		m[i] = make([]byte, w)
	}
	return m
}

// allNeighbors は p に隣接するセル（上下左右）を返す
func allNeighbors(m [][]byte, p Pos) []Pos {
	w := len(m[0])
	h := len(m)
	dirs := [4]Pos{{X: -1}, {X: 1}, {Y: -1}, {Y: 1}}
	result := make([]Pos, 0, 4)
	for _, d := range dirs {
		nx, ny := p.X+d.X, p.Y+d.Y
		if nx >= 0 && nx < w && ny >= 0 && ny < h {
			result = append(result, Pos{nx, ny})
		}
	}
	return result
}

// roadNeighborCount は p の隣接セルのうち通路(1)の数を返す
func roadNeighborCount(m [][]byte, p Pos) int {
	count := 0
	for _, n := range allNeighbors(m, p) {
		if m[n.Y][n.X] == 1 {
			count++
		}
	}
	return count
}

// wallNeighbors は p に隣接する壁(0)セルを返す
func wallNeighbors(m [][]byte, p Pos) []Pos {
	result := make([]Pos, 0, 4)
	for _, n := range allNeighbors(m, p) {
		if m[n.Y][n.X] == 0 {
			result = append(result, n)
		}
	}
	return result
}

// roadCells は m 上の全通路(1)セルを返す
func roadCells(m [][]byte) []Pos {
	result := make([]Pos, 0)
	for y := range m {
		for x := range m[y] {
			if m[y][x] == 1 {
				result = append(result, Pos{x, y})
			}
		}
	}
	return result
}

// ensureConnected は最大連結成分の通路のみを残し、孤立した通路セルを壁に変換する
func ensureConnected(m [][]byte) {
	// 通路セルを1つ見つけて BFS の起点にする
	var start *Pos
	for y := range m {
		for x := range m[y] {
			if m[y][x] == 1 {
				p := Pos{x, y}
				start = &p
				break
			}
		}
		if start != nil {
			break
		}
	}
	if start == nil {
		return
	}

	// BFS で起点から到達できる通路セルをすべて記録する
	reachable := make(map[Pos]bool)
	queue := []Pos{*start}
	reachable[*start] = true
	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]
		for _, n := range allNeighbors(m, curr) {
			if m[n.Y][n.X] == 1 && !reachable[n] {
				reachable[n] = true
				queue = append(queue, n)
			}
		}
	}

	// 到達できなかった通路セルを壁に変換する
	for y := range m {
		for x := range m[y] {
			if m[y][x] == 1 && !reachable[Pos{x, y}] {
				m[y][x] = 0
			}
		}
	}
}

// setStartGoal は通路のうち2つをランダムに選びスタート(2)・ゴール(3)に設定する
func setStartGoal(m [][]byte) {
	ensureConnected(m)
	roads := roadCells(m)
	if len(roads) < 2 {
		return
	}
	si := rand.Intn(len(roads))
	m[roads[si].Y][roads[si].X] = 2
	gi := rand.Intn(len(roads) - 1)
	if gi >= si {
		gi++
	}
	m[roads[gi].Y][roads[gi].X] = 3
}
