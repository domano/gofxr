package gofxr

// Tests the jsPow/jsSin/jsExp/jsLog ports against vectors produced by V8's
// own Math functions. Regenerate with:
//
//	node testdata/gen_jsmath_fixtures.js testdata/jsmath_fixtures.json

import (
	"encoding/json"
	"math"
	"os"
	"strconv"
	"testing"
)

func hexToFloat(t *testing.T, s string) float64 {
	t.Helper()
	u, err := strconv.ParseUint(s, 16, 64)
	if err != nil {
		t.Fatal(err)
	}
	return math.Float64frombits(u)
}

func TestJSMathMatchesV8(t *testing.T) {
	data, err := os.ReadFile("testdata/jsmath_fixtures.json")
	if err != nil {
		t.Fatal(err)
	}
	var f struct {
		Pow [][3]string `json:"pow"`
		Sin [][2]string `json:"sin"`
		Exp [][2]string `json:"exp"`
		Log [][2]string `json:"log"`
	}
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}

	for _, c := range f.Pow {
		x, y := hexToFloat(t, c[0]), hexToFloat(t, c[1])
		if got := jsPow(x, y); math.Float64bits(got) != math.Float64bits(hexToFloat(t, c[2])) {
			t.Errorf("jsPow(%v, %v) = %x, want %s", x, y, math.Float64bits(got), c[2])
		}
	}
	unary := []struct {
		name  string
		fn    func(float64) float64
		cases [][2]string
	}{
		{"jsSin", jsSin, f.Sin},
		{"jsExp", jsExp, f.Exp},
		{"jsLog", jsLog, f.Log},
	}
	for _, u := range unary {
		for _, c := range u.cases {
			x := hexToFloat(t, c[0])
			if got := u.fn(x); math.Float64bits(got) != math.Float64bits(hexToFloat(t, c[1])) {
				t.Errorf("%s(%v) = %x, want %s", u.name, x, math.Float64bits(got), c[1])
			}
		}
	}
}
