package gofxr

import "encoding/json"

// Params holds the sound generation parameters. All float parameters are on
// [0,1] unless marked SIGNED, which are on [-1,1]. The JSON encoding matches
// jsfxr's synthdef format, so files exported from https://sfxr.me load
// directly with FromJSON.
type Params struct {
	WaveType WaveType `json:"wave_type"`

	// Envelope
	EnvAttack  float64 `json:"p_env_attack"`  // Attack time
	EnvSustain float64 `json:"p_env_sustain"` // Sustain time
	EnvPunch   float64 `json:"p_env_punch"`   // Sustain punch
	EnvDecay   float64 `json:"p_env_decay"`   // Decay time

	// Tone
	BaseFreq  float64 `json:"p_base_freq"`  // Start frequency
	FreqLimit float64 `json:"p_freq_limit"` // Min frequency cutoff
	FreqRamp  float64 `json:"p_freq_ramp"`  // Slide (SIGNED)
	FreqDramp float64 `json:"p_freq_dramp"` // Delta slide (SIGNED)

	// Vibrato
	VibStrength float64 `json:"p_vib_strength"` // Vibrato depth
	VibSpeed    float64 `json:"p_vib_speed"`    // Vibrato speed

	// Tonal change
	ArpMod   float64 `json:"p_arp_mod"`   // Change amount (SIGNED)
	ArpSpeed float64 `json:"p_arp_speed"` // Change speed

	// Square wave duty (proportion of time signal is high vs. low)
	Duty     float64 `json:"p_duty"`      // Square duty
	DutyRamp float64 `json:"p_duty_ramp"` // Duty sweep (SIGNED)

	// Repeat
	RepeatSpeed float64 `json:"p_repeat_speed"` // Repeat speed

	// Flanger
	PhaOffset float64 `json:"p_pha_offset"` // Flanger offset (SIGNED)
	PhaRamp   float64 `json:"p_pha_ramp"`   // Flanger sweep (SIGNED)

	// Low-pass filter
	LpfFreq      float64 `json:"p_lpf_freq"`      // Low-pass filter cutoff
	LpfRamp      float64 `json:"p_lpf_ramp"`      // Low-pass filter cutoff sweep (SIGNED)
	LpfResonance float64 `json:"p_lpf_resonance"` // Low-pass filter resonance

	// High-pass filter
	HpfFreq float64 `json:"p_hpf_freq"` // High-pass filter cutoff
	HpfRamp float64 `json:"p_hpf_ramp"` // High-pass filter cutoff sweep (SIGNED)

	// Sample parameters
	SoundVol   float64 `json:"sound_vol"`
	SampleRate int     `json:"sample_rate"` // 44100, 22050, 11025 or 5512
	SampleSize int     `json:"sample_size"` // bits per sample: 8 or 16
}

// NewParams returns parameters with the same defaults as jsfxr's Params
// constructor: a short square-wave blip at 44100 Hz, 8-bit.
func NewParams() *Params {
	return &Params{
		WaveType:   Square,
		EnvSustain: 0.3,
		EnvDecay:   0.4,
		BaseFreq:   0.3,
		LpfFreq:    1,
		SoundVol:   0.5,
		SampleRate: 44100,
		SampleSize: 8,
	}
}

// FromJSON parses a jsfxr synthdef JSON object (as exported by sfxr.me).
// Fields absent from the JSON keep the NewParams defaults.
func FromJSON(data []byte) (*Params, error) {
	p := NewParams()
	if err := json.Unmarshal(data, p); err != nil {
		return nil, err
	}
	return p, nil
}

// JSON encodes the parameters as a jsfxr-compatible synthdef object.
func (p *Params) JSON() ([]byte, error) {
	return json.Marshal(p)
}
