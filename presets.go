package gofxr

import (
	"fmt"
)

// Preset names a randomized sound design algorithm, matching the preset
// names used by jsfxr and sfxr.me.
type Preset string

const (
	PresetPickupCoin Preset = "pickupCoin"
	PresetLaserShoot Preset = "laserShoot"
	PresetExplosion  Preset = "explosion"
	PresetPowerUp    Preset = "powerUp"
	PresetHitHurt    Preset = "hitHurt"
	PresetJump       Preset = "jump"
	PresetBlipSelect Preset = "blipSelect"
	PresetSynth      Preset = "synth"
	PresetTone       Preset = "tone"
	PresetClick      Preset = "click"
	PresetRandom     Preset = "random"
)

// Presets lists all preset algorithms.
func Presets() []Preset {
	return []Preset{
		PresetPickupCoin, PresetLaserShoot, PresetExplosion, PresetPowerUp,
		PresetHitHurt, PresetJump, PresetBlipSelect, PresetSynth,
		PresetTone, PresetClick, PresetRandom,
	}
}

// Generate creates parameters using a named preset, mirroring jsfxr's
// sfxr.generate: volume 0.25, 44100 Hz, 8-bit. A nil rng uses the shared
// math/rand generator.
func Generate(preset Preset, rng RNG) (*Params, error) {
	p := NewParams()
	p.SoundVol = 0.25
	switch preset {
	case PresetPickupCoin:
		p.PickupCoin(rng)
	case PresetLaserShoot:
		p.LaserShoot(rng)
	case PresetExplosion:
		p.Explosion(rng)
	case PresetPowerUp:
		p.PowerUp(rng)
	case PresetHitHurt:
		p.HitHurt(rng)
	case PresetJump:
		p.Jump(rng)
	case PresetBlipSelect:
		p.BlipSelect(rng)
	case PresetSynth:
		p.Synth(rng)
	case PresetTone:
		p.Tone()
	case PresetClick:
		p.Click(rng)
	case PresetRandom:
		p.Random(rng)
	default:
		return nil, fmt.Errorf("gofxr: unknown preset %q", preset)
	}
	return p, nil
}

// PickupCoin randomizes the parameters into a coin/point pickup sound.
func (p *Params) PickupCoin(rng RNG) *Params {
	r := orDefault(rng)
	p.WaveType = Sawtooth
	p.BaseFreq = 0.4 + frnd(r, 0.5)
	p.EnvAttack = 0
	p.EnvSustain = frnd(r, 0.1)
	p.EnvDecay = 0.1 + frnd(r, 0.4)
	p.EnvPunch = 0.3 + frnd(r, 0.3)
	if rnd(r, 1) != 0 {
		p.ArpSpeed = 0.5 + frnd(r, 0.2)
		p.ArpMod = 0.2 + frnd(r, 0.4)
	}
	return p
}

// LaserShoot randomizes the parameters into a laser/shoot sound.
func (p *Params) LaserShoot(rng RNG) *Params {
	r := orDefault(rng)
	p.WaveType = WaveType(rnd(r, 2))
	if p.WaveType == Sine && rnd(r, 1) != 0 {
		p.WaveType = WaveType(rnd(r, 1))
	}
	if rnd(r, 2) == 0 {
		p.BaseFreq = 0.3 + frnd(r, 0.6)
		p.FreqLimit = frnd(r, 0.1)
		p.FreqRamp = -0.35 - frnd(r, 0.3)
	} else {
		p.BaseFreq = 0.5 + frnd(r, 0.5)
		p.FreqLimit = p.BaseFreq - 0.2 - frnd(r, 0.6)
		if p.FreqLimit < 0.2 {
			p.FreqLimit = 0.2
		}
		p.FreqRamp = -0.15 - frnd(r, 0.2)
	}
	if p.WaveType == Sawtooth {
		p.Duty = 1
	}
	if rnd(r, 1) != 0 {
		p.Duty = frnd(r, 0.5)
		p.DutyRamp = frnd(r, 0.2)
	} else {
		p.Duty = 0.4 + frnd(r, 0.5)
		p.DutyRamp = -frnd(r, 0.7)
	}
	p.EnvAttack = 0
	p.EnvSustain = 0.1 + frnd(r, 0.2)
	p.EnvDecay = frnd(r, 0.4)
	if rnd(r, 1) != 0 {
		p.EnvPunch = frnd(r, 0.3)
	}
	if rnd(r, 2) == 0 {
		p.PhaOffset = frnd(r, 0.2)
		p.PhaRamp = -frnd(r, 0.2)
	}
	p.HpfFreq = frnd(r, 0.3)
	return p
}

// Explosion randomizes the parameters into an explosion sound.
func (p *Params) Explosion(rng RNG) *Params {
	r := orDefault(rng)
	p.WaveType = Noise
	if rnd(r, 1) != 0 {
		p.BaseFreq = sqr(0.1 + frnd(r, 0.4))
		p.FreqRamp = -0.1 + frnd(r, 0.4)
	} else {
		p.BaseFreq = sqr(0.2 + frnd(r, 0.7))
		p.FreqRamp = -0.2 - frnd(r, 0.2)
	}
	if rnd(r, 4) == 0 {
		p.FreqRamp = 0
	}
	if rnd(r, 2) == 0 {
		p.RepeatSpeed = 0.3 + frnd(r, 0.5)
	}
	p.EnvAttack = 0
	p.EnvSustain = 0.1 + frnd(r, 0.3)
	p.EnvDecay = frnd(r, 0.5)
	if rnd(r, 1) != 0 {
		p.PhaOffset = -0.3 + frnd(r, 0.9)
		p.PhaRamp = -frnd(r, 0.3)
	}
	p.EnvPunch = 0.2 + frnd(r, 0.6)
	if rnd(r, 1) != 0 {
		p.VibStrength = frnd(r, 0.7)
		p.VibSpeed = frnd(r, 0.6)
	}
	if rnd(r, 2) == 0 {
		p.ArpSpeed = 0.6 + frnd(r, 0.3)
		p.ArpMod = 0.8 - frnd(r, 1.6)
	}
	return p
}

// PowerUp randomizes the parameters into a power-up sound.
func (p *Params) PowerUp(rng RNG) *Params {
	r := orDefault(rng)
	if rnd(r, 1) != 0 {
		p.WaveType = Sawtooth
		p.Duty = 1
	} else {
		p.Duty = frnd(r, 0.6)
	}
	p.BaseFreq = 0.2 + frnd(r, 0.3)
	if rnd(r, 1) != 0 {
		p.FreqRamp = 0.1 + frnd(r, 0.4)
		p.RepeatSpeed = 0.4 + frnd(r, 0.4)
	} else {
		p.FreqRamp = 0.05 + frnd(r, 0.2)
		if rnd(r, 1) != 0 {
			p.VibStrength = frnd(r, 0.7)
			p.VibSpeed = frnd(r, 0.6)
		}
	}
	p.EnvAttack = 0
	p.EnvSustain = frnd(r, 0.4)
	p.EnvDecay = 0.1 + frnd(r, 0.4)
	return p
}

// HitHurt randomizes the parameters into a hit/hurt sound.
func (p *Params) HitHurt(rng RNG) *Params {
	r := orDefault(rng)
	p.WaveType = WaveType(rnd(r, 2))
	if p.WaveType == Sine {
		p.WaveType = Noise
	}
	if p.WaveType == Square {
		p.Duty = frnd(r, 0.6)
	}
	if p.WaveType == Sawtooth {
		p.Duty = 1
	}
	p.BaseFreq = 0.2 + frnd(r, 0.6)
	p.FreqRamp = -0.3 - frnd(r, 0.4)
	p.EnvAttack = 0
	p.EnvSustain = frnd(r, 0.1)
	p.EnvDecay = 0.1 + frnd(r, 0.2)
	if rnd(r, 1) != 0 {
		p.HpfFreq = frnd(r, 0.3)
	}
	return p
}

// Jump randomizes the parameters into a jump sound.
func (p *Params) Jump(rng RNG) *Params {
	r := orDefault(rng)
	p.WaveType = Square
	p.Duty = frnd(r, 0.6)
	p.BaseFreq = 0.3 + frnd(r, 0.3)
	p.FreqRamp = 0.1 + frnd(r, 0.2)
	p.EnvAttack = 0
	p.EnvSustain = 0.1 + frnd(r, 0.3)
	p.EnvDecay = 0.1 + frnd(r, 0.2)
	if rnd(r, 1) != 0 {
		p.HpfFreq = frnd(r, 0.3)
	}
	if rnd(r, 1) != 0 {
		p.LpfFreq = 1 - frnd(r, 0.6)
	}
	return p
}

// BlipSelect randomizes the parameters into a blip/menu selection sound.
func (p *Params) BlipSelect(rng RNG) *Params {
	r := orDefault(rng)
	p.WaveType = WaveType(rnd(r, 1))
	if p.WaveType == Square {
		p.Duty = frnd(r, 0.6)
	} else {
		p.Duty = 1
	}
	p.BaseFreq = 0.2 + frnd(r, 0.4)
	p.EnvAttack = 0
	p.EnvSustain = 0.1 + frnd(r, 0.1)
	p.EnvDecay = frnd(r, 0.2)
	p.HpfFreq = 0.1
	return p
}

// Synth randomizes the parameters into a synth note.
func (p *Params) Synth(rng RNG) *Params {
	r := orDefault(rng)
	p.WaveType = WaveType(rnd(r, 1))
	p.BaseFreq = [3]float64{0.2723171360931539, 0.19255692561524382, 0.13615778746815113}[rnd(r, 2)]
	if rnd(r, 4) > 3 {
		p.EnvAttack = frnd(r, 0.5)
	} else {
		p.EnvAttack = 0
	}
	p.EnvSustain = frnd(r, 1)
	p.EnvPunch = frnd(r, 1)
	p.EnvDecay = frnd(r, 0.9) + 0.1
	p.ArpMod = [7]float64{0, 0, 0, 0, -0.3162, 0.7454, 0.7454}[rnd(r, 6)]
	p.ArpSpeed = frnd(r, 0.5) + 0.4
	p.Duty = frnd(r, 1)
	if rnd(r, 2) == 2 {
		p.DutyRamp = frnd(r, 1)
	} else {
		p.DutyRamp = 0
	}
	// jsfxr evaluates both candidate values before picking one, so both
	// frnd calls happen regardless of the outcome. Preserved for RNG
	// stream compatibility.
	lpfChoices := [2]float64{1, float64(0.9*frnd(r, 1)*frnd(r, 1)) + 0.1}
	p.LpfFreq = lpfChoices[rnd(r, 1)]
	p.LpfRamp = rndr(r, -1, 1)
	p.LpfResonance = frnd(r, 1)
	if rnd(r, 3) == 3 {
		p.HpfFreq = frnd(r, 1)
	} else {
		p.HpfFreq = 0
	}
	if rnd(r, 3) == 3 {
		p.HpfRamp = frnd(r, 1)
	} else {
		p.HpfRamp = 0
	}
	return p
}

// Tone sets the parameters to a one-second 440 Hz sine tone. It is the only
// preset that is deterministic.
func (p *Params) Tone() *Params {
	p.WaveType = Sine
	p.BaseFreq = 0.35173364 // 440 Hz
	p.EnvAttack = 0
	p.EnvSustain = 0.6641 // 1 sec
	p.EnvDecay = 0
	p.EnvPunch = 0
	return p
}

// Click randomizes the parameters into a short click, built on top of the
// Explosion or HitHurt presets.
func (p *Params) Click(rng RNG) *Params {
	r := orDefault(rng)
	if rnd(r, 1) == 0 {
		p.Explosion(r)
	} else {
		p.HitHurt(r)
	}
	if rnd(r, 1) != 0 {
		p.FreqRamp = -0.5 + frnd(r, 1.0)
	}
	if rnd(r, 1) != 0 {
		p.EnvSustain = (frnd(r, 0.4) + 0.2) * p.EnvSustain
		p.EnvDecay = (frnd(r, 0.4) + 0.2) * p.EnvDecay
	}
	if rnd(r, 3) == 0 {
		p.EnvAttack = frnd(r, 0.3)
	}
	p.BaseFreq = 1 - frnd(r, 0.25)
	p.HpfFreq = 1 - frnd(r, 0.1)
	return p
}

// Random fully randomizes the parameters.
func (p *Params) Random(rng RNG) *Params {
	r := orDefault(rng)
	p.WaveType = WaveType(rnd(r, 3))
	if rnd(r, 1) != 0 {
		p.BaseFreq = cube(frnd(r, 2)-1) + 0.5
	} else {
		p.BaseFreq = sqr(frnd(r, 1))
	}
	p.FreqLimit = 0
	p.FreqRamp = jsPow(frnd(r, 2)-1, 5)
	if p.BaseFreq > 0.7 && p.FreqRamp > 0.2 {
		p.FreqRamp = -p.FreqRamp
	}
	if p.BaseFreq < 0.2 && p.FreqRamp < -0.05 {
		p.FreqRamp = -p.FreqRamp
	}
	p.FreqDramp = jsPow(frnd(r, 2)-1, 3)
	p.Duty = frnd(r, 2) - 1
	p.DutyRamp = jsPow(frnd(r, 2)-1, 3)
	p.VibStrength = jsPow(frnd(r, 2)-1, 3)
	p.VibSpeed = rndr(r, -1, 1)
	p.EnvAttack = cube(rndr(r, -1, 1))
	p.EnvSustain = sqr(rndr(r, -1, 1))
	p.EnvDecay = rndr(r, -1, 1)
	p.EnvPunch = jsPow(frnd(r, 0.8), 2)
	if p.EnvAttack+p.EnvSustain+p.EnvDecay < 0.2 {
		p.EnvSustain += 0.2 + frnd(r, 0.3)
		p.EnvDecay += 0.2 + frnd(r, 0.3)
	}
	p.LpfResonance = rndr(r, -1, 1)
	p.LpfFreq = 1 - jsPow(frnd(r, 1), 3)
	p.LpfRamp = jsPow(frnd(r, 2)-1, 3)
	if p.LpfFreq < 0.1 && p.LpfRamp < -0.05 {
		p.LpfRamp = -p.LpfRamp
	}
	p.HpfFreq = jsPow(frnd(r, 1), 5)
	p.HpfRamp = jsPow(frnd(r, 2)-1, 5)
	p.PhaOffset = jsPow(frnd(r, 2)-1, 3)
	p.PhaRamp = jsPow(frnd(r, 2)-1, 3)
	p.RepeatSpeed = frnd(r, 2) - 1
	p.ArpSpeed = frnd(r, 2) - 1
	p.ArpMod = frnd(r, 2) - 1
	return p
}

// Mutate randomly nudges each parameter by up to ±0.05 with 50% probability,
// like jsfxr's mutate. (jsfxr also touches an unused, never-serialized
// p_vib_delay field; that has no audible effect and is omitted here.)
func (p *Params) Mutate(rng RNG) *Params {
	r := orDefault(rng)
	fields := []*float64{
		&p.BaseFreq, &p.FreqRamp, &p.FreqDramp, &p.Duty, &p.DutyRamp,
		&p.VibStrength, &p.VibSpeed,
	}
	for _, f := range fields {
		if rnd(r, 1) != 0 {
			*f += frnd(r, 0.1) - 0.05
		}
	}
	// p_vib_delay would be mutated here in jsfxr.
	if rnd(r, 1) != 0 {
		_ = frnd(r, 0.1) // keep the RNG stream aligned with jsfxr
	}
	fields = []*float64{
		&p.EnvAttack, &p.EnvSustain, &p.EnvDecay, &p.EnvPunch,
		&p.LpfResonance, &p.LpfFreq, &p.LpfRamp, &p.HpfFreq, &p.HpfRamp,
		&p.PhaOffset, &p.PhaRamp, &p.RepeatSpeed, &p.ArpSpeed, &p.ArpMod,
	}
	for _, f := range fields {
		if rnd(r, 1) != 0 {
			*f += frnd(r, 0.1) - 0.05
		}
	}
	return p
}

// The float64 conversions are fusion barriers; see gofxr.go.
func sqr(x float64) float64  { return float64(x * x) }
func cube(x float64) float64 { return float64(x * x * x) }
