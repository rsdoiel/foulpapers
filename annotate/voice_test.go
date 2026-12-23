package annotate

import (
	"math"
	"testing"
)

func TestMeasure(t *testing.T) {
	p := Measure(Markdown([]byte("I can't see (really), do you? We’re only `a, b (c)` here.\n")))
	// I can't see really do you / we're only here
	want := []float64{6, 0, 33.0 / 9, 0.5, 2000.0 / 9, 50, 1000.0 / 9, 1000.0 / 9, 1000.0 / 9, 1000.0 / 9, 1000.0 / 9, 1000.0 / 9}
	if p.Words != 9 || len(p.Values) != len(Measures) {
		t.Fatalf("profile = %+v", p)
	}
	for i, v := range p.Values {
		if math.Abs(v-want[i]) > 1e-9 {
			t.Errorf("%s = %v, want %v", Measures[i], v, want[i])
		}
	}
	if p := Measure(Markdown(nil)); p.Words != 0 || p.Values != nil {
		t.Errorf("empty = %+v", p)
	}
}
