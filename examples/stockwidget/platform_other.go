//go:build !windows

package main

import "gioui.org/app"

type fallbackPlatform struct{}

func newWindowPlatform() windowPlatform {
	return fallbackPlatform{}
}

func (fallbackPlatform) Configure(w *app.Window) {
	w.Option(commonWindowOptions()...)
}

func (fallbackPlatform) Attach(app.ViewEvent, *app.Window) {}

func (fallbackPlatform) ShapeChanged() {}

func (fallbackPlatform) Close() {}
