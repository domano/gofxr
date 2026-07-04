package gofxr

import (
	"fmt"
	"math"
	"strings"
)

// The base58 sound format, shared with jsfxr and sfxr.me URLs: one byte of
// wave type followed by 22 little-endian float32 parameters in a fixed
// order, base58-encoded with the Bitcoin alphabet. sound_vol, sample_rate
// and sample_size are not part of the encoding and keep their defaults on
// decode.

const b58Alphabet = "123456789ABCDEFGHJKLMNPQRSTUVWXYZabcdefghijkmnopqrstuvwxyz"

const b58ByteLen = 1 + 22*4

// b58FloatFields returns pointers to the float parameters in jsfxr's
// params_order (wave_type excluded).
func (p *Params) b58FloatFields() [22]*float64 {
	return [22]*float64{
		&p.EnvAttack, &p.EnvSustain, &p.EnvPunch, &p.EnvDecay,
		&p.BaseFreq, &p.FreqLimit, &p.FreqRamp, &p.FreqDramp,
		&p.VibStrength, &p.VibSpeed,
		&p.ArpMod, &p.ArpSpeed,
		&p.Duty, &p.DutyRamp,
		&p.RepeatSpeed,
		&p.PhaOffset, &p.PhaRamp,
		&p.LpfFreq, &p.LpfRamp, &p.LpfResonance,
		&p.HpfFreq, &p.HpfRamp,
	}
}

// ToB58 encodes the parameters as a base58 string compatible with jsfxr and
// https://sfxr.me share URLs (the part after the #).
func (p *Params) ToB58() string {
	buf := make([]byte, 0, b58ByteLen)
	buf = append(buf, byte(p.WaveType))
	for _, f := range p.b58FloatFields() {
		bits := floatToBits(*f)
		buf = append(buf, byte(bits), byte(bits>>8), byte(bits>>16), byte(bits>>24))
	}
	return base58Encode(buf)
}

// FromB58 decodes a jsfxr/sfxr.me base58 sound string. A leading "#" (or a
// full sfxr.me URL) is accepted. Parameters not covered by the encoding
// (volume, sample rate, sample size) get the NewParams defaults.
func FromB58(s string) (*Params, error) {
	if i := strings.Index(s, "#"); i >= 0 {
		s = s[i+1:]
	}
	decoded, err := base58Decode(s)
	if err != nil {
		return nil, err
	}
	if len(decoded) != b58ByteLen {
		return nil, fmt.Errorf("gofxr: invalid b58 sound: got %d bytes, want %d", len(decoded), b58ByteLen)
	}
	if decoded[0] > byte(Noise) {
		return nil, fmt.Errorf("gofxr: invalid b58 sound: bad wave type %d", decoded[0])
	}
	p := NewParams()
	p.WaveType = WaveType(decoded[0])
	for i, f := range p.b58FloatFields() {
		off := i*4 + 1
		bits := uint32(decoded[off]) | uint32(decoded[off+1])<<8 |
			uint32(decoded[off+2])<<16 | uint32(decoded[off+3])<<24
		*f = bitsToFloat(bits)
	}
	return p, nil
}

// floatToBits converts a float to IEEE 754 single-precision bits using the
// same algorithm as jsfxr's floatToNumber. It truncates the mantissa instead
// of rounding to nearest, so results can differ from math.Float32bits by one
// ulp; the jsfxr behavior is kept so encoded strings match byte-for-byte.
func floatToBits(f float64) uint32 {
	if math.IsNaN(f) {
		return assembleFloat(0, 0xFF, 0x1337)
	}
	var sign uint32
	if f < 0 {
		sign = 1
	}
	f = math.Abs(f)
	if f == 0 {
		return assembleFloat(sign, 0, 0)
	}
	exponent := math.Floor(jsLog(f) / math.Ln2)
	if exponent > 127 || exponent < -126 {
		return assembleFloat(sign, 0xFF, 0)
	}
	mantissa := f / jsPow(2, exponent)
	return assembleFloat(sign, uint32(exponent)+127, uint32(int64(mantissa*(1<<23)))&0x7FFFFF)
}

func assembleFloat(sign, exponent, mantissa uint32) uint32 {
	return sign<<31 | exponent<<23 | mantissa
}

// bitsToFloat is the inverse of floatToBits, ported from jsfxr's
// numberToFloat.
func bitsToFloat(bits uint32) float64 {
	sign := 1.0
	if bits&0x80000000 != 0 {
		sign = -1
	}
	exponent := int(bits>>23&0xFF) - 127
	significand := float64(bits & 0x7FFFFF)

	if exponent == 128 {
		if significand != 0 {
			return math.NaN()
		}
		return sign * math.Inf(1)
	}
	if exponent == -127 {
		if significand == 0 {
			return sign * 0
		}
		exponent = -126
		significand /= 1 << 22
	} else {
		significand = (significand + 1<<23) / (1 << 23)
	}
	return sign * significand * jsPow(2, float64(exponent))
}

func base58Encode(input []byte) string {
	zeros := 0
	for zeros < len(input) && input[zeros] == 0 {
		zeros++
	}
	// digits holds the base58 number little-endian; each input byte does
	// digits = digits*256 + byte.
	var digits []byte
	for _, c := range input {
		carry := int(c)
		for j := range digits {
			n := int(digits[j])*256 + carry
			digits[j] = byte(n % 58)
			carry = n / 58
		}
		for carry > 0 {
			digits = append(digits, byte(carry%58))
			carry /= 58
		}
	}
	var b strings.Builder
	b.Grow(zeros + len(digits))
	for i := 0; i < zeros; i++ {
		b.WriteByte('1')
	}
	for i := len(digits) - 1; i >= 0; i-- {
		b.WriteByte(b58Alphabet[digits[i]])
	}
	return b.String()
}

func base58Decode(s string) ([]byte, error) {
	zeros := 0
	for zeros < len(s) && s[zeros] == '1' {
		zeros++
	}
	var digits []byte // base 256, little-endian
	for i := 0; i < len(s); i++ {
		c := strings.IndexByte(b58Alphabet, s[i])
		if c < 0 {
			return nil, fmt.Errorf("gofxr: invalid base58 character %q", s[i])
		}
		carry := c
		for j := range digits {
			n := int(digits[j])*58 + carry
			digits[j] = byte(n % 256)
			carry = n >> 8
		}
		for carry > 0 {
			digits = append(digits, byte(carry%256))
			carry >>= 8
		}
	}
	out := make([]byte, 0, zeros+len(digits))
	for i := 0; i < zeros; i++ {
		out = append(out, 0)
	}
	for i := len(digits) - 1; i >= 0; i-- {
		out = append(out, digits[i])
	}
	return out, nil
}
