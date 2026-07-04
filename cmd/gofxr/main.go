// Command gofxr generates retro game sound effects as WAV files, using the
// same algorithms and formats as jsfxr / https://sfxr.me.
//
// Generate a random sound from a preset:
//
//	gofxr laserShoot
//	gofxr -preset explosion -seed 42 -bits 16 -o boom.wav
//
// Render a sound designed on sfxr.me (paste the share URL or the part
// after the #):
//
//	gofxr 'https://sfxr.me/#111112VS1XvsiWU1qBubMBFbLqrmfSg3sarcTNaHVwybCsBzC72CBsyLBBoBpqAcDBjkjJdB1PhncCe7Ci4ZUxjWWEo6sYqRfTHBirDGdKzGtb'
//	gofxr -json sound.json -o sound.wav
package main

import (
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"strings"

	"github.com/domano/gofxr"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "gofxr:", err)
		os.Exit(1)
	}
}

func run() error {
	preset := flag.String("preset", "", "preset algorithm to generate from")
	b58 := flag.String("b58", "", "base58 sound string or sfxr.me share URL to render")
	jsonFile := flag.String("json", "", "jsfxr JSON synthdef file to render")
	out := flag.String("o", "", "output WAV file (default <preset>.wav or sound.wav)")
	seed := flag.Uint64("seed", 0, "random seed for reproducible generation (default: random)")
	rate := flag.Int("rate", 0, "sample rate override: 44100, 22050, 11025 or 5512")
	bits := flag.Int("bits", 0, "bits per sample override: 8 or 16")
	vol := flag.Float64("vol", -1, "volume override, 0..1")
	printB58 := flag.Bool("print-b58", false, "print the sound's base58 string (usable on sfxr.me)")
	printJSON := flag.Bool("print-json", false, "print the sound's JSON synthdef")
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(),
			"Usage: gofxr [flags] [preset | b58-string | sfxr.me URL]\n\nPresets: %s\n\nFlags:\n",
			presetList())
		flag.PrintDefaults()
	}
	flag.Parse()

	// A single positional argument may name a preset or carry a b58 string.
	if flag.NArg() > 1 {
		return fmt.Errorf("expected at most one positional argument, got %d", flag.NArg())
	}
	if flag.NArg() == 1 {
		arg := flag.Arg(0)
		if isPreset(arg) {
			*preset = arg
		} else {
			*b58 = arg
		}
	}

	sources := 0
	for _, s := range []string{*preset, *b58, *jsonFile} {
		if s != "" {
			sources++
		}
	}
	if sources != 1 {
		flag.Usage()
		return fmt.Errorf("specify exactly one of a preset, -b58 or -json")
	}

	seedGiven := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "seed" {
			seedGiven = true
		}
	})
	if !seedGiven {
		*seed = rand.Uint64()
	}
	rng := rand.New(rand.NewPCG(*seed, 0))

	var p *gofxr.Params
	var err error
	name := "sound"
	switch {
	case *preset != "":
		p, err = gofxr.Generate(gofxr.Preset(*preset), rng)
		name = *preset
	case *b58 != "":
		p, err = gofxr.FromB58(*b58)
	case *jsonFile != "":
		var data []byte
		if data, err = os.ReadFile(*jsonFile); err == nil {
			p, err = gofxr.FromJSON(data)
		}
	}
	if err != nil {
		return err
	}

	if *rate != 0 {
		p.SampleRate = *rate
	}
	if *bits != 0 {
		p.SampleSize = *bits
	}
	if *vol >= 0 {
		p.SoundVol = *vol
	}

	sound := p.Render(rng)

	if *printB58 {
		fmt.Println(p.ToB58())
	}
	if *printJSON {
		data, err := p.JSON()
		if err != nil {
			return err
		}
		fmt.Println(string(data))
	}

	path := *out
	if path == "" {
		path = name + ".wav"
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := sound.WriteWAV(f); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}

	seedNote := ""
	if *preset != "" {
		seedNote = fmt.Sprintf(" (seed %d)", *seed)
	}
	fmt.Printf("%s: %d Hz, %d-bit, %.2fs, %s%s\n",
		path, sound.SampleRate, sound.BitDepth, sound.Duration().Seconds(),
		byteSize(44+len(sound.PCM)), seedNote)
	return nil
}

func presetList() string {
	names := make([]string, len(gofxr.Presets()))
	for i, p := range gofxr.Presets() {
		names[i] = string(p)
	}
	return strings.Join(names, ", ")
}

func isPreset(s string) bool {
	for _, p := range gofxr.Presets() {
		if string(p) == s {
			return true
		}
	}
	return false
}

func byteSize(n int) string {
	if n < 1024 {
		return fmt.Sprintf("%d B", n)
	}
	return fmt.Sprintf("%.1f KiB", float64(n)/1024)
}
