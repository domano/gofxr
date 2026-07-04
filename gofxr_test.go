package gofxr

import (
	"bytes"
	"encoding/binary"
	"math"
	"testing"
)

func TestB58RoundTrip(t *testing.T) {
	rng := &mulberry32{a: 42}
	for i := 0; i < 200; i++ {
		p := NewParams().Random(rng)
		s1 := p.ToB58()
		q, err := FromB58(s1)
		if err != nil {
			t.Fatalf("iteration %d: %v", i, err)
		}
		if s2 := q.ToB58(); s2 != s1 {
			t.Fatalf("iteration %d: re-encode changed string: %q -> %q", i, s1, s2)
		}
		if q.WaveType != p.WaveType {
			t.Fatalf("iteration %d: wave type %d -> %d", i, p.WaveType, q.WaveType)
		}
		pf, qf := p.b58FloatFields(), q.b58FloatFields()
		for j := range pf {
			// The encoding truncates to a 23-bit mantissa.
			if diff := math.Abs(*pf[j] - *qf[j]); diff > math.Abs(*pf[j])/(1<<22)+1e-30 {
				t.Fatalf("iteration %d: float %d: %v -> %v", i, j, *pf[j], *qf[j])
			}
		}
	}
}

func TestFromB58Errors(t *testing.T) {
	for _, s := range []string{"", "abc", "0OIl", "111111111111"} {
		if _, err := FromB58(s); err == nil {
			t.Errorf("FromB58(%q): expected error", s)
		}
	}
}

func TestFromB58AcceptsHashAndURL(t *testing.T) {
	p := NewParams().Tone()
	b58 := p.ToB58()
	for _, s := range []string{b58, "#" + b58, "https://sfxr.me/#" + b58} {
		q, err := FromB58(s)
		if err != nil {
			t.Fatalf("FromB58(%q): %v", s, err)
		}
		if q.ToB58() != b58 {
			t.Fatalf("FromB58(%q): round trip mismatch", s)
		}
	}
}

func TestRenderDeterministic(t *testing.T) {
	for _, preset := range Presets() {
		p1, err := Generate(preset, &mulberry32{a: 7})
		if err != nil {
			t.Fatal(err)
		}
		p2, _ := Generate(preset, &mulberry32{a: 7})
		s1 := p1.Render(&mulberry32{a: 99})
		s2 := p2.Render(&mulberry32{a: 99})
		if !bytes.Equal(s1.PCM, s2.PCM) {
			t.Errorf("%s: same seed produced different audio", preset)
		}
		if len(s1.Samples) == 0 {
			t.Errorf("%s: rendered no samples", preset)
		}
	}
}

func TestRenderNilRNG(t *testing.T) {
	for _, preset := range Presets() {
		p, err := Generate(preset, nil)
		if err != nil {
			t.Fatal(err)
		}
		s := p.Render(nil)
		if len(s.Samples) == 0 {
			t.Errorf("%s: rendered no samples", preset)
		}
		if len(s.PCM) != len(s.Samples)*s.BitDepth/8 {
			t.Errorf("%s: PCM/Samples length mismatch", preset)
		}
	}
}

func TestWAVHeader(t *testing.T) {
	p := NewParams().Tone()
	p.SampleSize = 16
	sound := p.Render(nil)
	wav := sound.WAV()

	if string(wav[0:4]) != "RIFF" || string(wav[8:12]) != "WAVE" || string(wav[36:40]) != "data" {
		t.Fatal("bad RIFF structure")
	}
	if got := binary.LittleEndian.Uint32(wav[4:8]); got != uint32(36+len(sound.PCM)) {
		t.Errorf("chunk size = %d, want %d", got, 36+len(sound.PCM))
	}
	if got := binary.LittleEndian.Uint16(wav[22:24]); got != 1 {
		t.Errorf("channels = %d, want 1", got)
	}
	if got := binary.LittleEndian.Uint32(wav[24:28]); got != 44100 {
		t.Errorf("sample rate = %d, want 44100", got)
	}
	if got := binary.LittleEndian.Uint16(wav[34:36]); got != 16 {
		t.Errorf("bits per sample = %d, want 16", got)
	}
	if got := binary.LittleEndian.Uint32(wav[40:44]); got != uint32(len(sound.PCM)) {
		t.Errorf("data size = %d, want %d", got, len(sound.PCM))
	}
	if len(wav) != 44+len(sound.PCM) {
		t.Errorf("wav length = %d, want %d", len(wav), 44+len(sound.PCM))
	}
}

func TestToneDuration(t *testing.T) {
	sound := NewParams().Tone().Render(nil)
	// The tone preset is calibrated to sustain for one second.
	if d := sound.Duration().Seconds(); d < 0.9 || d > 1.2 {
		t.Errorf("tone duration = %v, want ~1s", d)
	}
}

func TestJSONRoundTrip(t *testing.T) {
	p, err := Generate(PresetLaserShoot, &mulberry32{a: 3})
	if err != nil {
		t.Fatal(err)
	}
	data, err := p.JSON()
	if err != nil {
		t.Fatal(err)
	}
	q, err := FromJSON(data)
	if err != nil {
		t.Fatal(err)
	}
	if q.ToB58() != p.ToB58() {
		t.Error("JSON round trip changed parameters")
	}
}
