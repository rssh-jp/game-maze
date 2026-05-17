package generator

import "math/rand"

// Division は矩形領域を再帰的にランダム分割し、
// すべての葉ノード（最終部屋）をクラスカル法のスパニングツリーで接続することで迷路を生成する
// 各ブロックをさらに再帰分割するかどうかはランダムに決定する
type Division struct{}

const divMinRoom = 3     // 部屋の最小内部セル数
const divStopStep = 0.85 // 深度ごとに加算する停止確率（depth=0:0%, 1:25%, 2:50%, 3:75%, 4+:100%）

// randomDividers は [start, end] の内部空間をランダムな部屋サイズ（minRoom〜maxRoom）で分割し、
// 仕切り壁の座標スライスを返す
func randomDividers(start, end, minRoom, maxRoom int) []int {
	var walls []int
	cur := start
	for {
		remaining := end - cur + 1
		// 残り空間をこの部屋 + 壁 + 次の部屋(minRoom) に分けられなければ終了
		maxCur := remaining - 1 - minRoom
		if maxCur < minRoom {
			break
		}
		if maxCur > maxRoom {
			maxCur = maxRoom
		}
		roomSize := minRoom + rand.Intn(maxCur-minRoom+1)
		wallPos := cur + roomSize
		walls = append(walls, wallPos)
		cur = wallPos + 1
	}
	return walls
}

// divRegion は境界壁セル（x0,y0,x1,y1）を含む矩形領域を表す
// 内部（通路候補）は [x0+1..x1-1] × [y0+1..y1-1]
type divRegion struct {
	x0, y0, x1, y1 int
}

func (d *Division) Generate(w, h int) [][]byte {
	m := initGrid(w, h)

	// 迷路全体を再帰分割し、葉ノードのリストを得る（depth=0 から開始）
	leafs := divSubdivide(m, divRegion{0, 0, w - 1, h - 1}, 0)

	// 葉ノード間の隣接関係をクラスカル法で接続
	divConnect(m, leafs)

	setStartGoal(m)
	return m
}

// divSubdivide は領域 r を再帰的に分割し、葉ノードのリストを返す
// depth が増えるほど停止確率が上がり、3〜4 回目で止まりやすくなる
func divSubdivide(m [][]byte, r divRegion, depth int) []divRegion {
	innerW := r.x1 - r.x0 - 1
	innerH := r.y1 - r.y0 - 1

	canH := innerH >= 2*divMinRoom+1 // y 方向に分割可能
	canV := innerW >= 2*divMinRoom+1 // x 方向に分割可能

	// 停止確率: depth × divStopStep（深くなるほど増加、上限 1.0）
	stopProb := min(1.0, float64(depth)*divStopStep)

	// 分割不可またはランダム停止 → この領域を葉ノード（通路）にする
	if (!canH && !canV) || rand.Float64() < stopProb {
		for y := r.y0 + 1; y <= r.y1-1; y++ {
			for x := r.x0 + 1; x <= r.x1-1; x++ {
				m[y][x] = 1
			}
		}
		return []divRegion{r}
	}

	// y 方向の仕切り壁座標を生成
	var yBounds []int
	if canH {
		yWalls := randomDividers(r.y0+1, r.y1-1, divMinRoom, innerH)
		yBounds = append([]int{r.y0}, append(yWalls, r.y1)...)
	} else {
		yBounds = []int{r.y0, r.y1}
	}

	var allLeafs []divRegion
	for ry := 0; ry < len(yBounds)-1; ry++ {
		// x 方向の仕切り壁座標を行ごとに独立生成
		var xBounds []int
		if canV {
			xWalls := randomDividers(r.x0+1, r.x1-1, divMinRoom, innerW)
			xBounds = append([]int{r.x0}, append(xWalls, r.x1)...)
		} else {
			xBounds = []int{r.x0, r.x1}
		}

		for rx := 0; rx < len(xBounds)-1; rx++ {
			sub := divRegion{xBounds[rx], yBounds[ry], xBounds[rx+1], yBounds[ry+1]}
			allLeafs = append(allLeafs, divSubdivide(m, sub, depth+1)...)
		}
	}

	return allLeafs
}

// divConnect はすべての葉ノードの隣接ペアをクラスカル法のスパニングツリーで接続する
func divConnect(m [][]byte, rooms []divRegion) {
	type edge struct {
		r1, r2         int
		wallX, wallY   int
		gapMin, gapMax int
		isVert         bool
	}

	var edges []edge
	add := func(i, j, wX, wY, gMin, gMax int, iv bool) {
		if gMin <= gMax {
			edges = append(edges, edge{i, j, wX, wY, gMin, gMax, iv})
		}
	}

	for i := 0; i < len(rooms); i++ {
		for j := i + 1; j < len(rooms); j++ {
			a, b := rooms[i], rooms[j]
			// a の右に b（縦壁）
			if a.x1 == b.x0 {
				add(i, j, a.x1, 0, max(a.y0+1, b.y0+1), min(a.y1-1, b.y1-1), true)
			}
			// b の右に a（縦壁）
			if b.x1 == a.x0 {
				add(i, j, b.x1, 0, max(a.y0+1, b.y0+1), min(a.y1-1, b.y1-1), true)
			}
			// a の下に b（横壁）
			if a.y1 == b.y0 {
				add(i, j, 0, a.y1, max(a.x0+1, b.x0+1), min(a.x1-1, b.x1-1), false)
			}
			// b の下に a（横壁）
			if b.y1 == a.y0 {
				add(i, j, 0, b.y1, max(a.x0+1, b.x0+1), min(a.x1-1, b.x1-1), false)
			}
		}
	}

	rand.Shuffle(len(edges), func(i, j int) { edges[i], edges[j] = edges[j], edges[i] })

	// Union-Find
	parent := make([]int, len(rooms))
	for i := range parent {
		parent[i] = i
	}
	var find func(int) int
	find = func(x int) int {
		if parent[x] != x {
			parent[x] = find(parent[x])
		}
		return parent[x]
	}

	for _, e := range edges {
		pa, pb := find(e.r1), find(e.r2)
		if pa == pb {
			continue
		}
		parent[pa] = pb
		gapPos := e.gapMin + rand.Intn(e.gapMax-e.gapMin+1)
		if e.isVert {
			m[gapPos][e.wallX] = 1
		} else {
			m[e.wallY][gapPos] = 1
		}
	}
}
