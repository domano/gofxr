package gofxr

// jsPow reproduces JavaScript's Math.pow bit-for-bit. V8 (and other JS
// engines) use the fdlibm pow algorithm, which can differ from Go's
// math.Pow by one ulp; the synthesis and preset code use jsPow so that
// output is byte-identical to jsfxr's.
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

func highWord(x float64) int32 { return int32(math.Float64bits(x) >> 32) }
func lowWord(x float64) uint32 { return uint32(math.Float64bits(x)) }

func setHighWord(x float64, hi int32) float64 {
	return math.Float64frombits(math.Float64bits(x)&0x00000000FFFFFFFF | uint64(uint32(hi))<<32)
}

func setLowWord(x float64, lo uint32) float64 {
	return math.Float64frombits(math.Float64bits(x)&0xFFFFFFFF00000000 | uint64(lo))
}

// jsSignalingNaN mirrors the NaN bit pattern V8's pow produces for
// invalid operations (std::numeric_limits<double>::signaling_NaN()).
var jsSignalingNaN = math.Float64frombits(0x7FF4000000000000)

func jsPow(x, y float64) float64 {
	// huge and tiny are variables so that huge*huge overflows to +Inf at
	// runtime instead of failing Go's compile-time constant checks.
	huge, tiny := 1.0e300, 1.0e-300
	const (
		two53 = 9007199254740992.0
		// poly coefs for (3/2)*(log(x)-2s-2/3*s**3
		l1     = 5.99999999999994648725e-01  // 0x3FE33333, 0x33333303
		l2     = 4.28571428578550184252e-01  // 0x3FDB6DB6, 0xDB6FABFF
		l3     = 3.33333329818377432918e-01  // 0x3FD55555, 0x518F264D
		l4     = 2.72728123808534006489e-01  // 0x3FD17460, 0xA91D4101
		l5     = 2.30660745775561754067e-01  // 0x3FCD864A, 0x93C9DB65
		l6     = 2.06975017800338417784e-01  // 0x3FCA7E28, 0x4A454EEF
		p1     = 1.66666666666666019037e-01  // 0x3FC55555, 0x5555553E
		p2     = -2.77777777770155933842e-03 // 0xBF66C16C, 0x16BEBD93
		p3     = 6.61375632143793436117e-05  // 0x3F11566A, 0xAF25DE2C
		p4     = -1.65339022054652515390e-06 // 0xBEBBBD41, 0xC5D26BF1
		p5     = 4.13813679705723846039e-08  // 0x3E663769, 0x72BEA4D0
		lg2    = 6.93147180559945286227e-01  // 0x3FE62E42, 0xFEFA39EF
		lg2H   = 6.93147182464599609375e-01  // 0x3FE62E43, 0x00000000
		lg2L   = -1.90465429995776804525e-09 // 0xBE205C61, 0x0CA86C39
		ovt    = 8.0085662595372944372e-0017 // -(1024-log2(ovfl+.5ulp))
		cp     = 9.61796693925975554329e-01  // 0x3FEEC709, 0xDC3A03FD =2/(3ln2)
		cpH    = 9.61796700954437255859e-01  // 0x3FEEC709, 0xE0000000 =(float)cp
		cpL    = -7.02846165095275826516e-09 // 0xBE3E2FE0, 0x145B01F5 =tail of cpH
		ivln2  = 1.44269504088896338700e+00  // 0x3FF71547, 0x652B82FE =1/ln2
		ivln2H = 1.44269502162933349609e+00  // 0x3FF71547, 0x60000000 =24b 1/ln2
		ivln2L = 1.92596299112661746887e-08  // 0x3E54AE0B, 0xF85DDF44 =1/ln2 tail
	)
	bp := [2]float64{1.0, 1.5}
	dpH := [2]float64{0.0, 5.84962487220764160156e-01} // 0x3FE2B803, 0x40000000
	dpL := [2]float64{0.0, 1.35003920212974897128e-08} // 0x3E4CFDEB, 0x43CFD006

	hx, lx := highWord(x), lowWord(x)
	hy, ly := highWord(y), lowWord(y)
	ix := hx & 0x7fffffff
	iy := hy & 0x7fffffff

	// y==zero: x**0 = 1
	if iy == 0 && ly == 0 {
		return 1
	}

	// +-NaN return x+y
	if ix > 0x7ff00000 || (ix == 0x7ff00000 && lx != 0) ||
		iy > 0x7ff00000 || (iy == 0x7ff00000 && ly != 0) {
		return x + y
	}

	// determine if y is an odd int when x < 0
	// yisint = 0 ... y is not an integer
	// yisint = 1 ... y is an odd int
	// yisint = 2 ... y is an even int
	var yisint int32
	if hx < 0 {
		if iy >= 0x43400000 {
			yisint = 2 // even integer y
		} else if iy >= 0x3ff00000 {
			k := iy>>20 - 0x3ff // exponent
			if k > 20 {
				j := int32(ly >> uint(52-k))
				if j<<uint(52-k) == int32(ly) {
					yisint = 2 - j&1
				}
			} else if ly == 0 {
				j := iy >> uint(20-k)
				if j<<uint(20-k) == iy {
					yisint = 2 - j&1
				}
			}
		}
	}

	// special value of y
	if ly == 0 {
		if iy == 0x7ff00000 { // y is +-inf
			switch {
			case ix == 0x3ff00000 && lx == 0:
				return y - y // inf**+-1 is NaN
			case ix >= 0x3ff00000: // (|x|>1)**+-inf = inf,0
				if hy >= 0 {
					return y
				}
				return 0
			default: // (|x|<1)**-,+inf = inf,0
				if hy < 0 {
					return -y
				}
				return 0
			}
		}
		if iy == 0x3ff00000 { // y is +-1
			if hy < 0 {
				return 1 / x
			}
			return x
		}
		if hy == 0x40000000 { // y is 2
			return x * x
		}
		if hy == 0x3fe00000 && hx >= 0 { // y is 0.5, x >= +0
			return math.Sqrt(x)
		}
	}

	ax := math.Abs(x)
	// special value of x
	if lx == 0 && (ix == 0x7ff00000 || ix == 0 || ix == 0x3ff00000) {
		z := ax // x is +-0, +-inf, +-1
		if hy < 0 {
			z = 1 / z
		}
		if hx < 0 {
			if ix == 0x3ff00000 && yisint == 0 {
				z = jsSignalingNaN // (-1)**non-int is NaN
			} else if yisint == 1 {
				z = -z // (x<0)**odd = -(|x|**odd)
			}
		}
		return z
	}

	n := hx>>31 + 1

	// (x<0)**(non-int) is NaN
	if n == 0 && yisint == 0 {
		return jsSignalingNaN
	}

	s := 1.0 // sign of result: -1 for (-ve)**(odd int)
	if n == 0 && yisint == 1 {
		s = -1
	}

	var t1, t2 float64
	if iy > 0x41e00000 { // if |y| > 2**31
		if iy > 0x43f00000 { // if |y| > 2**64, must o/uflow
			if ix <= 0x3fefffff {
				if hy < 0 {
					return huge * huge
				}
				return tiny * tiny
			}
			if ix >= 0x3ff00000 {
				if hy > 0 {
					return huge * huge
				}
				return tiny * tiny
			}
		}
		// over/underflow if x is not close to one
		if ix < 0x3fefffff {
			if hy < 0 {
				return s * huge * huge
			}
			return s * tiny * tiny
		}
		if ix > 0x3ff00000 {
			if hy > 0 {
				return s * huge * huge
			}
			return s * tiny * tiny
		}
		// now |1-x| is tiny <= 2**-20, suffice to compute
		// log(x) by x-x^2/2+x^3/3-x^4/4
		// (the float64 conversions here and below are fusion
		// barriers; see gofxr.go)
		t := ax - 1 // t has 20 trailing zeros
		w := (t * t) * (0.5 - float64(t*(0.3333333333333333333333-float64(t*0.25))))
		u := float64(ivln2H * t) // ivln2H has 21 sig. bits
		v := float64(t*ivln2L) - float64(w*ivln2)
		t1 = u + v
		t1 = setLowWord(t1, 0)
		t2 = v - (t1 - u)
	} else {
		n = 0
		// take care subnormal number
		if ix < 0x00100000 {
			ax *= two53
			n -= 53
			ix = highWord(ax)
		}
		n += ix>>20 - 0x3ff
		j := ix & 0x000fffff
		// determine interval
		ix = j | 0x3ff00000 // normalize ix
		var k int32
		if j <= 0x3988E {
			k = 0 // |x|<sqrt(3/2)
		} else if j < 0xBB67A {
			k = 1 // |x|<sqrt(3)
		} else {
			k = 0
			n++
			ix -= 0x00100000
		}
		ax = setHighWord(ax, ix)

		// compute ss = sH+sL = (x-1)/(x+1) or (x-1.5)/(x+1.5)
		u := ax - bp[k]
		v := 1 / (ax + bp[k])
		ss := float64(u * v)
		sH := setLowWord(ss, 0)
		// tH = ax+bp[k] High
		tH := setHighWord(0, (ix>>1|0x20000000)+0x00080000+k<<18)
		tL := ax - (tH - bp[k])
		sL := v * ((u - float64(sH*tH)) - float64(sH*tL))
		// compute log(ax)
		s2 := ss * ss
		r := float64(s2 * s2 * (l1 + float64(s2*(l2+float64(s2*(l3+float64(s2*(l4+float64(s2*(l5+float64(s2*l6)))))))))))
		r += float64(sL * (sH + ss))
		s2 = float64(sH * sH)
		tH = 3.0 + s2 + r
		tH = setLowWord(tH, 0)
		tL = r - ((tH - 3.0) - s2)
		// u+v = ss*(1+...)
		u = float64(sH * tH)
		v = float64(sL*tH) + float64(tL*ss)
		// 2/(3log2)*(ss+...)
		pH := u + v
		pH = setLowWord(pH, 0)
		pL := v - (pH - u)
		zH := float64(cpH * pH) // cpH+cpL = 2/(3*log2)
		zL := float64(cpL*pH) + float64(pL*cp) + dpL[k]
		// log2(ax) = (ss+..)*2/(3*log2) = n + dpH + zH + zL
		t := float64(n)
		t1 = (zH + zL + dpH[k]) + t
		t1 = setLowWord(t1, 0)
		t2 = zL - (((t1 - t) - dpH[k]) - zH)
	}

	// split up y into y1+y2 and compute (y1+y2)*(t1+t2)
	y1 := setLowWord(y, 0)
	pL := float64((y-y1)*t1) + float64(y*t2)
	pH := float64(y1 * t1)
	z := pL + pH
	j := highWord(z)
	i := int32(lowWord(z))
	if j >= 0x40900000 { // z >= 1024
		if j != 0x40900000 || i != 0 { // if z > 1024
			return s * huge * huge // overflow
		}
		if pL+ovt > z-pH {
			return s * huge * huge // overflow
		}
	} else if j&0x7fffffff >= 0x4090cc00 { // z <= -1075
		if j != int32(-1064252416) || i != 0 { // if z < -1075 (0xc090cc00)
			return s * tiny * tiny // underflow
		}
		if pL <= z-pH {
			return s * tiny * tiny // underflow
		}
	}

	// compute 2**(pH+pL)
	i = j & 0x7fffffff
	k := i>>20 - 0x3ff
	n = 0
	if i > 0x3fe00000 { // if |z| > 0.5, set n = [z+0.5]
		n = j + 0x00100000>>uint(k+1)
		k = (n&0x7fffffff)>>20 - 0x3ff // new k for n
		t := setHighWord(0, n & ^(0x000fffff>>uint(k)))
		n = (n&0x000fffff | 0x00100000) >> uint(20-k)
		if j < 0 {
			n = -n
		}
		pH -= t
	}
	t := pL + pH
	t = setLowWord(t, 0)
	u := float64(t * lg2H)
	v := float64((pL-(t-pH))*lg2) + float64(t*lg2L)
	z = u + v
	w := v - (z - u)
	t = z * z
	t1 = z - float64(t*(p1+float64(t*(p2+float64(t*(p3+float64(t*(p4+float64(t*p5)))))))))
	r := z * t1 / ((t1 - 2) - (w + float64(z*w)))
	z = 1 - (r - z)
	j = highWord(z) + n<<20
	if j>>20 <= 0 { // subnormal output
		z = math.Ldexp(z, int(n))
	} else {
		z = setHighWord(z, j)
	}
	return s * z
}
