package gofxr

// jsExp, jsLog and jsSin reproduce JavaScript's Math.exp/log/sin
// bit-for-bit (V8's fdlibm ports), like jsPow in jspow.go. Go's math
// package implements the same fdlibm algorithms but is compiled with fused
// multiply-add on some architectures and differs in argument reduction, so
// its results can be one ulp off from V8's. The float64() conversions
// throughout are fusion barriers (see gofxr.go).
//
// Ported from V8's src/base/ieee754.cc (branch 12.4), which is in turn:
//
//	Copyright (C) 1993-2004 by Sun Microsystems, Inc. All rights reserved.
//
//	Developed at SunSoft, a Sun Microsystems, Inc. business.
//	Permission to use, copy, modify, and distribute this
//	software is freely granted, provided that this notice
//	is preserved.

import "math"

func insertWords(hi int32, lo uint32) float64 {
	return math.Float64frombits(uint64(uint32(hi))<<32 | uint64(lo))
}

// jsExp reproduces JavaScript's Math.exp bit-for-bit.
func jsExp(x float64) float64 {
	const (
		one        = 1.0
		oThreshold = 7.09782712893383973096e+02  // 0x40862E42, 0xFEFA39EF
		uThreshold = -7.45133219101941108420e+02 // 0xC0874910, 0xD52D3051
		invln2     = 1.44269504088896338700e+00  // 0x3FF71547, 0x652B82FE
		p1         = 1.66666666666666019037e-01  // 0x3FC55555, 0x5555553E
		p2         = -2.77777777770155933842e-03 // 0xBF66C16C, 0x16BEBD93
		p3         = 6.61375632143793436117e-05  // 0x3F11566A, 0xAF25DE2C
		p4         = -1.65339022054652515390e-06 // 0xBEBBBD41, 0xC5D26BF1
		p5         = 4.13813679705723846039e-08  // 0x3E663769, 0x72BEA4D0
		e          = 2.718281828459045           // 0x4005BF0A, 0x8B145769
	)
	halF := [2]float64{0.5, -0.5}
	ln2HI := [2]float64{6.93147180369123816490e-01, -6.93147180369123816490e-01}
	ln2LO := [2]float64{1.90821492927058770002e-10, -1.90821492927058770002e-10}
	huge := 1.0e+300
	twom1000 := 9.33263618503218878990e-302 // 2**-1000
	two1023 := 8.988465674311579539e307     // 0x1p1023

	var y, hi, lo, c, t, twopk float64
	var k int32

	hx := uint32(highWord(x))
	xsb := hx >> 31 & 1 // sign bit of x
	hx &= 0x7FFFFFFF    // high word of |x|

	// filter out non-finite argument
	if hx >= 0x40862E42 { // if |x|>=709.78...
		if hx >= 0x7FF00000 {
			lx := lowWord(x)
			if hx&0xFFFFF|lx != 0 {
				return x + x // NaN
			}
			if xsb == 0 {
				return x // exp(+inf)=inf
			}
			return 0 // exp(-inf)=0
		}
		if x > oThreshold {
			return huge * huge // overflow
		}
		if x < uThreshold {
			return twom1000 * twom1000 // underflow
		}
	}

	// argument reduction
	if hx > 0x3FD62E42 { // if |x| > 0.5 ln2
		if hx < 0x3FF0A2B2 { // and |x| < 1.5 ln2
			// V8 special-cases exp(1), as the computation below would
			// get the last bit wrong.
			if x == 1.0 {
				return e
			}
			hi = x - ln2HI[xsb]
			lo = ln2LO[xsb]
			k = 1 - int32(xsb) - int32(xsb)
		} else {
			k = int32(float64(invln2*x) + halF[xsb])
			t = float64(k)
			hi = x - float64(t*ln2HI[0]) // t*ln2HI is exact here
			lo = float64(t * ln2LO[0])
		}
		x = hi - lo
	} else if hx < 0x3E300000 { // when |x|<2**-28
		if huge+x > one {
			return one + x
		}
	} else {
		k = 0
	}

	// x is now in primary range
	t = x * x
	if k >= -1021 {
		twopk = insertWords(0x3FF00000+int32(uint32(k)<<20), 0)
	} else {
		twopk = insertWords(int32(0x3FF00000+uint32(k+1000)<<20), 0)
	}
	c = x - float64(t*(p1+float64(t*(p2+float64(t*(p3+float64(t*(p4+float64(t*p5)))))))))
	if k == 0 {
		return one - (x*c/(c-2.0) - x)
	}
	y = one - ((lo - x*c/(2.0-c)) - hi)
	if k >= -1021 {
		if k == 1024 {
			return y * 2.0 * two1023
		}
		return y * twopk
	}
	return y * twopk * twom1000
}

// jsLog reproduces JavaScript's Math.log bit-for-bit.
func jsLog(x float64) float64 {
	const (
		ln2Hi = 6.93147180369123816490e-01 // 3fe62e42 fee00000
		ln2Lo = 1.90821492927058770002e-10 // 3dea39ef 35793c76
		two54 = 1.80143985094819840000e+16 // 43500000 00000000
		lg1   = 6.666666666666735130e-01   // 3FE55555 55555593
		lg2   = 3.999999999940941908e-01   // 3FD99999 9997FA04
		lg3   = 2.857142874366239149e-01   // 3FD24924 94229359
		lg4   = 2.222219843214978396e-01   // 3FCC71C5 1D8E78AF
		lg5   = 1.818357216161805012e-01   // 3FC74664 96CB03DE
		lg6   = 1.531383769920937332e-01   // 3FC39A09 D078C69F
		lg7   = 1.479819860511658591e-01   // 3FC2F112 DF3E5244
		zero  = 0.0
	)

	var hfsq, f, s, z, r, w, t1, t2, dk float64

	hx := highWord(x)
	lx := lowWord(x)

	k := int32(0)
	if hx < 0x00100000 { // x < 2**-1022
		if int32(uint32(hx)&0x7FFFFFFF)|int32(lx) == 0 {
			return math.Inf(-1) // log(+-0)=-inf
		}
		if hx < 0 {
			return math.NaN() // log(-#) = NaN
		}
		k -= 54
		x *= two54 // subnormal number, scale up x
		hx = highWord(x)
	}
	if hx >= 0x7FF00000 {
		return x + x
	}
	k += hx>>20 - 1023
	hx &= 0x000FFFFF
	i := (hx + 0x95F64) & 0x100000
	x = setHighWord(x, hx|(i^0x3FF00000)) // normalize x or x/2
	k += i >> 20
	f = x - 1.0
	if 0x000FFFFF&(2+hx) < 3 { // -2**-20 <= f < 2**-20
		if f == zero {
			if k == 0 {
				return zero
			}
			dk = float64(k)
			return float64(dk*ln2Hi) + float64(dk*ln2Lo)
		}
		r = float64(f * f * (0.5 - float64(0.33333333333333333*f)))
		if k == 0 {
			return f - r
		}
		dk = float64(k)
		return float64(dk*ln2Hi) - ((r - float64(dk*ln2Lo)) - f)
	}
	s = f / (2.0 + f)
	dk = float64(k)
	z = s * s
	i = hx - 0x6147A
	w = z * z
	j := int32(0x6B851) - hx
	t1 = float64(w * (lg2 + float64(w*(lg4+float64(w*lg6)))))
	t2 = float64(z * (lg1 + float64(w*(lg3+float64(w*(lg5+float64(w*lg7)))))))
	i |= j
	r = t2 + t1
	if i > 0 {
		hfsq = float64(0.5 * f * f)
		if k == 0 {
			return f - (hfsq - float64(s*(hfsq+r)))
		}
		return float64(dk*ln2Hi) - ((hfsq - (float64(s*(hfsq+r)) + float64(dk*ln2Lo))) - f)
	}
	if k == 0 {
		return f - float64(s*(f-r))
	}
	return float64(dk*ln2Hi) - ((float64(s*(f-r)) - float64(dk*ln2Lo)) - f)
}

// jsSin reproduces JavaScript's Math.sin bit-for-bit.
func jsSin(x float64) float64 {
	// High word of |x|.
	ix := highWord(x) & 0x7FFFFFFF

	if ix <= 0x3FE921FB { // |x| ~< pi/4
		return kernelSin(x, 0, false)
	}
	if ix >= 0x7FF00000 { // sin(Inf or NaN) is NaN
		return x - x
	}
	// argument reduction needed
	var y [2]float64
	n := remPio2(x, &y)
	switch n & 3 {
	case 0:
		return kernelSin(y[0], y[1], true)
	case 1:
		return kernelCos(y[0], y[1])
	case 2:
		return -kernelSin(y[0], y[1], true)
	default:
		return -kernelCos(y[0], y[1])
	}
}

// kernelSin is fdlibm's __kernel_sin: sin on [-pi/4, pi/4] with y the tail
// of x (yNonzero indicates whether y is non-zero).
func kernelSin(x, y float64, yNonzero bool) float64 {
	const (
		half = 5.00000000000000000000e-01 // 0x3FE00000, 0x00000000
		s1   = -1.66666666666666324348e-01
		s2   = 8.33333333332248946124e-03
		s3   = -1.98412698298579493134e-04
		s4   = 2.75573137070700676789e-06
		s5   = -2.50507602534068634195e-08
		s6   = 1.58969099521155010221e-10
	)
	ix := highWord(x) & 0x7FFFFFFF
	if ix < 0x3E400000 { // |x| < 2**-27
		return x
	}
	z := x * x
	v := z * x
	r := s2 + float64(z*(s3+float64(z*(s4+float64(z*(s5+float64(z*s6)))))))
	if !yNonzero {
		return x + float64(v*(s1+float64(z*r)))
	}
	return x - ((float64(z*(float64(half*y)-float64(v*r))) - y) - float64(v*s1))
}

// kernelCos is fdlibm's __kernel_cos: cos on [-pi/4, pi/4] with y the tail
// of x.
func kernelCos(x, y float64) float64 {
	const (
		one = 1.00000000000000000000e+00
		c1  = 4.16666666666666019037e-02
		c2  = -1.38888888888741095749e-03
		c3  = 2.48015872894767294178e-05
		c4  = -2.75573143513906633035e-07
		c5  = 2.08757232129817482790e-09
		c6  = -1.13596475577881948265e-11
	)
	ix := highWord(x) & 0x7FFFFFFF // |x|'s high word
	if ix < 0x3E400000 {           // if |x| < 2**-27
		return one
	}
	z := x * x
	r := z * (c1 + float64(z*(c2+float64(z*(c3+float64(z*(c4+float64(z*(c5+float64(z*c6))))))))))
	if ix < 0x3FD33333 { // if |x| < 0.3
		return one - (float64(0.5*z) - (float64(z*r) - float64(x*y)))
	}
	var qx float64
	if ix > 0x3FE90000 { // x > 0.78125
		qx = 0.28125
	} else {
		qx = insertWords(ix-0x00200000, 0) // x/4
	}
	iz := float64(0.5*z) - qx
	a := one - qx
	return a - (iz - (float64(z*r) - float64(x*y)))
}

// twoOverPi holds 396 hex digits of 2/pi for Payne-Hanek reduction.
var twoOverPi = [66]int32{
	0xA2F983, 0x6E4E44, 0x1529FC, 0x2757D1, 0xF534DD, 0xC0DB62, 0x95993C,
	0x439041, 0xFE5163, 0xABDEBB, 0xC561B7, 0x246E3A, 0x424DD2, 0xE00649,
	0x2EEA09, 0xD1921C, 0xFE1DEB, 0x1CB129, 0xA73EE8, 0x8235F5, 0x2EBB44,
	0x84E99C, 0x7026B4, 0x5F7E41, 0x3991D6, 0x398353, 0x39F49C, 0x845F8B,
	0xBDF928, 0x3B1FF8, 0x97FFDE, 0x05980F, 0xEF2F11, 0x8B5A0A, 0x6D1F6D,
	0x367ECF, 0x27CB09, 0xB74F46, 0x3F669E, 0x5FEA2D, 0x7527BA, 0xC7EBE5,
	0xF17B3D, 0x0739F7, 0x8A5292, 0xEA6BFB, 0x5FB11F, 0x8D5D08, 0x560330,
	0x46FC7B, 0x6BABF0, 0xCFBC20, 0x9AF436, 0x1DA9E3, 0x91615E, 0xE61B08,
	0x659985, 0x5F14A0, 0x68408D, 0xFFD880, 0x4D7327, 0x310606, 0x1556CA,
	0x73A8C9, 0x60E27B, 0xC08C6B,
}

var npio2Hw = [32]int32{
	0x3FF921FB, 0x400921FB, 0x4012D97C, 0x401921FB, 0x401F6A7A, 0x4022D97C,
	0x4025FDBB, 0x402921FB, 0x402C463A, 0x402F6A7A, 0x4031475C, 0x4032D97C,
	0x40346B9C, 0x4035FDBB, 0x40378FDB, 0x403921FB, 0x403AB41B, 0x403C463A,
	0x403DD85A, 0x403F6A7A, 0x40407E4C, 0x4041475C, 0x4042106C, 0x4042D97C,
	0x4043A28C, 0x40446B9C, 0x404534AC, 0x4045FDBB, 0x4046C6CB, 0x40478FDB,
	0x404858EB, 0x404921FB,
}

// remPio2 is fdlibm's __ieee754_rem_pio2: return the remainder of
// x rem pi/2 in y[0]+y[1].
func remPio2(x float64, y *[2]float64) int32 {
	const (
		zero    = 0.0
		half    = 0.5
		two24   = 1.67772160000000000000e+07 // 0x41700000, 0x00000000
		invpio2 = 6.36619772367581382433e-01 // 0x3FE45F30, 0x6DC9C883
		pio2_1  = 1.57079632673412561417e+00 // 0x3FF921FB, 0x54400000
		pio2_1t = 6.07710050650619224932e-11 // 0x3DD0B461, 0x1A626331
		pio2_2  = 6.07710050630396597660e-11 // 0x3DD0B461, 0x1A600000
		pio2_2t = 2.02226624879595063154e-21 // 0x3BA3198A, 0x2E037073
		pio2_3  = 2.02226624871116645580e-21 // 0x3BA3198A, 0x2E000000
		pio2_3t = 8.47842766036889956997e-32 // 0x397B839A, 0x252049C1
	)

	var z, w, t, r, fn float64
	var tx [3]float64
	var i, j, n int32

	hx := highWord(x) // high word of x
	ix := hx & 0x7FFFFFFF
	if ix <= 0x3FE921FB { // |x| ~<= pi/4, no need for reduction
		y[0] = x
		y[1] = 0
		return 0
	}
	if ix < 0x4002D97C { // |x| < 3pi/4, special case with n=+-1
		if hx > 0 {
			z = x - pio2_1
			if ix != 0x3FF921FB { // 33+53 bit pi is good enough
				y[0] = z - pio2_1t
				y[1] = (z - y[0]) - pio2_1t
			} else { // near pi/2, use 33+33+53 bit pi
				z -= pio2_2
				y[0] = z - pio2_2t
				y[1] = (z - y[0]) - pio2_2t
			}
			return 1
		}
		// negative x
		z = x + pio2_1
		if ix != 0x3FF921FB { // 33+53 bit pi is good enough
			y[0] = z + pio2_1t
			y[1] = (z - y[0]) + pio2_1t
		} else { // near pi/2, use 33+33+53 bit pi
			z += pio2_2
			y[0] = z + pio2_2t
			y[1] = (z - y[0]) + pio2_2t
		}
		return -1
	}
	if ix <= 0x413921FB { // |x| ~<= 2^19*(pi/2), medium size
		t = math.Abs(x)
		n = int32(float64(t*invpio2) + half)
		fn = float64(n)
		r = t - float64(fn*pio2_1)
		w = float64(fn * pio2_1t) // 1st round good to 85 bit
		if n < 32 && ix != npio2Hw[n-1] {
			y[0] = r - w // quick check no cancellation
		} else {
			j = ix >> 20
			y[0] = r - w
			high := highWord(y[0])
			i = j - high>>20&0x7FF
			if i > 16 { // 2nd iteration needed, good to 118
				t = r
				w = float64(fn * pio2_2)
				r = t - w
				w = float64(fn*pio2_2t) - ((t - r) - w)
				y[0] = r - w
				high = highWord(y[0])
				i = j - high>>20&0x7FF
				if i > 49 { // 3rd iteration needed, 151 bits acc
					t = r // will cover all possible cases
					w = float64(fn * pio2_3)
					r = t - w
					w = float64(fn*pio2_3t) - ((t - r) - w)
					y[0] = r - w
				}
			}
		}
		y[1] = (r - y[0]) - w
		if hx < 0 {
			y[0] = -y[0]
			y[1] = -y[1]
			return -n
		}
		return n
	}
	// all other (large) arguments
	if ix >= 0x7FF00000 { // x is inf or NaN
		y[0] = x - x
		y[1] = y[0]
		return 0
	}
	// set z = scalbn(|x|, ilogb(x)-23)
	z = setLowWord(z, lowWord(x))
	e0 := ix>>20 - 1046 // e0 = ilogb(z)-23
	z = setHighWord(z, ix-int32(uint32(e0)<<20))
	for i = 0; i < 2; i++ {
		tx[i] = float64(int32(z))
		z = (z - tx[i]) * two24
	}
	tx[2] = z
	nx := int32(3)
	for tx[nx-1] == zero { // skip zero term
		nx--
	}
	n = kernelRemPio2(tx[:], y, e0, nx)
	if hx < 0 {
		y[0] = -y[0]
		y[1] = -y[1]
		return -n
	}
	return n
}

// kernelRemPio2 is fdlibm's __kernel_rem_pio2 with prec fixed to 2 (the
// only precision jsSin needs) and ipio2 fixed to twoOverPi.
func kernelRemPio2(x []float64, y *[2]float64, e0, nx int32) int32 {
	pio2 := [8]float64{
		1.57079625129699707031e+00, // 0x3FF921FB, 0x40000000
		7.54978941586159635335e-08, // 0x3E74442D, 0x00000000
		5.39030252995776476554e-15, // 0x3CF84698, 0x80000000
		3.28200341580791294123e-22, // 0x3B78CC51, 0x60000000
		1.27065575308067607349e-29, // 0x39F01B83, 0x80000000
		1.22933308981111328932e-36, // 0x387A2520, 0x40000000
		2.73370053816464559624e-44, // 0x36E38222, 0x80000000
		2.16741683877804819444e-51, // 0x3569F31D, 0x00000000
	}
	const (
		zero   = 0.0
		one    = 1.0
		two24  = 1.67772160000000000000e+07 // 0x41700000, 0x00000000
		twon24 = 5.96046447753906250000e-08 // 0x3E700000, 0x00000000
	)

	var jz, jx, jv, jp, jk, carry, n, i, j, k, m, q0, ih int32
	var iq [20]int32
	var z, fw float64
	var f, fq, q [20]float64

	// initialize jk (prec == 2)
	jk = 4
	jp = jk

	// determine jx, jv, q0, note that 3 > q0
	jx = nx - 1
	jv = (e0 - 3) / 24
	if jv < 0 {
		jv = 0
	}
	q0 = e0 - 24*(jv+1)

	// set up f[0] to f[jx+jk] where f[jx+jk] = ipio2[jv+jk]
	j = jv - jx
	m = jx + jk
	for i = 0; i <= m; i, j = i+1, j+1 {
		if j < 0 {
			f[i] = zero
		} else {
			f[i] = float64(twoOverPi[j])
		}
	}

	// compute q[0], q[1], ... q[jk]
	for i = 0; i <= jk; i++ {
		fw = 0.0
		for j = 0; j <= jx; j++ {
			fw += float64(x[j] * f[jx+i-j])
		}
		q[i] = fw
	}

	jz = jk
recompute:
	// distill q[] into iq[] reversingly
	z = q[jz]
	for i, j = 0, jz; j > 0; i, j = i+1, j-1 {
		fw = float64(int32(float64(twon24 * z)))
		iq[i] = int32(z - float64(two24*fw))
		z = q[j-1] + fw
	}

	// compute n
	z = math.Ldexp(z, int(q0))     // actual value of z
	z -= 8.0 * math.Floor(z*0.125) // trim off integer >= 8
	n = int32(z)
	z -= float64(n)
	ih = 0
	if q0 > 0 { // need iq[jz-1] to determine n
		i = iq[jz-1] >> uint(24-q0)
		n += i
		iq[jz-1] -= i << uint(24-q0)
		ih = iq[jz-1] >> uint(23-q0)
	} else if q0 == 0 {
		ih = iq[jz-1] >> 23
	} else if z >= 0.5 {
		ih = 2
	}

	if ih > 0 { // q > 0.5
		n++
		carry = 0
		for i = 0; i < jz; i++ { // compute 1-q
			j = iq[i]
			if carry == 0 {
				if j != 0 {
					carry = 1
					iq[i] = 0x1000000 - j
				}
			} else {
				iq[i] = 0xFFFFFF - j
			}
		}
		if q0 > 0 { // rare case: chance is 1 in 12
			switch q0 {
			case 1:
				iq[jz-1] &= 0x7FFFFF
			case 2:
				iq[jz-1] &= 0x3FFFFF
			}
		}
		if ih == 2 {
			z = one - z
			if carry != 0 {
				z -= math.Ldexp(one, int(q0))
			}
		}
	}

	// check if recomputation is needed
	if z == zero {
		j = 0
		for i = jz - 1; i >= jk; i-- {
			j |= iq[i]
		}
		if j == 0 { // need recomputation
			for k = 1; jk >= k && iq[jk-k] == 0; k++ {
				// k = no. of terms needed
			}

			for i = jz + 1; i <= jz+k; i++ { // add q[jz+1] to q[jz+k]
				f[jx+i] = float64(twoOverPi[jv+i])
				fw = 0.0
				for j = 0; j <= jx; j++ {
					fw += float64(x[j] * f[jx+i-j])
				}
				q[i] = fw
			}
			jz += k
			goto recompute
		}
	}

	// chop off zero terms
	if z == 0.0 {
		jz--
		q0 -= 24
		for iq[jz] == 0 {
			jz--
			q0 -= 24
		}
	} else { // break z into 24-bit if necessary
		z = math.Ldexp(z, -int(q0))
		if z >= two24 {
			fw = float64(int32(float64(twon24 * z)))
			iq[jz] = int32(z - float64(two24*fw))
			jz++
			q0 += 24
			iq[jz] = int32(fw)
		} else {
			iq[jz] = int32(z)
		}
	}

	// convert integer "bit" chunk to floating-point value
	fw = math.Ldexp(one, int(q0))
	for i = jz; i >= 0; i-- {
		q[i] = float64(fw * float64(iq[i]))
		fw *= twon24
	}

	// compute pio2[0,...,jp]*q[jz,...,0]
	for i = jz; i >= 0; i-- {
		fw = 0.0
		for k = 0; k <= jp && k <= jz-i; k++ {
			fw += float64(pio2[k] * q[i+k])
		}
		fq[jz-i] = fw
	}

	// compress fq[] into y[] (prec == 2)
	fw = 0.0
	for i = jz; i >= 0; i-- {
		fw += fq[i]
	}
	if ih == 0 {
		y[0] = fw
	} else {
		y[0] = -fw
	}
	fw = fq[0] - fw
	for i = 1; i <= jz; i++ {
		fw += fq[i]
	}
	if ih == 0 {
		y[1] = fw
	} else {
		y[1] = -fw
	}
	return n & 7
}
