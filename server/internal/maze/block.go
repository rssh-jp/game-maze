package maze

const (
	BlockWall = iota + 1
	BlockRoad
	BlockStart
	BlockGoal
)

type Block byte

func NewBlock(typ byte) Block {
	switch typ {
	case BlockWall:
		return BlockWall
	case BlockRoad:
		return BlockRoad
	case BlockStart:
		return BlockStart
	case BlockGoal:
		return BlockGoal
	default:
		return BlockWall
	}
}
