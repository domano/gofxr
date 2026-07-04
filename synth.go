package gofxr

import (
	"fmt"
	"math"
	"time"
)

const oversampling = 8

// Sound is rendered audio: a single mono channel both as normalized floats
// and as quantized PCM.
type Sound struct {
	SampleRate int
	BitDepth   int // bits per sample in PCM: 8 or 16

	// Samples holds the normalized floating point samples. Values are
	// nominally in [-1, 1] but can exceed it; clipping is only applied
	// during PCM quantization.
	Samples []float64

	// PCM holds the quantized samples: unsigned bytes for BitDepth 8,
	// signed little-endian for BitDepth 16.
	PCM []byte

	// Clipped counts the samples that were clamped during quantization.
	Clipped int
}

// Duration returns the length of the sound.
func (s *Sound) Duration() time.Duration {
	return time.Duration(float64(len(s.Samples)) / float64(s.SampleRate) * float64(time.Second))
}

// Render synthesizes the sound described by the parameters. The rng is only
// consumed by the Noise wave type (and a fixed 32 draws of priming that
// jsfxr performs for every wave type); a nil rng uses the shared math/rand
// generator. Render does not modify p and may be called repeatedly.
//
// It panics if p.WaveType is not one of the four defined shapes, matching
// jsfxr's throw.
func (p *Params) Render(rng RNG) *Sound {
	if p.WaveType < Square || p.WaveType > Noise {
		panic(fmt.Sprintf("gofxr: bad wave type: %d", p.WaveType))
	}
	s := &synth{p: p}
	s.init()
	return s.render(orDefault(rng))
}

// synth carries the mutable synthesis state, mirroring jsfxr's SoundEffect.
type synth struct {
	p *Params

	// set by init
	fltw, fltwD         float64
	fltdmp              float64
	flthp, flthpD       float64
	enableLowPassFilter bool
	vibratoSpeed        float64
	vibratoAmplitude    float64
	envelopeLength      [3]int
	envelopePunch       float64
	flangerOffset       float64
	flangerOffsetSlide  float64
	repeatTime          int
	gain                float64

	// set by initForRepeat
	elapsedSinceRepeat    int
	period                float64
	periodMax             float64
	enableFrequencyCutoff bool
	periodMult            float64
	periodMultSlide       float64
	dutyCycle             float64
	dutyCycleSlide        float64
	arpeggioMultiplier    float64
	arpeggioTime          int
}

// init and the rendering below use float64 conversions as fusion barriers;
// see gofxr.go.
func (s *synth) init() {
	ps := s.p
	s.initForRepeat()

	// Filter
	s.fltw = float64(jsPow(ps.LpfFreq, 3) * 0.1)
	s.enableLowPassFilter = ps.LpfFreq != 1
	s.fltwD = 1 + float64(ps.LpfRamp*0.0001)
	s.fltdmp = 5 / (1 + float64(jsPow(ps.LpfResonance, 2)*20)) * (0.01 + s.fltw)
	if s.fltdmp > 0.8 {
		s.fltdmp = 0.8
	}
	s.flthp = float64(jsPow(ps.HpfFreq, 2) * 0.1)
	s.flthpD = 1 + float64(ps.HpfRamp*0.0003)

	// Vibrato
	s.vibratoSpeed = float64(jsPow(ps.VibSpeed, 2) * 0.01)
	s.vibratoAmplitude = ps.VibStrength * 0.5

	// Envelope
	s.envelopeLength = [3]int{
		int(math.Floor(ps.EnvAttack * ps.EnvAttack * 100000)),
		int(math.Floor(ps.EnvSustain * ps.EnvSustain * 100000)),
		int(math.Floor(ps.EnvDecay * ps.EnvDecay * 100000)),
	}
	s.envelopePunch = ps.EnvPunch

	// Flanger
	s.flangerOffset = float64(jsPow(ps.PhaOffset, 2) * 1020)
	if ps.PhaOffset < 0 {
		s.flangerOffset = -s.flangerOffset
	}
	s.flangerOffsetSlide = jsPow(ps.PhaRamp, 2)
	if ps.PhaRamp < 0 {
		s.flangerOffsetSlide = -s.flangerOffsetSlide
	}

	// Repeat
	s.repeatTime = int(math.Floor(float64(jsPow(1-ps.RepeatSpeed, 2)*20000) + 32))
	if ps.RepeatSpeed == 0 {
		s.repeatTime = 0
	}

	s.gain = jsExp(ps.SoundVol) - 1
}

func (s *synth) initForRepeat() {
	ps := s.p
	s.elapsedSinceRepeat = 0

	s.period = 100 / (float64(ps.BaseFreq*ps.BaseFreq) + 0.001)
	s.periodMax = 100 / (float64(ps.FreqLimit*ps.FreqLimit) + 0.001)
	s.enableFrequencyCutoff = ps.FreqLimit > 0
	s.periodMult = 1 - float64(jsPow(ps.FreqRamp, 3)*0.01)
	s.periodMultSlide = -float64(jsPow(ps.FreqDramp, 3) * 0.000001)

	s.dutyCycle = 0.5 - float64(ps.Duty*0.5)
	s.dutyCycleSlide = -float64(ps.DutyRamp * 0.00005)

	if ps.ArpMod >= 0 {
		s.arpeggioMultiplier = 1 - float64(jsPow(ps.ArpMod, 2)*0.9)
	} else {
		s.arpeggioMultiplier = 1 + float64(jsPow(ps.ArpMod, 2)*10)
	}
	s.arpeggioTime = int(math.Floor(float64(jsPow(1-ps.ArpSpeed, 2)*20000) + 32))
	if ps.ArpSpeed == 1 {
		s.arpeggioTime = 0
	}
}

// render is a direct port of jsfxr's SoundEffect.getRawBuffer.
func (s *synth) render(rng RNG) *Sound {
	var fltp, fltdp, fltphp float64

	var noiseBuffer [32]float64
	for i := range noiseBuffer {
		noiseBuffer[i] = rng.Float64()*2 - 1
	}

	envelopeStage := 0
	envelopeElapsed := 0

	vibratoPhase := 0.0

	phase := 0
	ipp := 0
	var flangerBuffer [1024]float64

	numClipped := 0

	var pcm []byte
	var normalized []float64

	sampleSum := 0.0
	numSummed := 0
	summands := 44100 / s.p.SampleRate
	if summands < 1 {
		// jsfxr divides by zero for sample rates above 44100; produce
		// unresampled output instead.
		summands = 1
	}

	waveShape := s.p.WaveType

	for t := 0; ; t++ {
		// Repeats
		if s.repeatTime != 0 {
			s.elapsedSinceRepeat++
			if s.elapsedSinceRepeat >= s.repeatTime {
				s.initForRepeat()
			}
		}

		// Arpeggio (single)
		if s.arpeggioTime != 0 && t >= s.arpeggioTime {
			s.arpeggioTime = 0
			s.period *= s.arpeggioMultiplier
		}

		// Frequency slide, and frequency slide slide!
		s.periodMult += s.periodMultSlide
		s.period *= s.periodMult
		if s.period > s.periodMax {
			s.period = s.periodMax
			if s.enableFrequencyCutoff {
				break
			}
		}

		// Vibrato
		rfperiod := s.period
		if s.vibratoAmplitude > 0 {
			vibratoPhase += s.vibratoSpeed
			rfperiod = s.period * (1 + float64(jsSin(vibratoPhase)*s.vibratoAmplitude))
		}
		iperiod := int(math.Floor(rfperiod))
		if iperiod < oversampling {
			iperiod = oversampling
		}

		// Square wave duty cycle
		s.dutyCycle += s.dutyCycleSlide
		if s.dutyCycle < 0 {
			s.dutyCycle = 0
		}
		if s.dutyCycle > 0.5 {
			s.dutyCycle = 0.5
		}

		// Volume envelope
		envelopeElapsed++
		if envelopeElapsed > s.envelopeLength[envelopeStage] {
			envelopeElapsed = 0
			envelopeStage++
			if envelopeStage > 2 {
				break
			}
		}
		var envVol float64
		envf := float64(envelopeElapsed) / float64(s.envelopeLength[envelopeStage])
		switch envelopeStage {
		case 0: // Attack
			envVol = envf
		case 1: // Sustain
			envVol = 1 + float64((1-envf)*2*s.envelopePunch)
		default: // Decay
			envVol = 1 - envf
		}

		// Flanger step
		s.flangerOffset += s.flangerOffsetSlide
		iphase := int(math.Abs(math.Floor(s.flangerOffset)))
		if iphase > 1023 {
			iphase = 1023
		}

		if s.flthpD != 0 {
			s.flthp *= s.flthpD
			if s.flthp < 0.00001 {
				s.flthp = 0.00001
			}
			if s.flthp > 0.1 {
				s.flthp = 0.1
			}
		}

		// 8x oversampling
		sample := 0.0
		for si := 0; si < oversampling; si++ {
			subSample := 0.0
			phase++
			if phase >= iperiod {
				phase %= iperiod
				if waveShape == Noise {
					for i := range noiseBuffer {
						noiseBuffer[i] = rng.Float64()*2 - 1
					}
				}
			}

			// Base waveform
			fp := float64(phase) / float64(iperiod)
			switch waveShape {
			case Square:
				if fp < s.dutyCycle {
					subSample = 0.5
				} else {
					subSample = -0.5
				}
			case Sawtooth:
				if fp < s.dutyCycle {
					subSample = -1 + 2*fp/s.dutyCycle
				} else {
					subSample = 1 - 2*(fp-s.dutyCycle)/(1-s.dutyCycle)
				}
			case Sine:
				subSample = jsSin(fp * 2 * math.Pi)
			case Noise:
				subSample = noiseBuffer[phase*32/iperiod]
			}

			// Low-pass filter
			pp := fltp
			s.fltw *= s.fltwD
			if s.fltw < 0 {
				s.fltw = 0
			}
			if s.fltw > 0.1 {
				s.fltw = 0.1
			}
			if s.enableLowPassFilter {
				fltdp += float64((subSample - fltp) * s.fltw)
				fltdp -= float64(fltdp * s.fltdmp)
			} else {
				fltp = subSample
				fltdp = 0
			}
			fltp += fltdp

			// High-pass filter
			fltphp += fltp - pp
			fltphp -= float64(fltphp * s.flthp)
			subSample = fltphp

			// Flanger
			flangerBuffer[ipp&1023] = subSample
			subSample += flangerBuffer[(ipp-iphase+1024)&1023]
			ipp = (ipp + 1) & 1023

			// final accumulation and envelope application
			sample += float64(subSample * envVol)
		}

		// Accumulate samples appropriately for sample rate
		sampleSum += sample
		numSummed++
		if numSummed >= summands {
			numSummed = 0
			sample = sampleSum / float64(summands)
			sampleSum = 0
		} else {
			continue
		}

		sample = sample / oversampling
		sample = float64(sample * s.gain)

		normalized = append(normalized, sample)

		if s.p.SampleSize == 8 {
			// Rescale [-1, 1) to [0, 256)
			q := math.Floor((sample + 1) * 128)
			if q > 255 {
				q = 255
				numClipped++
			} else if q < 0 {
				q = 0
				numClipped++
			}
			if math.IsNaN(q) {
				q = 0 // matches jsfxr, where NaN & 0xFF is 0
			}
			pcm = append(pcm, byte(q))
		} else {
			// Rescale [-1, 1) to [-32768, 32768)
			q := math.Floor(sample * (1 << 15))
			if q >= 1<<15 {
				q = 1<<15 - 1
				numClipped++
			} else if q < -(1 << 15) {
				q = -(1 << 15)
				numClipped++
			}
			if math.IsNaN(q) {
				q = 0
			}
			v := int32(q)
			pcm = append(pcm, byte(v), byte(v>>8))
		}
	}

	return &Sound{
		SampleRate: s.p.SampleRate,
		BitDepth:   s.p.SampleSize,
		Samples:    normalized,
		PCM:        pcm,
		Clipped:    numClipped,
	}
}
