// 包 view 使用 MyGo 原生 UI 绘制五子棋棋盘。
package view

import (
	"math"

	"github.com/egoist/mygo/ui"
	"github.com/kubendorphin/mygo-gomoku/game"
)

// App 是窗口根视图：暖色背景，棋盘居中。
func App(c *ui.Context, b *game.Board) {
	ui.Column(c).Fill().Center().Padding(boardMargin).
		Background(windowBG).Children(func() {
		Board(c, b)
	})
}

// Board 构建一个正方形棋盘，尽量占满窗口。
func Board(c *ui.Context, b *game.Board) {
	w, h := c.Size()
	side := min(w, h) - 2*boardMargin

	box := ui.Box(c).Size(side, side).Radius(12).
		Gradient(woodLight, woodDeep, 135).
		Shadow(0, 12, 32, 0, ui.RGBA(0, 0, 0, 0.18))
	box.Draw(func(p *ui.Painter, r ui.Rect) {
		drawGrid(p, r)
		drawStars(p, r)
	})
}

// geometry 返回网格原点和相邻网格线的间距。
func geometry(r ui.Rect) (x0, y0, cell float32) {
	side := min(r.W, r.H)
	pad := side * boardPad
	return r.X + pad, r.Y + pad, (side - 2*pad) / (game.Size - 1)
}

// drawGrid 画 15 条横线和 15 条竖线。
func drawGrid(p *ui.Painter, r ui.Rect) {
	x0, y0, cell := geometry(r)
	end := float32(game.Size-1) * cell
	for i := 0; i < game.Size; i++ {
		at := float32(i) * cell
		vLine(p, x0+at, y0, y0+end)
		hLine(p, y0+at, x0, x0+end)
	}
}

// physWidth 返回 1 DIP 对应的整物理像素宽度：
// 100% 缩放 → 1，125% → 1，150% → 2，200% → 2。
func physWidth(scale float32) float32 {
	return max(float32(math.Round(float64(scale))), 1)
}

// pixelCenter 把 DIP 坐标吸附到它所在物理像素的中心，值仍以 DIP 表示。
func pixelCenter(v float32, scale float32) float32 {
	return (float32(math.Floor(float64(v*scale))) + 0.5) / scale
}

// vLine 画一条竖线，宽度和位置都对齐到整物理像素。
// 不用 p.Line：它会把两条边分别取整，1 DIP 在 125% 下会时而 1px、时而 2px。
func vLine(p *ui.Painter, x, y0, y1 float32) {
	s := p.Scale()
	dev := physWidth(s)
	cx := pixelCenter(x, s)
	p.Fill(ui.Rect{X: cx - dev/(2*s), Y: y0, W: dev / s, H: y1 - y0}, gridColor, 0)
}

// hLine 画一条横线，宽度和位置都对齐到整物理像素。
func hLine(p *ui.Painter, y, x0, x1 float32) {
	s := p.Scale()
	dev := physWidth(s)
	cy := pixelCenter(y, s)
	p.Fill(ui.Rect{X: x0, Y: cy - dev/(2*s), W: x1 - x0, H: dev / s}, gridColor, 0)
}

// drawStars 在五个星位处画实心圆点。
func drawStars(p *ui.Painter, r ui.Rect) {
	x0, y0, cell := geometry(r)
	radius := max(cell*0.09, 2.5)
	for _, s := range game.StarPoints {
		cx := x0 + float32(s.Col)*cell
		cy := y0 + float32(s.Row)*cell
		p.Fill(ui.Rect{X: cx - radius, Y: cy - radius, W: 2 * radius, H: 2 * radius},
			starColor, radius)
	}
}
