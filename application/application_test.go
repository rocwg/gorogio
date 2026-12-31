package application

import (
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/rocwg/gorogio/style"
)

type fakeScene struct {
	name         string
	updateCalls  int
	elementTheme *style.Theme
	renderCalls  int
}

func (f *fakeScene) Update(layout.Context) {
	f.updateCalls++
}

func (f *fakeScene) Element(th *style.Theme) layout.Widget {
	f.elementTheme = th
	return func(layout.Context) layout.Dimensions {
		f.renderCalls++
		return layout.Dimensions{}
	}
}

func (f *fakeScene) Name() string {
	return f.name
}

func testGtx() layout.Context {
	return layout.Context{
		Constraints: layout.Constraints{Max: image.Pt(100, 100)},
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Ops:         new(op.Ops),
	}
}

func TestNew(t *testing.T) {
	scene := &fakeScene{name: "test"}
	app := New(scene)

	if app.Theme == nil {
		t.Fatal("Theme is nil")
	}
	if app.Scene != scene {
		t.Fatal("Scene was not stored")
	}
	if scene.Name() != "test" {
		t.Fatalf("Name = %q, want %q", scene.Name(), "test")
	}
}

func TestUpdateDelegatesToScene(t *testing.T) {
	scene := &fakeScene{}
	app := New(scene)

	app.Update(testGtx())

	if scene.updateCalls != 1 {
		t.Fatalf("scene.Update calls = %d, want 1", scene.updateCalls)
	}
}

func TestDrawDelegatesToScene(t *testing.T) {
	scene := &fakeScene{}
	app := New(scene)

	app.Draw(testGtx())

	if scene.elementTheme != app.Theme {
		t.Fatal("Element was not called with application theme")
	}
	if scene.renderCalls != 1 {
		t.Fatalf("rendered %d times, want 1", scene.renderCalls)
	}
}
