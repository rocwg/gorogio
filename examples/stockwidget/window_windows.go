//go:build windows

package main

import (
	"sync"
	"syscall"
	"unsafe"

	"gioui.org/app"
)

const (
	spiGetWorkArea       = 0x0030
	swpNoSize            = 0x0001
	swpNoZOrder          = 0x0004
	swpNoActivate        = 0x0010
	windowCornerRadiusDp = 10
	standardScreenDPI    = 96
)

var (
	user32 = syscall.NewLazyDLL("user32.dll")
	gdi32  = syscall.NewLazyDLL("gdi32.dll")

	procGetWindowRect        = user32.NewProc("GetWindowRect")
	procSetWindowPos         = user32.NewProc("SetWindowPos")
	procSystemParametersInfo = user32.NewProc("SystemParametersInfoW")
	procGetDpiForWindow      = user32.NewProc("GetDpiForWindow")
	procSetWindowRgn         = user32.NewProc("SetWindowRgn")
	procCreateRoundRectRgn   = gdi32.NewProc("CreateRoundRectRgn")
	procDeleteObject         = gdi32.NewProc("DeleteObject")

	platformWindowOnce sync.Once
)

type winRect struct {
	Left, Top, Right, Bottom int32
}

// applyPlatformWindow 必须在后台 goroutine 调用：SetWindowPos/SetWindowRgn
// 触发的 WM_WINDOWPOSCHANGED 会等待 Gio 当前帧完成，同步调用会与事件循环死锁。
func applyPlatformWindow(ev app.ViewEvent) {
	winEvent, ok := ev.(app.Win32ViewEvent)
	if !ok || winEvent.HWND == 0 {
		return
	}
	platformWindowOnce.Do(func() {
		hwnd := syscall.Handle(winEvent.HWND)
		placeBottomRight(hwnd)
		applyRoundedRegion(hwnd)
	})
}

func placeBottomRight(hwnd syscall.Handle) {
	var work winRect
	ret, _, _ := procSystemParametersInfo.Call(
		spiGetWorkArea,
		0,
		uintptr(unsafe.Pointer(&work)),
		0,
	)
	if ret == 0 {
		return
	}

	rect, ok := windowRect(hwnd)
	if !ok {
		return
	}
	width := rect.Right - rect.Left
	height := rect.Bottom - rect.Top
	if width <= 0 || height <= 0 {
		return
	}

	x := work.Right - width
	y := work.Bottom - height
	procSetWindowPos.Call(
		uintptr(hwnd),
		0,
		uintptr(x),
		uintptr(y),
		0,
		0,
		swpNoSize|swpNoZOrder|swpNoActivate,
	)
}

func applyRoundedRegion(hwnd syscall.Handle) {
	rect, ok := windowRect(hwnd)
	if !ok {
		return
	}
	width := rect.Right - rect.Left
	height := rect.Bottom - rect.Top
	if width <= 0 || height <= 0 {
		return
	}

	radius := windowCornerRadiusPx(hwnd)
	rgn, _, _ := procCreateRoundRectRgn.Call(
		0,
		0,
		uintptr(width+1),
		uintptr(height+1),
		uintptr(radius*2),
		uintptr(radius*2),
	)
	if rgn == 0 {
		return
	}

	ret, _, _ := procSetWindowRgn.Call(uintptr(hwnd), rgn, 1)
	if ret == 0 {
		procDeleteObject.Call(rgn)
	}
}

func windowCornerRadiusPx(hwnd syscall.Handle) int32 {
	dpi := uint32(standardScreenDPI)
	if ret, _, _ := procGetDpiForWindow.Call(uintptr(hwnd)); ret != 0 {
		dpi = uint32(ret)
	}
	radius := (windowCornerRadiusDp*int(dpi) + standardScreenDPI/2) / standardScreenDPI
	if radius < 1 {
		radius = 1
	}
	return int32(radius)
}

func windowRect(hwnd syscall.Handle) (winRect, bool) {
	var rect winRect
	ret, _, _ := procGetWindowRect.Call(uintptr(hwnd), uintptr(unsafe.Pointer(&rect)))
	return rect, ret != 0
}
