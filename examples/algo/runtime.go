package main

import (
	"log"
	"os"

	"gioui.org/app"
	"gioui.org/op"

	"github.com/rocwg/gorogio/application"
)

func Run() {
	go func() {
		w := new(app.Window)
		w.Option(
			app.Title("Gio: Algo - Sorting Visualizer"),
		)
		err := runWindow(w)
		if err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

// Frame
//
//	↓
//
// Update()
//
//	↓
//
// Draw()
//
//	↓
//
// Present
func runWindow(
	w *app.Window,
) error {
	screen := NewAlgoScene()
	gorogioApp := application.New(screen)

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
