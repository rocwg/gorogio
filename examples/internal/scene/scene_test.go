package scene

import (
	"image"
	"math"
	"slices"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/rocwg/gorogio/canvas"
	"github.com/rocwg/gorogio/component"
	"github.com/rocwg/gorogio/playback"
	"github.com/rocwg/gorogio/style"
)

func testGtx(size image.Point) layout.Context {
	return layout.Context{
		Constraints: layout.Exact(size),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Ops:         new(op.Ops),
	}
}

func almostEqual(got, want float64) bool {
	return math.Abs(got-want) < 1e-3
}

func TestUpdateRunsHooksInOrder(t *testing.T) {
	player := playback.NewPlayer([]int{10, 20, 30}, 400*time.Millisecond)
	bar := component.NewPlaybackBar(player)
	t0 := time.Unix(100, 0)
	player.Toggle(t0)

	var now time.Time
	var applied []int
	var order []string

	Update(
		layout.Context{Now: t0, Ops: new(op.Ops)},
		&now,
		player,
		bar,
		FrameHooks[int]{
			Sync: func() {
				order = append(order, "sync")
			},
			UpdateControls: func(gtx layout.Context) {
				order = append(order, "controls")
			},
			UpdateCanvas: func(gtx layout.Context) {
				order = append(order, "canvas")
			},
			Apply: func(step int) {
				order = append(order, "apply")
				applied = append(applied, step)
			},
			AfterTick: func(at time.Time) bool {
				order = append(order, "after")
				if !at.Equal(t0) {
					t.Fatalf("AfterTick time = %v, want %v", at, t0)
				}
				return false
			},
		},
	)

	if !now.Equal(t0) {
		t.Fatalf("now = %v, want %v", now, t0)
	}
	wantOrder := []string{"sync", "controls", "canvas", "apply", "after", "sync"}
	if !slices.Equal(order, wantOrder) {
		t.Fatalf("hook order = %v, want %v", order, wantOrder)
	}
	if !slices.Equal(applied, []int{10}) {
		t.Fatalf("applied = %v, want [10]", applied)
	}
	if player.Cursor() != 1 || !player.Playing() {
		t.Fatalf("player after frame: cursor=%d playing=%v, want 1 true", player.Cursor(), player.Playing())
	}
	if got := bar.PlayButton().Text(); got != "暂停" {
		t.Fatalf("play button text = %q, want %q", got, "暂停")
	}
	if got := bar.Timeline().Value(); !almostEqual(got, 1) {
		t.Fatalf("timeline = %v, want 1", got)
	}
}

func TestAdvanceAppliesDueStepsInOrder(t *testing.T) {
	const interval = 400 * time.Millisecond
	player := playback.NewPlayer([]int{10, 20, 30, 40}, interval)
	t0 := time.Unix(100, 0)
	player.Toggle(t0)

	var applied []int
	next, wake := Advance(player, t0.Add(2*interval), func(step int) {
		applied = append(applied, step)
	})

	if !slices.Equal(applied, []int{10, 20, 30}) {
		t.Fatalf("applied = %v, want [10 20 30]", applied)
	}
	if player.Cursor() != 3 {
		t.Fatalf("cursor = %d, want 3", player.Cursor())
	}
	if !wake || !next.Equal(t0.Add(3*interval)) {
		t.Fatalf("next/wake = %v/%v, want %v/true", next, wake, t0.Add(3*interval))
	}
}

func TestTransportHelpers(t *testing.T) {
	const interval = 400 * time.Millisecond
	t0 := time.Unix(100, 0)

	t.Run("ManualStep", func(t *testing.T) {
		player := playback.NewPlayer([]int{10, 20}, interval)
		bar := component.NewPlaybackBar(player)
		var applied []int
		ManualStep(player, func(step int) {
			applied = append(applied, step)
		}, bar)
		if !slices.Equal(applied, []int{10}) || player.Cursor() != 1 {
			t.Fatalf("applied=%v cursor=%d, want [10] 1", applied, player.Cursor())
		}
		if got := bar.Timeline().Value(); !almostEqual(got, 1) {
			t.Fatalf("timeline = %v, want 1", got)
		}
	})

	t.Run("Seek", func(t *testing.T) {
		player := playback.NewPlayer([]int{10, 20, 30, 40}, interval)
		bar := component.NewPlaybackBar(player)
		replayed := -1
		Seek(player, 3, func(cursor int) {
			replayed = cursor
		}, bar)
		if replayed != 3 || player.Cursor() != 3 || player.Playing() {
			t.Fatalf("replayed=%d cursor=%d playing=%v, want 3 3 false", replayed, player.Cursor(), player.Playing())
		}
		if got := bar.Timeline().Value(); !almostEqual(got, 3) {
			t.Fatalf("timeline = %v, want 3", got)
		}

		Seek(player, 99, func(cursor int) {
			replayed = cursor
		}, bar)
		if replayed != 4 || player.Cursor() != 4 {
			t.Fatalf("clamped seek: replayed=%d cursor=%d, want 4 4", replayed, player.Cursor())
		}
		if got := bar.Timeline().Value(); !almostEqual(got, 4) {
			t.Fatalf("timeline after clamp = %v, want 4", got)
		}
	})

	t.Run("StepBack", func(t *testing.T) {
		player := playback.NewPlayer([]int{10, 20, 30}, interval)
		bar := component.NewPlaybackBar(player)
		player.Seek(2)
		replayed := -1
		StepBack(player, func(cursor int) {
			replayed = cursor
		}, bar)
		if replayed != 1 || player.Cursor() != 1 {
			t.Fatalf("replayed=%d cursor=%d, want 1 1", replayed, player.Cursor())
		}
		if got := bar.Timeline().Value(); !almostEqual(got, 1) {
			t.Fatalf("timeline = %v, want 1", got)
		}

		player.Seek(0)
		StepBack(player, func(cursor int) {
			replayed = cursor
		}, bar)
		if replayed != 0 || player.Cursor() != 0 {
			t.Fatalf("step back at start: replayed=%d cursor=%d, want 0 0", replayed, player.Cursor())
		}
	})

	t.Run("Reset", func(t *testing.T) {
		player := playback.NewPlayer([]int{10, 20, 30}, interval)
		bar := component.NewPlaybackBar(player)
		player.Toggle(t0)
		player.Tick(t0)
		replayed := -1
		Reset(player, func(cursor int) {
			replayed = cursor
		}, bar)
		if replayed != 0 || player.Cursor() != 0 || player.Playing() || player.Done() {
			t.Fatalf("replayed=%d cursor=%d playing=%v done=%v", replayed, player.Cursor(), player.Playing(), player.Done())
		}
		if got := bar.Timeline().Value(); !almostEqual(got, 0) {
			t.Fatalf("timeline = %v, want 0", got)
		}
		if !bar.PrevButton().Disabled() || !bar.ResetButton().Disabled() {
			t.Fatal("prev/reset should be disabled at initial state")
		}
	})
}

func TestRebuildPlayerPreservesSpeedAndRebindsBar(t *testing.T) {
	const interval = 400 * time.Millisecond
	t0 := time.Unix(100, 0)
	old := playback.NewPlayer([]int{1, 2}, interval)
	old.SetSpeed(t0, 4)
	bar := component.NewPlaybackBar(old)

	next := RebuildPlayer(old, []int{7, 8, 9}, 200*time.Millisecond, t0, bar)
	if next == old {
		t.Fatal("RebuildPlayer should return a new player")
	}
	if next.Speed() != 4 {
		t.Fatalf("speed = %v, want 4", next.Speed())
	}
	if next.Total() != 3 || next.Cursor() != 0 || next.Playing() {
		t.Fatalf("new player total/cursor/playing = %d/%d/%v, want 3/0/false", next.Total(), next.Cursor(), next.Playing())
	}
	if got := bar.SpeedButton().Text(); got != "速度 4x" {
		t.Fatalf("speed button = %q, want %q", got, "速度 4x")
	}

	next.Seek(3)
	bar.Sync()
	if got := bar.Timeline().Value(); !almostEqual(got, 3) {
		t.Fatalf("timeline = %v, want 3 (new player total)", got)
	}
}

func TestSyncChromeAndToggleTheme(t *testing.T) {
	th := style.NewTheme()
	camera := canvas.NewCameraController()
	themeButton := component.NewToolbarButton("")
	zoomButton := component.NewToolbarButton("")

	SyncChrome(th, &camera, themeButton, zoomButton)
	if got := themeButton.Text(); got != "深色" {
		t.Fatalf("theme button = %q, want %q", got, "深色")
	}
	if got := zoomButton.Text(); got != "缩放 100%" {
		t.Fatalf("zoom button = %q, want %q", got, "缩放 100%")
	}
	if zoomButton.Active() {
		t.Fatal("zoom button should be inactive at default camera")
	}

	ToggleTheme(th)
	if !th.Palette.IsDark() {
		t.Fatal("theme should be dark after toggle")
	}
	SyncChrome(th, &camera, themeButton, zoomButton)
	if got := themeButton.Text(); got != "浅色" {
		t.Fatalf("theme button in dark = %q, want %q", got, "浅色")
	}

	camera.Zoom = 2.5
	SyncChrome(th, &camera, themeButton, zoomButton)
	if got := zoomButton.Text(); got != "缩放 250%" {
		t.Fatalf("zoom button = %q, want %q", got, "缩放 250%")
	}
	if !zoomButton.Active() {
		t.Fatal("zoom button should be active when zoomed")
	}

	ToggleTheme(nil)
	SyncChrome(nil, &camera, themeButton, zoomButton)
	if got := themeButton.Text(); got != "深色" {
		t.Fatalf("theme button with nil theme = %q, want %q", got, "深色")
	}
}

func TestCanvasInputHoverLeaveClick(t *testing.T) {
	camera := canvas.NewCameraController()
	hovered := 99
	clicked := -1
	input := CanvasInput{
		Camera:   &camera,
		Hovered:  &hovered,
		NoTarget: -1,
		HitTest: func(pos f32.Point) int {
			return int(pos.X)
		},
		OnClick: func(index int) {
			clicked = index
		},
	}

	input.Handle(canvas.CameraEvent{Kind: canvas.CameraHover, Position: f32.Pt(3, 4)})
	if hovered != 3 {
		t.Fatalf("hovered = %d, want 3", hovered)
	}
	input.Handle(canvas.CameraEvent{Kind: canvas.CameraLeave})
	if hovered != -1 {
		t.Fatalf("hovered after leave = %d, want -1", hovered)
	}
	input.Handle(canvas.CameraEvent{Kind: canvas.CameraClick, Position: f32.Pt(5, 0)})
	if clicked != 5 {
		t.Fatalf("clicked = %d, want 5", clicked)
	}

	input.HandlePointer(pointer.Event{Kind: pointer.Enter, Position: f32.Pt(7, 0)})
	if hovered != 7 {
		t.Fatalf("hovered after enter = %d, want 7", hovered)
	}
	input.HandlePointer(pointer.Event{Kind: pointer.Leave})
	if hovered != -1 {
		t.Fatalf("hovered after pointer leave = %d, want -1", hovered)
	}

	clicked = -1
	input.HandlePointer(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: f32.Pt(8, 0),
	})
	input.HandlePointer(pointer.Event{
		Kind:     pointer.Release,
		Source:   pointer.Mouse,
		Position: f32.Pt(8, 0),
	})
	if clicked != 8 {
		t.Fatalf("clicked after pointer release = %d, want 8", clicked)
	}
	if hovered != 8 {
		t.Fatalf("hovered after click = %d, want 8", hovered)
	}
}

func TestCanvasAreaPreparesBoundsAndDraws(t *testing.T) {
	camera := canvas.NewCameraController()
	var order []string
	gtx := testGtx(image.Pt(200, 100))

	dims := CanvasArea(
		gtx,
		&camera,
		func(gtx layout.Context) {
			order = append(order, "prepare")
		},
		func(gtx layout.Context) layout.Dimensions {
			order = append(order, "draw")
			return layout.Dimensions{Size: gtx.Constraints.Max}
		},
	)

	if !slices.Equal(order, []string{"prepare", "draw"}) {
		t.Fatalf("order = %v, want [prepare draw]", order)
	}
	if dims.Size != image.Pt(200, 100) {
		t.Fatalf("dims = %v, want (200,100)", dims.Size)
	}

	camera.HandleEvent(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: f32.Pt(100, 50),
	})
	camera.HandleEvent(pointer.Event{
		Kind:     pointer.Drag,
		Source:   pointer.Mouse,
		Position: f32.Pt(150, 70),
	})
	if camera.Camera.Offset != (f32.Point{}) {
		t.Fatalf("camera offset after drag = %v, want zero (bounds applied)", camera.Camera.Offset)
	}

	zeroGtx := layout.Context{Ops: new(op.Ops)}
	zeroCamera := canvas.NewCameraController()
	drawn := false
	dims = CanvasArea(zeroGtx, &zeroCamera, nil, func(gtx layout.Context) layout.Dimensions {
		drawn = true
		return layout.Dimensions{}
	})
	if !drawn || dims.Size != (image.Point{}) {
		t.Fatalf("zero canvas: drawn=%v dims=%v", drawn, dims.Size)
	}
}

func TestPageLayoutOrdersWidgetsAndOptionalLegend(t *testing.T) {
	var order []string
	mark := func(name string, size image.Point) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			order = append(order, name)
			return layout.Dimensions{Size: size}
		}
	}

	page := Page{
		Title:       "测试",
		Stats:       []string{"一", "二"},
		Transport:   mark("transport", image.Pt(40, 16)),
		Speed:       mark("speed", image.Pt(40, 16)),
		Actions:     mark("actions", image.Pt(40, 16)),
		Timeline:    mark("timeline", image.Pt(40, 16)),
		Meta:        "元信息",
		ZoomButton:  mark("zoom", image.Pt(40, 16)),
		ThemeButton: mark("theme", image.Pt(40, 16)),
		Status:      "状态",
		Inspect:     "提示",
		Canvas:      mark("canvas", image.Pt(40, 16)),
	}

	th := style.NewTheme()
	dims := page.Layout(testGtx(image.Pt(800, 400)), th)
	// Flex 先测量刚性子项，再测量弹性时间线，因此 zoom/theme 先于 timeline 执行。
	wantOrder := []string{"transport", "speed", "actions", "zoom", "theme", "timeline", "canvas"}
	if !slices.Equal(order, wantOrder) {
		t.Fatalf("order = %v, want %v", order, wantOrder)
	}
	if dims.Size != image.Pt(800, 400) {
		t.Fatalf("dims = %v, want (800,400)", dims.Size)
	}

	order = nil
	page.Legend = mark("legend", image.Pt(80, 12))
	dims = page.Layout(testGtx(image.Pt(800, 400)), th)
	wantOrder = []string{"transport", "speed", "actions", "zoom", "theme", "timeline", "legend", "canvas"}
	if !slices.Equal(order, wantOrder) {
		t.Fatalf("order with legend = %v, want %v", order, wantOrder)
	}
	if dims.Size != image.Pt(800, 400) {
		t.Fatalf("dims with legend = %v, want (800,400)", dims.Size)
	}
}
