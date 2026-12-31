package application

import (
	"log"
	"os"

	"gioui.org/app"
	"gioui.org/op"
)

// Run 创建 Gio 窗口并运行场景主循环。
func Run(title string, scene Scene) {
	go func() {
		w := new(app.Window)
		w.Option(app.Title(title))
		if err := runWindow(w, scene); err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func runWindow(w *app.Window, scene Scene) error {
	gorogioApp := New(scene)
	var ops op.Ops

	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			return e.Err
		case app.FrameEvent:
			gtx := app.NewContext(&ops, e)
			gorogioApp.Update(gtx)
			gorogioApp.Draw(gtx)
			e.Frame(gtx.Ops)
		}
	}
}
