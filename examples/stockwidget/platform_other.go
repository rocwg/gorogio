//go:build !windows

package main

import "gioui.org/app"

type noopPlatform struct{}

func newWindowPlatform() windowPlatform {
	return noopPlatform{}
}

func (noopPlatform) Attach(app.ViewEvent, *app.Window) {}

func (noopPlatform) ShapeChanged() {}
