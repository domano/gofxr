#!/usr/bin/env node
// Generates golden fixtures for the Go port by running the real jsfxr code
// with Math.random replaced by a seeded mulberry32 PRNG (which the Go tests
// replicate exactly).
//
// Requires a jsfxr checkout next to this script:
//
//   git clone https://github.com/chr15m/jsfxr testdata/jsfxr
//   node testdata/gen_fixtures.js testdata/jsfxr_fixtures.json
const path = require("path");
const fs = require("fs");
const j = require(path.join(__dirname, "jsfxr", "sfxr.js"));

function mulberry32(seed) {
  let a = seed | 0;
  return function () {
    a = (a + 0x6d2b79f5) | 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

const realRandom = Math.random;

const PARAM_KEYS = [
  "wave_type",
  "p_env_attack", "p_env_sustain", "p_env_punch", "p_env_decay",
  "p_base_freq", "p_freq_limit", "p_freq_ramp", "p_freq_dramp",
  "p_vib_strength", "p_vib_speed",
  "p_arp_mod", "p_arp_speed",
  "p_duty", "p_duty_ramp",
  "p_repeat_speed",
  "p_pha_offset", "p_pha_ramp",
  "p_lpf_freq", "p_lpf_ramp", "p_lpf_resonance",
  "p_hpf_freq", "p_hpf_ramp",
  "sound_vol", "sample_rate", "sample_size",
];

function paramsToObj(p) {
  const o = {};
  for (const k of PARAM_KEYS) o[k] = p[k];
  return o;
}

const presets = [
  "pickupCoin", "laserShoot", "explosion", "powerUp", "hitHurt",
  "jump", "blipSelect", "synth", "tone", "click", "random",
];

const fixtures = { rng: [], presets: [], sounds: [], mutate: [] };

// First outputs of mulberry32(1), to cross-check the Go implementation.
{
  const r = mulberry32(1);
  for (let i = 0; i < 16; i++) fixtures.rng.push(r());
}

// Preset parameters + b58 round trips.
for (const preset of presets) {
  for (let seed = 1; seed <= 5; seed++) {
    Math.random = mulberry32(seed);
    const p = j.sfxr.generate(preset);
    Math.random = realRandom;
    const b58 = p.toB58();
    fixtures.presets.push({
      preset,
      seed,
      params: paramsToObj(p),
      b58,
      decoded: j.sfxr.b58decode(b58),
    });
  }
}

// Mutate stream alignment (includes the p_vib_delay quirk).
for (let seed = 1; seed <= 5; seed++) {
  Math.random = mulberry32(seed);
  const p = j.sfxr.generate("pickupCoin");
  p.mutate();
  p.mutate();
  Math.random = realRandom;
  fixtures.mutate.push({ seed, params: paramsToObj(p) });
}

// Rendered audio. The same seeded stream drives both the preset generation
// and the synthesis (noise buffers), so the Go port can replicate it.
for (const preset of presets) {
  for (const [seedBase, bits, rate] of [[100, 8, 44100], [200, 16, 44100], [300, 16, 22050]]) {
    const seed = seedBase + presets.indexOf(preset);
    Math.random = mulberry32(seed);
    const p = j.sfxr.generate(preset);
    p.sample_size = bits;
    p.sample_rate = rate;
    const raw = new j.SoundEffect(p).getRawBuffer();
    Math.random = realRandom;
    fixtures.sounds.push({
      preset,
      seed,
      params: paramsToObj(p),
      numSamples: raw.normalized.length,
      clipped: raw.clipped,
      pcm: Buffer.from(raw.buffer).toString("base64"),
    });
  }
}

const out = process.argv[2];
fs.writeFileSync(out, JSON.stringify(fixtures));
console.log(
  "wrote", out,
  fixtures.presets.length, "preset fixtures,",
  fixtures.sounds.length, "sound fixtures,",
  fixtures.mutate.length, "mutate fixtures"
);
