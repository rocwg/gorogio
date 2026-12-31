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
			app.Title("Gio: Life - Conway's Game of Life"),
		)
		err := runWindow(w)
		if err != nil {
			log.Fatal(err)
		}
		os.Exit(0)
	}()
	app.Main()
}

func runWindow(
	w *app.Window,
) error {
	screen := NewLifeScene()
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
