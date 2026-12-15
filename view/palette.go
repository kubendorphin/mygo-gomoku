package view

import "github.com/egoist/mygo/ui"

// 棋盘固定的外观：浅木色盘面、近黑色网格与星位，接近实体棋盘。
var (
	windowBG  = ui.Hex("#EDEAE3")
	woodLight = ui.Hex("#F0D9A0")
	woodDeep  = ui.Hex("#E3B85F")
	gridColor = ui.Hex("#2B2B2B")
	starColor = ui.Hex("#1A1A1A")
)

const (
	// boardMargin 是棋盘到窗口边缘的间距，单位 DIP。
	boardMargin = float32(28)
	// boardPad 是盘面边缘到网格的留白，占边长的比例，约等于一格。
	boardPad = 0.055
)
