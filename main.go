package main

import (
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/kubendorphin/mygo-gomoku/game"
	"github.com/kubendorphin/mygo-gomoku/view"
)

// app 保存「跨帧存活」的界面状态。
type app struct {
	board *game.Board
}

// MyGo 会在主线程反复调用它：输入之后、窗口更新之后、动画进行中。
func (a *app) view(c *ui.Context) {
	view.App(c, a.board)
}

// view 把 app 的状态构建成一帧界面。

func main() {
	a := &app{board: game.NewBoard()}

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:     "楸枰五子棋",
			Width:     720,
			Height:    800,
			MinWidth:  560,
			MinHeight: 640,
			Content:   ui.View(a.view),
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
