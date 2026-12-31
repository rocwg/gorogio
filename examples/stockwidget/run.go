package main

import (
	"image"

	"gioui.org/app"
	"gioui.org/op"
)

func run(w *app.Window, platform windowPlatform, symbols []string) error {
	widget := newStockWidget(w, symbols)
	defer widget.close()
	var ops op.Ops
	var lastSize image.Point
	for {
		switch e := w.Event().(type) {
		case app.DestroyEvent:
			platform.Close()
			return e.Err
		case app.ViewEvent:
			if e.Valid() {
				platform.Attach(e, w)
			}
		case app.ConfigEvent:
			if e.Config.Size != lastSize {
				lastSize = e.Config.Size
				platform.ShapeChanged()
			}
		case app.FrameEvent:
			if e.Size != lastSize {
				lastSize = e.Size
				platform.ShapeChanged()
			}
			now := e.Now
			widget.update(now)
			gtx := app.NewContext(&ops, e)
			widget.draw(gtx, now)
			e.Frame(gtx.Ops)
		}
	}
}
