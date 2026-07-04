# gofxr

Go port of jsfxr (github.com/chr15m/jsfxr). The defining requirement is
**bit-exact output parity with jsfxr under Node/V8**: same params → same
PCM bytes, same b58 strings. Any change to synthesis or codec code must
keep the full test suite green.

## Invariants (easy to break silently)

- The `float64(...)` conversions wrapped around multiplications in
  synth.go, presets.go, gofxr.go, jspow.go and jsmath.go are **fusion
  barriers**, not redundant casts. Go fuses multiply-add into FMA on
  arm64/ppc64, which rounds differently from JavaScript and corrupts
  parity through the recursive filters. Never remove them; when adding
  arithmetic that mirrors jsfxr, wrap any product that can flow into an
  addition (including via a variable) in `float64(...)`.
- `jsPow`/`jsSin`/`jsExp`/`jsLog` (jspow.go, jsmath.go) are ports of V8's
  fdlibm math and must be used instead of `math.Pow/Sin/Exp/Log` anywhere
  jsfxr calls `Math.*`. `math.Floor/Abs/Sqrt/Ldexp` are exact and fine.
- Preset functions must consume the RNG in exactly jsfxr's call order
  (including draws whose results are discarded); fixtures replay a shared
  mulberry32 stream through preset generation *and* rendering.
- b58 encoding keeps jsfxr's truncating float32 conversion
  (`floatToBits`), which intentionally differs from `math.Float32bits`
  rounding.

## Testing

- `go test ./...` — no Node required.
- Golden fixtures live in testdata/. Regenerating them requires Node:
  - `testdata/gen_fixtures.js` (needs a jsfxr checkout, see file header)
    → `testdata/jsfxr_fixtures.json` (presets, b58, rendered PCM).
  - `testdata/gen_jsmath_fixtures.js` → `testdata/jsmath_fixtures.json`
    (V8 Math.pow/sin/exp/log bit patterns).
- Fixture values depend on V8's fdlibm math (Node 22 era). If a future
  Node changes Math implementations (e.g. LLVM-libc rollout), regenerate
  fixtures against the version being matched and revisit jspow.go/jsmath.go.
