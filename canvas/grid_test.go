package canvas

import (
	"image"
	"testing"
)

func TestFitGridCenteredAndSquare(t *testing.T) {
	vp, ok := FitGrid(image.Rect(0, 0, 800, 600), 15, 10, 2)
	if !ok {
		t.Fatal("grid viewport should be valid")
	}
	if vp.CellSize != 51 || vp.Gap != 2 || vp.Cols != 15 || vp.Rows != 10 {
		t.Fatalf("viewport = %+v, want cell 51 gap 2 cols 15 rows 10", vp)
	}
	if got, want := vp.Bounds, image.Rect(3, 36, 796, 564); got != want {
		t.Fatalf("bounds = %v, want %v", got, want)
	}

	rect := vp.CellRect(0, 0)
	if rect.Dx() != vp.CellSize || rect.Dy() != vp.CellSize {
		t.Fatalf("cell rect = %v, want square %d", rect, vp.CellSize)
	}
	if left, right := vp.Bounds.Min.X, 800-vp.Bounds.Max.X; left-right > 1 || right-left > 1 {
		t.Fatalf("horizontal margins = %d/%d, want centered", left, right)
	}
	if top, bottom := vp.Bounds.Min.Y, 600-vp.Bounds.Max.Y; top-bottom > 1 || bottom-top > 1 {
		t.Fatalf("vertical margins = %d/%d, want centered", top, bottom)
	}
}

func TestFitGridOffsetBounds(t *testing.T) {
	vp, ok := FitGrid(image.Rect(20, 30, 220, 130), 4, 2, 4)
	if !ok {
		t.Fatal("grid viewport should be valid")
	}
	if vp.Bounds.Min.X < 20 || vp.Bounds.Min.Y < 30 ||
		vp.Bounds.Max.X > 220 || vp.Bounds.Max.Y > 130 {
		t.Fatalf("bounds %v outside available area", vp.Bounds)
	}
	if left, right := vp.Bounds.Min.X-20, 220-vp.Bounds.Max.X; left-right > 1 || right-left > 1 {
		t.Fatalf("horizontal margins = %d/%d, want centered", left, right)
	}
	if top, bottom := vp.Bounds.Min.Y-30, 130-vp.Bounds.Max.Y; top-bottom > 1 || bottom-top > 1 {
		t.Fatalf("vertical margins = %d/%d, want centered", top, bottom)
	}
}

func TestFitGridInvalidInputs(t *testing.T) {
	cases := []struct {
		name   string
		bounds image.Rectangle
		cols   int
		rows   int
		gap    int
	}{
		{name: "empty bounds", bounds: image.Rectangle{}, cols: 3, rows: 3},
		{name: "zero cols", bounds: image.Rect(0, 0, 100, 100), cols: 0, rows: 3},
		{name: "zero rows", bounds: image.Rect(0, 0, 100, 100), cols: 3, rows: 0},
		{name: "tiny bounds", bounds: image.Rect(0, 0, 2, 2), cols: 3, rows: 3},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if vp, ok := FitGrid(tc.bounds, tc.cols, tc.rows, tc.gap); ok {
				t.Fatalf("viewport = %+v, want invalid", vp)
			}
		})
	}
}

func TestFitGridDropsGapWhenNeeded(t *testing.T) {
	vp, ok := FitGrid(image.Rect(0, 0, 20, 20), 3, 3, 10)
	if !ok {
		t.Fatal("grid should fit without gap")
	}
	if vp.Gap != 0 || vp.CellSize != 6 || vp.Bounds != image.Rect(1, 1, 19, 19) {
		t.Fatalf("viewport = %+v, want zero gap cell 6 centered", vp)
	}

	negative, ok := FitGrid(image.Rect(0, 0, 20, 20), 3, 3, -5)
	if !ok || negative.Gap != 0 {
		t.Fatalf("negative gap viewport = %+v ok=%v, want gap 0", negative, ok)
	}
}

func TestGridViewportHitTest(t *testing.T) {
	vp, ok := FitGrid(image.Rect(0, 0, 800, 600), 15, 10, 2)
	if !ok {
		t.Fatal("grid viewport should be valid")
	}
	for _, index := range []int{0, 16, 77, 133, vp.Cols*vp.Rows - 1} {
		rect := vp.CellRectAt(index)
		center := image.Pt((rect.Min.X+rect.Max.X)/2, (rect.Min.Y+rect.Max.Y)/2)
		if got := vp.HitTest(center); got != index {
			t.Fatalf("hit center of %d = %d", index, got)
		}
	}
	if got := vp.HitTest(image.Pt(0, 0)); got != NoCell {
		t.Fatalf("hit outside grid = %d, want NoCell", got)
	}
	rect := vp.CellRect(1, 1)
	gapPoint := image.Pt(rect.Max.X, (rect.Min.Y+rect.Max.Y)/2)
	if got := vp.HitTest(gapPoint); got != NoCell {
		t.Fatalf("hit gap = %d, want NoCell", got)
	}
	if got := (GridViewport{}).HitTest(image.Pt(0, 0)); got != NoCell {
		t.Fatalf("zero viewport hit = %d, want NoCell", got)
	}
}

func TestGridViewportCellsAndValidation(t *testing.T) {
	var zero GridViewport
	if zero.Valid() || zero.ValidCell(0) {
		t.Fatal("zero viewport should be invalid")
	}
	if zero.CellRect(0, 0) != (image.Rectangle{}) || zero.CellRectAt(0) != (image.Rectangle{}) {
		t.Fatal("zero viewport cell rect should be empty")
	}

	vp, ok := FitGrid(image.Rect(0, 0, 800, 600), 15, 10, 2)
	if !ok || !vp.Valid() {
		t.Fatal("fitted viewport should be valid")
	}
	if vp.ValidCell(-1) || vp.ValidCell(vp.Cols*vp.Rows) || !vp.ValidCell(vp.Cols*vp.Rows-1) {
		t.Fatal("ValidCell bounds mismatch")
	}
	if vp.CellRect(-1, 0) != (image.Rectangle{}) || vp.CellRect(0, vp.Rows) != (image.Rectangle{}) {
		t.Fatal("out-of-range cell rect should be empty")
	}
	if vp.CellRectAt(-1) != (image.Rectangle{}) || vp.CellRectAt(vp.Cols*vp.Rows) != (image.Rectangle{}) {
		t.Fatal("out-of-range indexed cell rect should be empty")
	}
}
