package gofxr

// Tests against golden fixtures produced by running the original jsfxr code
// under Node with Math.random replaced by mulberry32 (see the port notes in
// the README). Regenerate with jsfxr checked out next to gen_fixtures.js:
//
//	node gen_fixtures.js testdata/jsfxr_fixtures.json

import (
	"encoding/base64"
	"encoding/json"
	"math"
	"os"
	"reflect"
	"strconv"
	"testing"
)

// mulberry32 replicates the JS PRNG used by the fixture generator.
type mulberry32 struct{ a uint32 }

func (m *mulberry32) Float64() float64 {
	m.a += 0x6d2b79f5
	a := m.a
	t := (a ^ a>>15) * (a | 1)
	t = (t + (t^t>>7)*(t|61)) ^ t
	return float64(t^t>>14) / 4294967296
}

type fixtureFile struct {
	RNG     []float64       `json:"rng"`
	Presets []presetFixture `json:"presets"`
	Sounds  []soundFixture  `json:"sounds"`
	Mutate  []mutateFixture `json:"mutate"`
}

type presetFixture struct {
	Preset  string          `json:"preset"`
	Seed    uint32          `json:"seed"`
	Params  json.RawMessage `json:"params"`
	B58     string          `json:"b58"`
	Decoded json.RawMessage `json:"decoded"`
}

type soundFixture struct {
	Preset     string          `json:"preset"`
	Seed       uint32          `json:"seed"`
	Params     json.RawMessage `json:"params"`
	NumSamples int             `json:"numSamples"`
	Clipped    int             `json:"clipped"`
	PCM        string          `json:"pcm"`
}

type mutateFixture struct {
	Seed   uint32          `json:"seed"`
	Params json.RawMessage `json:"params"`
}

func loadFixtures(t *testing.T) *fixtureFile {
	t.Helper()
	data, err := os.ReadFile("testdata/jsfxr_fixtures.json")
	if err != nil {
		t.Fatal(err)
	}
	var f fixtureFile
	if err := json.Unmarshal(data, &f); err != nil {
		t.Fatal(err)
	}
	return &f
}

func TestMulberry32MatchesJS(t *testing.T) {
	f := loadFixtures(t)
	rng := &mulberry32{a: 1}
	for i, want := range f.RNG {
		if got := rng.Float64(); got != want {
			t.Fatalf("value %d: got %v, want %v", i, got, want)
		}
	}
}

func compareParams(t *testing.T, name string, got, want *Params) {
	t.Helper()
	if got.WaveType != want.WaveType {
		t.Errorf("%s: WaveType = %d, want %d", name, got.WaveType, want.WaveType)
	}
	if got.SampleRate != want.SampleRate || got.SampleSize != want.SampleSize {
		t.Errorf("%s: sample params = %d/%d, want %d/%d",
			name, got.SampleRate, got.SampleSize, want.SampleRate, want.SampleSize)
	}
	if got.SoundVol != want.SoundVol {
		t.Errorf("%s: SoundVol = %v, want %v", name, got.SoundVol, want.SoundVol)
	}
	// Parameters must match jsfxr bit for bit; see the fidelity notes in
	// the README.
	gf, wf := got.b58FloatFields(), want.b58FloatFields()
	for i := range gf {
		if math.Float64bits(*gf[i]) != math.Float64bits(*wf[i]) {
			t.Errorf("%s: float param %d = %x, want %x", name, i,
				math.Float64bits(*gf[i]), math.Float64bits(*wf[i]))
		}
	}
}

func TestPresetsMatchJsfxr(t *testing.T) {
	f := loadFixtures(t)
	for _, fx := range f.Presets {
		rng := &mulberry32{a: fx.Seed}
		got, err := Generate(Preset(fx.Preset), rng)
		if err != nil {
			t.Fatalf("%s: %v", fx.Preset, err)
		}
		want, err := FromJSON(fx.Params)
		if err != nil {
			t.Fatal(err)
		}
		compareParams(t, fx.Preset, got, want)
	}
}

func TestMutateMatchesJsfxr(t *testing.T) {
	f := loadFixtures(t)
	for _, fx := range f.Mutate {
		rng := &mulberry32{a: fx.Seed}
		got, err := Generate(PresetPickupCoin, rng)
		if err != nil {
			t.Fatal(err)
		}
		got.Mutate(rng).Mutate(rng)
		want, err := FromJSON(fx.Params)
		if err != nil {
			t.Fatal(err)
		}
		compareParams(t, "mutate", got, want)
	}
}

func TestB58EncodeMatchesJsfxr(t *testing.T) {
	f := loadFixtures(t)
	for _, fx := range f.Presets {
		p, err := FromJSON(fx.Params)
		if err != nil {
			t.Fatal(err)
		}
		if got := p.ToB58(); got != fx.B58 {
			t.Errorf("%s seed %d: ToB58 = %q, want %q", fx.Preset, fx.Seed, got, fx.B58)
		}
	}
}

func TestB58DecodeMatchesJsfxr(t *testing.T) {
	f := loadFixtures(t)
	for _, fx := range f.Presets {
		got, err := FromB58(fx.B58)
		if err != nil {
			t.Fatalf("%s seed %d: %v", fx.Preset, fx.Seed, err)
		}
		want := NewParams()
		if err := json.Unmarshal(fx.Decoded, want); err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s seed %d: FromB58 mismatch\ngot:  %+v\nwant: %+v", fx.Preset, fx.Seed, got, want)
		}
	}
}

func TestRenderMatchesJsfxr(t *testing.T) {
	f := loadFixtures(t)
	for _, fx := range f.Sounds {
		want, err := base64.StdEncoding.DecodeString(fx.PCM)
		if err != nil {
			t.Fatal(err)
		}
		var fp struct {
			SampleRate int `json:"sample_rate"`
			SampleSize int `json:"sample_size"`
		}
		if err := json.Unmarshal(fx.Params, &fp); err != nil {
			t.Fatal(err)
		}

		// Replay jsfxr's exact RNG stream: preset generation followed by
		// rendering from the same source.
		rng := &mulberry32{a: fx.Seed}
		p, err := Generate(Preset(fx.Preset), rng)
		if err != nil {
			t.Fatal(err)
		}
		p.SampleRate = fp.SampleRate
		p.SampleSize = fp.SampleSize
		sound := p.Render(rng)

		name := fx.Preset + "/" + strconv.Itoa(int(fx.Seed))
		if len(sound.Samples) != fx.NumSamples {
			t.Errorf("%s: got %d samples, want %d", name, len(sound.Samples), fx.NumSamples)
			continue
		}
		if sound.Clipped != fx.Clipped {
			t.Errorf("%s: clipped = %d, want %d", name, sound.Clipped, fx.Clipped)
		}
		if len(sound.PCM) != len(want) {
			t.Errorf("%s: PCM length = %d, want %d", name, len(sound.PCM), len(want))
			continue
		}
		mismatches, maxDelta, first := 0, 0, -1
		for i := range want {
			if sound.PCM[i] != want[i] {
				mismatches++
				if first < 0 {
					first = i
				}
				d := int(sound.PCM[i]) - int(want[i])
				if d < 0 {
					d = -d
				}
				if d > maxDelta {
					maxDelta = d
				}
			}
		}
		if mismatches > 0 {
			t.Errorf("%s: %d/%d PCM bytes differ (first at %d, max delta %d)",
				name, mismatches, len(want), first, maxDelta)
		}
	}
}
