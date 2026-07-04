// Package gofxr generates retro game sound effects. It is a Go port of
// jsfxr (https://github.com/chr15m/jsfxr), which is itself a port of
// DrPetter's sfxr. Sounds are described by a Params struct, which can be
// randomized with preset algorithms (PickupCoin, LaserShoot, Explosion, ...),
// serialized to/from the base58 format used by https://sfxr.me share URLs,
// and rendered to raw PCM or WAV.
//
// The port is faithful to jsfxr: identical parameters produce identical
// audio, and base58 strings are interchangeable between the two libraries.
package gofxr

import "math/rand/v2"

// WaveType selects the oscillator shape.
type WaveType int

const (
	Square   WaveType = 0
	Sawtooth WaveType = 1
	Sine     WaveType = 2
	Noise    WaveType = 3
)

// RNG is the source of randomness used by the preset generators and by
// noise-wave synthesis. *rand.Rand from math/rand/v2 satisfies it. Passing a
// nil RNG to any function in this package uses the shared math/rand/v2
// generator; pass a seeded source for reproducible sounds.
type RNG interface {
	Float64() float64
}

type defaultRNG struct{}

func (defaultRNG) Float64() float64 { return rand.Float64() }

func orDefault(rng RNG) RNG {
	if rng == nil {
		return defaultRNG{}
	}
	return rng
}

// The float64 conversions in the helpers below (and throughout the
// synthesis code) are fusion barriers: without them the compiler may
// combine a multiplication and an addition into a single fused
// multiply-add, which rounds differently from JavaScript's
// one-rounding-per-operation arithmetic and would break bit-exact
// compatibility with jsfxr.

// frnd returns a random float in [0, n), like jsfxr's frnd.
func frnd(rng RNG, n float64) float64 { return float64(rng.Float64() * n) }

// rndr returns a random float in [from, to), like jsfxr's rndr.
func rndr(rng RNG, from, to float64) float64 { return float64(rng.Float64()*(to-from)) + from }

// rnd returns a random int in [0, max], like jsfxr's rnd.
func rnd(rng RNG, max int) int { return int(rng.Float64() * float64(max+1)) }
