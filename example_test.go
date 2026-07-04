package gofxr_test

import (
	"fmt"
	"math/rand/v2"
	"os"

	"github.com/domano/gofxr"
)

// The tone preset is deterministic: a one-second 440 Hz sine.
func ExampleParams_Render() {
	sound := gofxr.NewParams().Tone().Render(nil)
	fmt.Println(sound.SampleRate, sound.BitDepth, len(sound.Samples))
	// Output: 44100 8 44104
}

// Generate a random coin sound and write it to a WAV file. Seeding the RNG
// makes the sound reproducible across runs.
func ExampleGenerate() {
	rng := rand.New(rand.NewPCG(42, 0))
	params, err := gofxr.Generate(gofxr.PresetPickupCoin, rng)
	if err != nil {
		panic(err)
	}
	params.SampleSize = 16

	f, err := os.CreateTemp("", "coin-*.wav")
	if err != nil {
		panic(err)
	}
	defer os.Remove(f.Name())
	defer f.Close()

	if err := params.Render(rng).WriteWAV(f); err != nil {
		panic(err)
	}
}

// Render a sound designed on https://sfxr.me by pasting its share URL.
func ExampleFromB58() {
	params, err := gofxr.FromB58("https://sfxr.me/#34T6Pknn6QP7YJBMdYAFzZHibZojmNg4iwGuSayTBZuHpEKgakmZq8mD9LSKHrE8GN9988sAmVMxvFZgkeFaUCr5XV7bv3YTnZyWHMAbZeArr84YxA7Vhf5xB")
	if err != nil {
		panic(err)
	}
	sound := params.Render(nil)
	fmt.Println(sound.SampleRate)
	// Output: 44100
}
