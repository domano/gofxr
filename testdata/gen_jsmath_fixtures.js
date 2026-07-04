#!/usr/bin/env node
// Generates test vectors for the jsPow/jsSin/jsExp/jsLog ports by running
// V8's own Math functions. All values are float64 bit patterns in hex.
//
//   node gen_jsmath_fixtures.js jsmath_fixtures.json
const fs = require("fs");

function mulberry32(seed) {
  let a = seed | 0;
  return function () {
    a = (a + 0x6d2b79f5) | 0;
    let t = Math.imul(a ^ (a >>> 15), 1 | a);
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t;
    return ((t ^ (t >>> 14)) >>> 0) / 4294967296;
  };
}

const r = mulberry32(2024);
const dv = new DataView(new ArrayBuffer(8));
const hex = (v) => {
  dv.setFloat64(0, v);
  return dv.getBigUint64(0).toString(16).padStart(16, "0");
};

const pow = [];
// the integer exponents gofxr uses, over its parameter domain
for (const y of [2, 3, 5]) {
  for (let i = 0; i < 700; i++) {
    const x = r() * 4 - 2;
    pow.push([hex(x), hex(y), hex(Math.pow(x, y))]);
  }
}
// power-of-two path used by the b58 codec
for (let e = -140; e <= 140; e++) pow.push([hex(2), hex(e), hex(Math.pow(2, e))]);
// wide random doubles, including NaN-producing negative bases
for (let i = 0; i < 700; i++) {
  const x = (r() * 4 - 2) * Math.pow(10, Math.floor(r() * 20 - 10));
  const y = r() * 20 - 10;
  pow.push([hex(x), hex(y), hex(Math.pow(x, y))]);
}

const sin = [];
for (let i = 0; i < 700; i++) {
  const a = r() * 7 - 0.5;
  sin.push([hex(a), hex(Math.sin(a))]); // waveform phase range
  const b = r() * 4000;
  sin.push([hex(b), hex(Math.sin(b))]); // vibrato phase accumulation
  const c = (r() * 2 - 1) * Math.pow(10, r() * 300);
  sin.push([hex(c), hex(Math.sin(c))]); // Payne-Hanek reduction
}

const exp = [];
for (let i = 0; i < 1000; i++) {
  const x = r() * 2 - 0.5;
  exp.push([hex(x), hex(Math.exp(x))]);
}

const log = [];
for (let i = 0; i < 500; i++) {
  const x = r() * 2;
  log.push([hex(x), hex(Math.log(x))]);
  const y = r() * 1e-6;
  log.push([hex(y), hex(Math.log(y))]);
}

fs.writeFileSync(process.argv[2], JSON.stringify({ pow, sin, exp, log }));
console.log("pow:", pow.length, "sin:", sin.length, "exp:", exp.length, "log:", log.length);
