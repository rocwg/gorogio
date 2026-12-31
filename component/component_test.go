package component

import (
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"

	"github.com/rocwg/gorogio/style"
)

func testGtx() layout.Context {
	return layout.Context{
		Ops: new(op.Ops),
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

func TestElementsRender(t *testing.T) {
	th := style.NewTheme()

	elements := map[string]layout.Widget{
		"Button":    NewButton("ok").Element(th),
		"Checkbox":  NewCheckbox("check").Element(th),
		"Input":     NewInput("hint").Element(th),
		"FormField": NewFormField("Name", "hint").Element(th),
		"Counter":   NewCounter().Element(th),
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
