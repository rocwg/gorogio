//go:build !windows

package main

import "gioui.org/app"

func applyPlatformWindow(app.ViewEvent, *app.Window) {}

func refreshRoundedRegion() {}
