// 包 game 保存五子棋对局状态，与界面无关。
package game

// Size 是棋盘的路数：15×15 个交叉点。
const Size = 15

// Stone 表示交叉点上的棋子。
type Stone uint8

const (
	Empty Stone = iota
	Black
	White
)

// Point 是一个交叉点；Col 从左边数，Row 从上边数，都从 0 开始。
type Point struct{ Col, Row int }

// Board 是 15×15 的五子棋棋盘，零值即空棋盘。
type Board struct {
	cells [Size][Size]Stone
}

// NewBoard 返回一个空棋盘。
func NewBoard() *Board { return &Board{} }

// At 返回 (col, row) 处的棋子。
func (b *Board) At(col, row int) Stone {
	if !InBounds(col, row) {
		panic("game: 交叉点超出棋盘范围")
	}
	return b.cells[row][col]
}

// InBounds 报告 (col, row) 是否在棋盘内。
func InBounds(col, row int) bool {
	return col >= 0 && col < Size && row >= 0 && row < Size
}

// StarPoints 是 15×15 五子棋的五个星位：四个 4-4 点和天元。
var StarPoints = [...]Point{
	{3, 3}, {11, 3}, {7, 7}, {3, 11}, {11, 11},
}
