package component

import (
	"image"
	"math"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/rocwg/gorogio/style"
)

func testGtx() layout.Context {
	return layout.Context{
		Ops: new(op.Ops),
	}
}

func TestNewToolbarButton(t *testing.T) {
	b := NewToolbarButton("单步")
	if b.Text() != "单步" || b.Variant() != ButtonSecondary || !b.Compact() {
		t.Fatalf(
			"toolbar button: text=%q variant=%v compact=%v",
			b.Text(),
			b.Variant(),
			b.Compact(),
		)
	}
	if b.Disabled() || b.Active() {
		t.Fatalf("toolbar button defaults: disabled=%v active=%v", b.Disabled(), b.Active())
	}
}

func TestButtonOnClick(t *testing.T) {
	b := NewButton("+")
	clicks := 0

	if got := b.OnClick(func() { clicks++ }); got != b {
		t.Fatal("OnClick should return the button")
	}

	b.click.Click()
	b.Update(testGtx())

	if clicks != 1 {
		t.Fatalf("clicks = %d, want 1", clicks)
	}

	b.Update(testGtx())
	if clicks != 1 {
		t.Fatalf("clicks after second update = %d, want 1", clicks)
	}
}

func TestButtonWithoutHandler(t *testing.T) {
	b := NewButton("+")
	b.click.Click()
	b.Update(testGtx())
}

func TestButtonStateSetters(t *testing.T) {
	b := NewButton("播放")

	if b.Text() != "播放" || b.Disabled() || b.Active() || b.Variant() != ButtonPrimary || b.Compact() {
		t.Fatalf(
			"defaults: text=%q disabled=%v active=%v variant=%v compact=%v",
			b.Text(),
			b.Disabled(),
			b.Active(),
			b.Variant(),
			b.Compact(),
		)
	}

	if b.SetText("暂停").SetDisabled(true).SetActive(true).
		SetVariant(ButtonSecondary).SetCompact(true) != b {
		t.Fatal("state setters should return the button")
	}
	if b.Text() != "暂停" || !b.Disabled() || !b.Active() ||
		b.Variant() != ButtonSecondary || !b.Compact() {
		t.Fatalf(
			"updated state: text=%q disabled=%v active=%v variant=%v compact=%v",
			b.Text(),
			b.Disabled(),
			b.Active(),
			b.Variant(),
			b.Compact(),
		)
	}
}

func TestButtonDisabledIgnoresClicks(t *testing.T) {
	b := NewButton("+")
	clicks := 0
	b.OnClick(func() { clicks++ })

	b.SetDisabled(true)
	b.click.Click()
	b.Update(testGtx())
	if clicks != 0 {
		t.Fatalf("disabled click count = %d, want 0", clicks)
	}

	b.SetDisabled(false)
	b.Update(testGtx())
	if clicks != 0 {
		t.Fatalf("disabled click fired after re-enable: %d", clicks)
	}

	b.click.Click()
	b.Update(testGtx())
	if clicks != 1 {
		t.Fatalf("click count after re-enable = %d, want 1", clicks)
	}
}

func TestButtonColorsFollowState(t *testing.T) {
	th := style.NewTheme()
	p := th.Palette

	primaryBg, primaryFg := buttonColors(NewButton("primary"), th)
	if primaryBg != p.Primary || primaryFg != p.PrimaryForeground {
		t.Fatalf("primary colors = %v/%v, want Primary/PrimaryForeground", primaryBg, primaryFg)
	}

	secondary := NewButton("secondary").SetVariant(ButtonSecondary)
	secondaryBg, secondaryFg := buttonColors(secondary, th)
	if secondaryBg != p.SurfaceMuted || secondaryFg != p.Text {
		t.Fatalf("secondary colors = %v/%v, want SurfaceMuted/Text", secondaryBg, secondaryFg)
	}

	secondary.SetActive(true)
	activeBg, activeFg := buttonColors(secondary, th)
	if activeBg != p.PrimaryTint || activeFg != p.Primary {
		t.Fatalf("active secondary colors = %v/%v, want PrimaryTint/Primary", activeBg, activeFg)
	}
	if activeBg == primaryBg || activeFg == primaryFg {
		t.Fatalf("active colors = %v/%v, want tonal, distinct from primary", activeBg, activeFg)
	}

	secondary.SetActive(false).SetDisabled(true)
	disabledBg, disabledFg := buttonColors(secondary, th)
	if disabledBg != secondaryBg {
		t.Fatalf("disabled secondary background = %v, want base %v", disabledBg, secondaryBg)
	}
	if disabledFg != p.TextDisabled {
		t.Fatalf("disabled secondary foreground = %v, want TextDisabled %v", disabledFg, p.TextDisabled)
	}

	disabledPrimaryBg, disabledPrimaryFg := buttonColors(NewButton("play").SetDisabled(true), th)
	if disabledPrimaryBg != p.Primary {
		t.Fatalf("disabled primary background = %v, want Primary %v", disabledPrimaryBg, p.Primary)
	}
	if disabledPrimaryFg.A >= primaryFg.A {
		t.Fatalf("disabled primary foreground alpha = %d, want less than %d", disabledPrimaryFg.A, primaryFg.A)
	}
}

func TestButtonStatesRender(t *testing.T) {
	th := style.NewTheme()
	gtx := layout.Context{
		Constraints: layout.Constraints{Max: image.Pt(200, 80)},
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Ops:         new(op.Ops),
	}

	normal := NewButton("播放").SetCompact(false).Element(th)(gtx)
	compact := NewButton("播放").SetCompact(true).Element(th)(gtx)
	if normal.Size.X <= 0 || normal.Size.Y <= 0 {
		t.Fatalf("normal button size = %v, want positive", normal.Size)
	}
	if compact.Size.Y >= normal.Size.Y || compact.Size.X > normal.Size.X {
		t.Fatalf("compact size = %v, want smaller than normal %v", compact.Size, normal.Size)
	}
	if compact.Size.Y != 32 {
		t.Fatalf("compact height = %d, want 32dp", compact.Size.Y)
	}
	for _, text := range []string{"单步", "算法 冒泡", "起点"} {
		gtx := gtx
		gtx.Ops = new(op.Ops)
		dims := NewButton(text).SetCompact(true).Element(th)(gtx)
		if dims.Size.Y != compact.Size.Y {
			t.Fatalf("compact %q size = %v, want height %d", text, dims.Size, compact.Size.Y)
		}
		if dims.Size.X < 48 {
			t.Fatalf("compact %q width = %d, want >= 48dp", text, dims.Size.X)
		}
	}

	for name, b := range map[string]*Button{
		"primary":   NewButton("播放").SetCompact(true),
		"secondary": NewButton("算法 冒泡").SetVariant(ButtonSecondary).SetCompact(true),
		"active":    NewButton("起点").SetVariant(ButtonSecondary).SetActive(true).SetCompact(true),
		"disabled":  NewButton("单步").SetDisabled(true).SetCompact(true),
	} {
		gtx := gtx
		gtx.Ops = new(op.Ops)
		dims := b.Element(th)(gtx)
		if dims.Size.X <= 0 || dims.Size.Y <= 0 {
			t.Fatalf("%s button size = %v, want positive", name, dims.Size)
		}
	}
}

func TestCounter(t *testing.T) {
	c := NewCounter()

	if c.Value() != 0 {
		t.Fatalf("initial Value = %d, want 0", c.Value())
	}

	c.Increment()
	c.Increment()
	if c.Value() != 2 {
		t.Fatalf("Value after Increment = %d, want 2", c.Value())
	}

	c.Reset()
	if c.Value() != 0 {
		t.Fatalf("Value after Reset = %d, want 0", c.Value())
	}
}

func TestCounterButtonWiring(t *testing.T) {
	c := NewCounter()

	c.increment.click.Click()
	c.Update(testGtx())
	if c.Value() != 1 {
		t.Fatalf("Value after increment click = %d, want 1", c.Value())
	}

	c.reset.click.Click()
	c.Update(testGtx())
	if c.Value() != 0 {
		t.Fatalf("Value after reset click = %d, want 0", c.Value())
	}
}

func TestCheckboxToggle(t *testing.T) {
	c := NewCheckbox("Dark Mode")

	if c.Checked() {
		t.Fatal("new checkbox should be unchecked")
	}

	c.Toggle()
	if !c.Checked() {
		t.Fatal("checkbox should be checked after Toggle")
	}

	c.Toggle()
	if c.Checked() {
		t.Fatal("checkbox should be unchecked after second Toggle")
	}
}

func TestInput(t *testing.T) {
	i := NewInput("hint")

	if i.Value() != "" {
		t.Fatalf("initial Value = %q, want empty", i.Value())
	}

	i.SetValue("hello")
	if i.Value() != "hello" {
		t.Fatalf("Value = %q, want %q", i.Value(), "hello")
	}

	i.Update(testGtx())
}

func TestFormField(t *testing.T) {
	f := NewFormField("Name", "Enter name")

	f.SetValue("gorogio")
	if f.Value() != "gorogio" {
		t.Fatalf("Value = %q, want %q", f.Value(), "gorogio")
	}

	f.Update(testGtx())
}

func TestSliderValueAndRange(t *testing.T) {
	s := NewSlider(0, 10)
	if s.Value() != 0 {
		t.Fatalf("initial Value = %v, want 0", s.Value())
	}

	changes := 0
	if got := s.OnChange(func(float64) { changes++ }); got != s {
		t.Fatal("OnChange should return the slider")
	}

	s.SetValue(4)
	if math.Abs(s.Value()-4) > 1e-6 {
		t.Fatalf("Value after SetValue(4) = %v, want 4", s.Value())
	}
	s.SetValue(-5)
	if s.Value() != 0 {
		t.Fatalf("Value after SetValue(-5) = %v, want 0", s.Value())
	}
	s.SetValue(99)
	if s.Value() != 10 {
		t.Fatalf("Value after SetValue(99) = %v, want 10", s.Value())
	}
	if changes != 0 {
		t.Fatalf("programmatic SetValue triggered %d changes, want 0", changes)
	}

	s.SetRange(0, 20)
	if math.Abs(s.Value()-10) > 1e-6 {
		t.Fatalf("Value after SetRange(0,20) = %v, want 10", s.Value())
	}

	reversed := NewSlider(10, 0)
	reversed.SetValue(5)
	if math.Abs(reversed.Value()-5) > 1e-6 {
		t.Fatalf("reversed range Value = %v, want 5", reversed.Value())
	}
}

func TestSliderDragChangesValue(t *testing.T) {
	th := style.NewTheme()
	s := NewSlider(0, 10)

	var changed []float64
	s.OnChange(func(value float64) {
		changed = append(changed, value)
	})

	var r input.Router
	var ops op.Ops
	gtx := layout.Context{
		Constraints: layout.Exact(image.Pt(200, 60)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Ops:         &ops,
		Source:      r.Source(),
	}
	s.Element(th)(gtx)
	r.Frame(&ops)

	// material.Slider 左右各留 6px thumb 半径，中间滑轨长 188px。
	r.Queue(pointer.Event{
		Kind:     pointer.Press,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: f32.Pt(100, 24),
	})
	s.Update(gtx)
	if len(changed) != 1 {
		t.Fatalf("changes after press = %d, want 1", len(changed))
	}
	if math.Abs(changed[0]-5) > 0.05 {
		t.Fatalf("value after press = %v, want 5", changed[0])
	}

	r.Queue(pointer.Event{
		Kind:     pointer.Move,
		Source:   pointer.Mouse,
		Buttons:  pointer.ButtonPrimary,
		Position: f32.Pt(147, 24),
	})
	s.Update(gtx)
	if len(changed) != 2 {
		t.Fatalf("changes after drag = %d, want 2", len(changed))
	}
	if math.Abs(changed[1]-7.5) > 0.05 {
		t.Fatalf("value after drag = %v, want 7.5", changed[1])
	}
}

func TestElementsRender(t *testing.T) {
	th := style.NewTheme()

	elements := map[string]layout.Widget{
		"Button":    NewButton("ok").Element(th),
		"Checkbox":  NewCheckbox("check").Element(th),
		"Input":     NewInput("hint").Element(th),
		"FormField": NewFormField("Name", "hint").Element(th),
		"Counter":   NewCounter().Element(th),
		"Slider":    NewSlider(0, 1).Element(th),
	}

	for name, element := range elements {
		gtx := testGtx()
		gtx.Constraints.Max = gtx.Constraints.Max.Add(image.Pt(200, 200))
		dims := element(gtx)
		if dims.Size.X <= 0 || dims.Size.Y <= 0 {
			t.Fatalf("%s size = %v, want positive", name, dims.Size)
		}
	}
}
