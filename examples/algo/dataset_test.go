package main

import "testing"

func TestRandomValues(t *testing.T) {
	values := randomValues(50)
	if len(values) != 50 {
		t.Fatalf("len = %d, want 50", len(values))
	}
	for i, v := range values {
		if v < 1 || v > 100 {
			t.Fatalf("values[%d] = %d, want in [1,100]", i, v)
		}
	}

	if got := randomValues(0); len(got) != 0 {
		t.Fatalf("randomValues(0) len = %d, want 0", len(got))
	}
}

func TestNextSize(t *testing.T) {
	cases := map[int]int{
		5:   10,
		10:  20,
		20:  50,
		50:  10,
		100: 10,
	}
	for current, want := range cases {
		if got := nextSize(current); got != want {
			t.Fatalf("nextSize(%d) = %d, want %d", current, got, want)
		}
	}
}
