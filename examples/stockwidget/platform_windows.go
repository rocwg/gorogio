//go:build windows

package main

import (
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"gioui.org/app"
	"gioui.org/io/system"
)

const (
	spiGetWorkArea          = 0x0030
	swpNoSize               = 0x0001
	swpNoZOrder             = 0x0004
	swpNoActivate           = 0x0010
	monitorDefaultToNearest = 0x0002
	windowCornerRadiusDp    = 10
	standardScreenDPI       = 96

	menuMinimize   = 1
	menuExit       = 2
	mfString       = 0x0000
	tpmRightButton = 0x0002
	tpmReturnCmd   = 0x0100

	gwlpWndProc   = ^uintptr(3)
	wmNCACTIVATE  = 0x0086
	wmNCRButtonUp = 0x00A5
	wmContextMenu = 0x007B
	wmNCDestroy   = 0x0082
)

var (
	user32 = syscall.NewLazyDLL("user32.dll")
	gdi32  = syscall.NewLazyDLL("gdi32.dll")

	procGetWindowRect        = user32.NewProc("GetWindowRect")
	procSetWindowPos         = user32.NewProc("SetWindowPos")
	procSystemParametersInfo = user32.NewProc("SystemParametersInfoW")
	procMonitorFromWindow    = user32.NewProc("MonitorFromWindow")
	procGetMonitorInfoW      = user32.NewProc("GetMonitorInfoW")
	procGetDpiForWindow      = user32.NewProc("GetDpiForWindow")
	procSetWindowRgn         = user32.NewProc("SetWindowRgn")
	procCreatePopupMenu      = user32.NewProc("CreatePopupMenu")
	procAppendMenuW          = user32.NewProc("AppendMenuW")
	procTrackPopupMenu       = user32.NewProc("TrackPopupMenuEx")
	procDestroyMenu          = user32.NewProc("DestroyMenu")
	procGetCursorPos         = user32.NewProc("GetCursorPos")
	procSetForegroundWindow  = user32.NewProc("SetForegroundWindow")
	procPostMessageW         = user32.NewProc("PostMessageW")
	procGetWindowLongPtrW    = user32.NewProc("GetWindowLongPtrW")
	procSetWindowLongPtrW    = user32.NewProc("SetWindowLongPtrW")
	procCallWindowProcW      = user32.NewProc("CallWindowProcW")
	procDefWindowProcW       = user32.NewProc("DefWindowProcW")
	procCreateRoundRectRgn   = gdi32.NewProc("CreateRoundRectRgn")
	procDeleteObject         = gdi32.NewProc("DeleteObject")

	activeWin32Platform atomic.Pointer[windowsPlatform]
	wndProcCallback     = syscall.NewCallback(stockWndProc)
)

type windowsPlatform struct {
	once            sync.Once
	closeOnce       sync.Once
	done            chan struct{}
	regionUpdates   chan struct{}
	menuCommands    chan uintptr
	originalWndProc atomic.Uintptr
}

func newWindowPlatform() windowPlatform {
	return &windowsPlatform{
		done:          make(chan struct{}),
		regionUpdates: make(chan struct{}, 1),
		menuCommands:  make(chan uintptr, 4),
	}
}

func (p *windowsPlatform) Configure(w *app.Window) {
	options := append(commonWindowOptions(), app.Decorated(false), app.TopMost(true))
	w.Option(options...)
}

// Attach 在后台 goroutine 执行窗口定位与初始化：SetWindowPos/SetWindowRgn
// 触发的 WM_WINDOWPOSCHANGED 会等待 Gio 当前帧完成，同步调用会与事件循环死锁。
func (p *windowsPlatform) Attach(ev app.ViewEvent, w *app.Window) {
	winEvent, ok := ev.(app.Win32ViewEvent)
	if !ok || winEvent.HWND == 0 {
		return
	}
	p.once.Do(func() {
		hwnd := syscall.Handle(winEvent.HWND)
		go func() {
			placeBottomRight(hwnd)
			activeWin32Platform.Store(p)
			installWindowProc(hwnd, p)
			go p.regionWorker(hwnd)
			go p.menuWorker(w)
			p.ShapeChanged()
		}()
	})
}

type winRect struct {
	Left, Top, Right, Bottom int32
}

type winPoint struct {
	X, Y int32
}

type monitorInfo struct {
	Size    uint32
	Monitor winRect
	Work    winRect
	Flags   uint32
}

// installWindowProc 只拦截非客户区右键消息：整窗 ActionMove 让右键走标题栏
// 消息而非 Gio 指针事件，其余消息全部转发给 Gio 原窗口过程。
func installWindowProc(hwnd syscall.Handle, p *windowsPlatform) {
	orig, _, _ := procGetWindowLongPtrW.Call(uintptr(hwnd), gwlpWndProc)
	if orig == 0 {
		return
	}
	p.originalWndProc.Store(orig)
	procSetWindowLongPtrW.Call(uintptr(hwnd), gwlpWndProc, wndProcCallback)
}

func stockWndProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	p := activeWin32Platform.Load()
	switch msg {
	case wmNCACTIVATE:
		// Gio 保留 WS_OVERLAPPEDWINDOW 样式并靠 WM_NCCALCSIZE 去掉非客户区，
		// 但 DefWindowProc 会在失活时按该样式重绘原生标题栏；吞掉激活重绘
		// 且不改变激活标志。
		return 1
	case wmNCRButtonUp, wmContextMenu:
		if p != nil {
			if cmd := showContextMenu(syscall.Handle(hwnd)); cmd != 0 {
				select {
				case p.menuCommands <- cmd:
				case <-p.done:
				}
			}
		}
		return 0
	case wmNCDestroy:
		if p != nil {
			if orig := p.originalWndProc.Load(); orig != 0 {
				procSetWindowLongPtrW.Call(hwnd, gwlpWndProc, orig)
			}
		}
	}
	orig := uintptr(0)
	if p != nil {
		orig = p.originalWndProc.Load()
	}
	if orig == 0 {
		ret, _, _ := procDefWindowProcW.Call(hwnd, msg, wParam, lParam)
		return ret
	}
	ret, _, _ := procCallWindowProcW.Call(orig, hwnd, msg, wParam, lParam)
	return ret
}

// menuWorker 不能在窗口线程调用 w.Perform：Perform 会等待窗口循环处理
// 唤醒消息，而窗口线程此时正阻塞在菜单模态循环或窗口过程中。
func (p *windowsPlatform) menuWorker(w *app.Window) {
	for {
		select {
		case <-p.done:
			return
		case cmd := <-p.menuCommands:
			switch cmd {
			case menuMinimize:
				w.Perform(system.ActionMinimize)
			case menuExit:
				w.Perform(system.ActionClose)
			}
		}
	}
}

// ShapeChanged 异步刷新窗口圆角区域：Windows 不会随窗口缩放自动调整
// SetWindowRgn 设置的区域。
func (p *windowsPlatform) ShapeChanged() {
	select {
	case p.regionUpdates <- struct{}{}:
	default:
	}
}

func (p *windowsPlatform) Close() {
	p.closeOnce.Do(func() {
		close(p.done)
		activeWin32Platform.CompareAndSwap(p, nil)
		p.originalWndProc.Store(0)
	})
}

func (p *windowsPlatform) regionWorker(hwnd syscall.Handle) {
	var lastWidth, lastHeight, lastRadius int32
	for {
		select {
		case <-p.done:
			return
		case <-p.regionUpdates:
		}
		rect, ok := windowRect(hwnd)
		if !ok {
			continue
		}
		width := rect.Right - rect.Left
		height := rect.Bottom - rect.Top
		if width <= 0 || height <= 0 {
			continue
		}
		radius := windowCornerRadiusPx(hwnd)
		if width == lastWidth && height == lastHeight && radius == lastRadius {
			continue
		}
		if applyRoundedRegion(hwnd, width, height, radius) {
			lastWidth, lastHeight, lastRadius = width, height, radius
		}
	}
}

func placeBottomRight(hwnd syscall.Handle) {
	work, ok := monitorWorkArea(hwnd)
	if !ok {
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

func monitorWorkArea(hwnd syscall.Handle) (winRect, bool) {
	monitor, _, _ := procMonitorFromWindow.Call(uintptr(hwnd), monitorDefaultToNearest)
	if monitor != 0 {
		var info monitorInfo
		info.Size = uint32(unsafe.Sizeof(info))
		if ret, _, _ := procGetMonitorInfoW.Call(monitor, uintptr(unsafe.Pointer(&info))); ret != 0 {
			return info.Work, true
		}
	}
	var work winRect
	ret, _, _ := procSystemParametersInfo.Call(
		spiGetWorkArea,
		0,
		uintptr(unsafe.Pointer(&work)),
		0,
	)
	return work, ret != 0
}

func applyRoundedRegion(hwnd syscall.Handle, width, height, radius int32) bool {
	rgn, _, _ := procCreateRoundRectRgn.Call(
		0,
		0,
		uintptr(width+1),
		uintptr(height+1),
		uintptr(radius*2),
		uintptr(radius*2),
	)
	if rgn == 0 {
		return false
	}

	ret, _, _ := procSetWindowRgn.Call(uintptr(hwnd), rgn, 1)
	if ret == 0 {
		procDeleteObject.Call(rgn)
		return false
	}
	return true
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

func showContextMenu(hwnd syscall.Handle) uintptr {
	if hwnd == 0 {
		return 0
	}
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return 0
	}
	defer procDestroyMenu.Call(menu)

	minimizeText, _ := syscall.UTF16PtrFromString("最小化")
	exitText, _ := syscall.UTF16PtrFromString("退出")
	procAppendMenuW.Call(menu, mfString, menuMinimize, uintptr(unsafe.Pointer(minimizeText)))
	procAppendMenuW.Call(menu, mfString, menuExit, uintptr(unsafe.Pointer(exitText)))

	var pt winPoint
	if ret, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt))); ret == 0 {
		return 0
	}
	procSetForegroundWindow.Call(uintptr(hwnd))
	cmd, _, _ := procTrackPopupMenu.Call(
		menu,
		tpmRightButton|tpmReturnCmd,
		uintptr(pt.X),
		uintptr(pt.Y),
		uintptr(hwnd),
		0,
	)
	// 菜单关闭后向拥有者投递空消息，确保系统菜单状态正常退出。
	procPostMessageW.Call(uintptr(hwnd), 0, 0, 0)
	return cmd
}
