package component

import (
	"image"
	"math"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/rocwg/gorogio/playback"
	"github.com/rocwg/gorogio/style"
)

func makePlaybackSteps(n int) []int {
	steps := make([]int, n)
	for i := range steps {
		steps[i] = i
	}
	return steps
}

func TestPlaybackBarSyncStates(t *testing.T) {
	player := playback.NewPlayer(makePlaybackSteps(3), 100*time.Millisecond)
	bar := NewPlaybackBar(player)

	if bar.OnPrev(func() {}).OnStep(func() {}).OnReset(func() {}).OnSeek(func(int) {}) != bar {
		t.Fatal("callback setters should return the bar")
	}

	if bar.PlayButton().Text() != "播放" || bar.PlayButton().Disabled() {
		t.Fatalf("initial play button: text=%q disabled=%v", bar.PlayButton().Text(), bar.PlayButton().Disabled())
	}
	if bar.PlayButton().Variant() != ButtonPrimary || !bar.PlayButton().Compact() {
		t.Fatalf("play button style: variant=%v compact=%v", bar.PlayButton().Variant(), bar.PlayButton().Compact())
	}
	if !bar.PrevButton().Disabled() || !bar.ResetButton().Disabled() {
		t.Fatal("prev/reset should be disabled at start")
	}
	if bar.StepButton().Disabled() {
		t.Fatal("step should be enabled at start")
	}
	if !bar.SpeedButton().Active() || bar.SpeedButton().Text() != "速度 1x" {
		t.Fatalf("speed button: active=%v text=%q", bar.SpeedButton().Active(), bar.SpeedButton().Text())
	}
	if bar.Timeline().Value() != 0 {
		t.Fatalf("initial timeline value = %v, want 0", bar.Timeline().Value())
	}
	bar.Timeline().SetValue(99)
	if bar.Timeline().Value() != 3 {
		t.Fatalf("timeline max value = %v, want 3", bar.Timeline().Value())
	}
	bar.Sync()

	t0 := time.Unix(1_700_000_000, 0)
	player.Toggle(t0)
	bar.Sync()
	if bar.PlayButton().Text() != "暂停" || bar.ResetButton().Disabled() {
		t.Fatalf("playing buttons: play=%q resetDisabled=%v", bar.PlayButton().Text(), bar.ResetButton().Disabled())
	}

	for _, want := range []string{"速度 2x", "速度 4x", "速度 1x"} {
		bar.CycleSpeed(t0)
		bar.Sync()
		if bar.SpeedButton().Text() != want || !bar.SpeedButton().Active() {
			t.Fatalf("speed button: active=%v text=%q, want %q", bar.SpeedButton().Active(), bar.SpeedButton().Text(), want)
		}
	}

	player.Pause()
	player.Seek(1)
	bar.Sync()
	if bar.PlayButton().Text() != "播放" {
		t.Fatalf("paused play button text = %q, want 播放", bar.PlayButton().Text())
	}
	if bar.PrevButton().Disabled() || bar.ResetButton().Disabled() {
		t.Fatal("prev/reset should be enabled after seek")
	}
	if math.Abs(bar.Timeline().Value()-1) > 1e-6 {
		t.Fatalf("timeline value = %v, want 1", bar.Timeline().Value())
	}

	player.Seek(player.Total())
	bar.Sync()
	if !bar.PlayButton().Disabled() || !bar.StepButton().Disabled() {
		t.Fatal("play/step should be disabled at done")
	}
	if bar.PrevButton().Disabled() || bar.ResetButton().Disabled() {
		t.Fatal("prev/reset should stay enabled at done")
	}

	player.Reset()
	bar.Sync()
	if !bar.PrevButton().Disabled() || !bar.ResetButton().Disabled() {
		t.Fatal("prev/reset should be disabled after reset")
	}
	if bar.PlayButton().Disabled() || bar.StepButton().Disabled() {
		t.Fatal("play/step should be enabled after reset")
	}

	player.Toggle(t0)
	next := playback.NewPlayer(makePlaybackSteps(4), 100*time.Millisecond)
	if bar.SetPlayer(next) != bar {
		t.Fatal("SetPlayer should return the bar")
	}
	if bar.PlayButton().Text() != "播放" || bar.PlayButton().Disabled() {
		t.Fatalf("new player play button: text=%q disabled=%v", bar.PlayButton().Text(), bar.PlayButton().Disabled())
	}
	bar.Timeline().SetValue(99)
	if bar.Timeline().Value() != 4 {
		t.Fatalf("timeline max after SetPlayer = %v, want 4", bar.Timeline().Value())
	}
}

func TestPlaybackBarUpdateWiresActions(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	player := playback.NewPlayer(makePlaybackSteps(4), 100*time.Millisecond)
	bar := NewPlaybackBar(player)

	prevCalls, stepCalls, resetCalls := 0, 0, 0
	bar.OnPrev(func() {
		prevCalls++
		player.Seek(player.Cursor() - 1)
	}).OnStep(func() {
		stepCalls++
		player.Step()
	}).OnReset(func() {
		resetCalls++
		player.Reset()
	})

	gtx := testGtx()
	gtx.Now = now

	bar.PlayButton().click.Click()
	bar.Update(gtx)
	if !player.Playing() || bar.PlayButton().Text() != "暂停" {
		t.Fatalf("after play click: playing=%v text=%q", player.Playing(), bar.PlayButton().Text())
	}

	bar.StepButton().click.Click()
	bar.Update(gtx)
	if stepCalls != 1 || player.Cursor() != 1 || player.Playing() {
		t.Fatalf("after step click: calls=%d cursor=%d playing=%v", stepCalls, player.Cursor(), player.Playing())
	}
	if bar.PlayButton().Text() != "播放" {
		t.Fatalf("play button after step text = %q, want 播放", bar.PlayButton().Text())
	}

	bar.SpeedButton().click.Click()
	bar.Update(gtx)
	if player.Speed() != 2 || bar.SpeedButton().Text() != "速度 2x" {
		t.Fatalf("after speed click: speed=%v text=%q", player.Speed(), bar.SpeedButton().Text())
	}

	bar.PrevButton().click.Click()
	bar.Update(gtx)
	if prevCalls != 1 || player.Cursor() != 0 {
		t.Fatalf("after prev click: calls=%d cursor=%d", prevCalls, player.Cursor())
	}

	bar.StepButton().click.Click()
	bar.Update(gtx)
	bar.ResetButton().click.Click()
	bar.Update(gtx)
	if resetCalls != 1 || player.Cursor() != 0 {
		t.Fatalf("after reset click: calls=%d cursor=%d", resetCalls, player.Cursor())
	}

	bar.PrevButton().click.Click()
	bar.ResetButton().click.Click()
	bar.Update(gtx)
	if prevCalls != 1 || resetCalls != 1 {
		t.Fatalf("disabled clicks fired callbacks: prev=%d reset=%d", prevCalls, resetCalls)
	}
}

func TestPlaybackBarTimelineSeek(t *testing.T) {
	th := style.NewTheme()
	player := playback.NewPlayer(makePlaybackSteps(10), 100*time.Millisecond)
	bar := NewPlaybackBar(player)

	var seeks []int
	bar.OnSeek(func(cursor int) {
		seeks = append(seeks, cursor)
		player.Seek(cursor)
		bar.Sync()
	})

	var r input.Router
	var ops op.Ops
	gtx := layout.Context{
		Constraints: layout.Exact(image.Pt(200, 60)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Ops:         &ops,
		Source:      r.Source(),
	}
	bar.TimelineElement(th)(gtx)
	r.Frame(&ops)

	r.Queue(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: f32.Pt(100, 24),
	})
	bar.Timeline().Update(gtx)

	want := int(math.Round(0.5 * float64(player.Total())))
	if len(seeks) != 1 || seeks[0] != want {
		t.Fatalf("seek callbacks = %v, want [%d]", seeks, want)
	}
	if player.Cursor() != want || player.Playing() {
		t.Fatalf("player after timeline seek: cursor=%d playing=%v, want %d false", player.Cursor(), player.Playing(), want)
	}
	if math.Abs(bar.Timeline().Value()-float64(want)) > 1e-3 {
		t.Fatalf("timeline value after seek = %v, want %d", bar.Timeline().Value(), want)
	}
}

func TestPlaybackBarElementsRender(t *testing.T) {
	th := style.NewTheme()
	player := playback.NewPlayer(makePlaybackSteps(3), 100*time.Millisecond)
	bar := NewPlaybackBar(player)

	gtx := layout.Context{
		Constraints: layout.Constraints{Max: image.Pt(600, 120)},
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Ops:         new(op.Ops),
	}
	elements := map[string]layout.Widget{
		"Element":   bar.Element(th),
		"Transport": bar.TransportElement(th),
		"Speed":     bar.SpeedElement(th),
		"Timeline":  bar.TimelineElement(th),
	}
	for name, element := range elements {
		gtx := gtx
		gtx.Ops = new(op.Ops)
		dims := element(gtx)
		if dims.Size.X <= 0 || dims.Size.Y <= 0 {
			t.Fatalf("%s size = %v, want positive", name, dims.Size)
		}
	}
}
