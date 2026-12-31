package main

import (
	"image"
	"slices"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/rocwg/gorogio/style"
)

func TestAlgoSceneAdvanceSorts(t *testing.T) {
	input := []int{5, 1, 4, 2, 8}
	s := newAlgoSceneWithValues(input)

	for s.cursor < len(s.steps) {
		s.advance()
	}

	want := append([]int(nil), input...)
	slices.Sort(want)

	if !slices.Equal(s.values, want) {
		t.Fatalf("values = %v, want %v", s.values, want)
	}
	for i, ok := range s.sorted {
		if !ok {
			t.Fatalf("sorted[%d] = false, want true", i)
		}
	}
	if s.last.Kind != Done {
		t.Fatalf("last.Kind = %v, want Done", s.last.Kind)
	}
	if got := s.statusText(); got != "排序完成" {
		t.Fatalf("statusText = %q, want %q", got, "排序完成")
	}

	before := append([]int(nil), s.values...)
	beforeCursor := s.cursor
	s.advance()
	if s.cursor != beforeCursor || !slices.Equal(s.values, before) {
		t.Fatal("advance after Done should be a no-op")
	}
}

func TestAlgoSceneFirstStep(t *testing.T) {
	s := newAlgoSceneWithValues([]int{2, 1})

	if got := s.statusText(); got != "共 5 步，点击「单步」开始" {
		t.Fatalf("initial statusText = %q", got)
	}

	s.advance()
	if s.last != (Step{Kind: Compare, I: 0, J: 1}) {
		t.Fatalf("first step = %+v, want Compare(0,1)", s.last)
	}
	if !slices.Equal(s.values, []int{2, 1}) {
		t.Fatalf("compare should not change values, got %v", s.values)
	}

	s.advance()
	if s.last != (Step{Kind: Swap, I: 0, J: 1}) {
		t.Fatalf("second step = %+v, want Swap(0,1)", s.last)
	}
	if !slices.Equal(s.values, []int{1, 2}) {
		t.Fatalf("values after swap = %v, want [1 2]", s.values)
	}
}

func TestAlgoSceneRenders(t *testing.T) {
	th := style.NewTheme()
	s := newAlgoSceneWithValues([]int{3, 1, 2, 5, 4})

	gtx := layout.Context{
		Constraints: layout.Exact(image.Pt(400, 300)),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Ops:         new(op.Ops),
	}

	dims := s.Element(th)(gtx)
	if dims.Size.X <= 0 || dims.Size.Y <= 0 {
		t.Fatalf("scene size = %v, want positive", dims.Size)
	}
}
