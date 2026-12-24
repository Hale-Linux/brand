package avatars

import (
	"math"

	"github.com/Hale-Linux/brand/sky"
)

// balloon drifts through a clear morning.
func balloon(x, y float64) rgb {
	c := sweep(y, hex(0x8FC3DC), hex(0xCFE5EA), hex(0xF8E9D2)).lay(hex(0xFFFFFF), .7*cloud(x, y*.9+.3, 5))
	r := .5
	d := disc(x, y, 0, -.2, r)
	if y > -.05 {
		d = math.Abs(x) - mix(.475, .1, step(-.12, .55, y))
		d = math.Max(d, y-.42)
	}
	bulge := math.Asin(math.Min(1, math.Max(-1, x/math.Max(.05, mix(.5, .1, step(-.05, .5, y)))))) / math.Pi * 7
	skin := hex(0xD6573C)
	if int(math.Floor(bulge+.5+100))%2 == 0 {
		skin = hex(0xF7E3BF)
	}
	c = c.lay(skin.lay(hex(0x6B2436), .4*step(-.1, .6, x)), inside(d))
	for _, side := range []float64{-1, 1} {
		c = c.lay(hex(0x5B3A2A), inside(segment(x, y, side*.09, .42, side*.075, .58)-.007))
	}
	return c.lay(hex(0x7A4A2C), inside(math.Max(math.Abs(x)-.1, math.Abs(y-.65)-.07)-.01))
}

// forest are three firs in the fog.
func forest(x, y float64) rgb {
	c := sweep(y, hex(0xD9E6D6), hex(0xA9C8AE), hex(0x6FA081))
	back := .1 + .12*math.Sin(x*3+1) - .1*math.Abs(math.Mod(x*9+20, 2)-1)
	c = c.lay(hex(0x7FAE8E), .8*inside(back-y))
	fir := func(cx, top, foot, wide float64, leaves rgb) {
		h := (y - top) / (foot - top)
		if h < 0 || h > 1.12 {
			return
		}
		tier := math.Mod(h*3.4, 1)
		w := wide * (h*.72 + .3*tier*(.35+h*.65))
		if h > 1 {
			w = .035
		}
		c = c.lay(leaves.lay(hex(0x0F2E24), .5*step(-.05, wide*.8, x-cx)), inside(math.Abs(x-cx)-w))
	}
	fir(-.5, -.3, .66, .3, hex(0x3C7A5C))
	fir(.52, -.16, .7, .28, hex(0x3C7A5C))
	fir(.02, -.72, .74, .44, hex(0x1F5A44))
	return c.lay(hex(0x174435), inside(.72+.03*math.Sin(x*5)-y))
}

// dunes lie in the last sun.
func dunes(x, y float64) rgb {
	c := sweep(y, hex(0xF6D9A2), hex(0xF1B66B), hex(0xE79A4C))
	c = c.lay(hex(0xFFF6DD), inside(disc(x, y, .34, -.42, .19))).light(hex(0xFFF0C8), .5*math.Exp(-math.Max(0, disc(x, y, .34, -.42, .19))/.12))
	for k, d := range []struct {
		h, a, w, p float64
		lit, dark  rgb
	}{
		{-.02, .1, 2.2, .4, hex(0xE6A255), hex(0xC57C3D)},
		{.24, .16, 2.6, 2.6, hex(0xD98B43), hex(0xA85A30)},
		{.56, .15, 2.1, 4.6, hex(0xC46F35), hex(0x7F3D27)},
	} {
		top := d.h + d.a*math.Sin(x*d.w+d.p)
		slope := math.Cos(x*d.w + d.p)
		sand := d.lit.lay(d.dark, step(-.35, .35, slope+.5*(y-top)))
		sand = sand.lay(d.dark, .12*math.Abs(math.Sin((y-top)*46+float64(k)+x*7)))
		c = c.lay(sand, inside(top-y))
	}
	return c
}

// tulip stands alone.
func tulip(x, y float64) rgb {
	c := sweep(y, hex(0xF9EBD9), hex(0xF3D3C4))
	bend := .05 * math.Sin(y*2.4)
	c = c.lay(hex(0x4F8A5B), inside(math.Max(math.Abs(x-bend)-.03, math.Max(.05-y, y-1))))
	for _, side := range []float64{-1, 1} {
		u, v := x*side-.2, y-.55
		sin, cos := math.Sincos(.5)
		c = c.lay(hex(0x3F7A50).lay(hex(0x6CA56F), step(-.1, .1, u*cos+v*sin)), inside(oval(u*cos+v*sin, -u*sin+v*cos, 0, 0, .1, .42)))
	}
	petal := func(cx, lean, wide float64, col rgb) {
		u := x - cx - lean*(y+.2)
		t := (y + .68) / .82 // from the tip to the foot
		if t < 0 || t > 1 {
			return
		}
		w := wide * math.Pow(math.Sin(math.Pi*math.Pow(t, .62)*.86), .8)
		c = c.lay(col.lay(hex(0x7E1430), .45*t*t), inside(math.Abs(u)-w))
	}
	petal(-.17, .16, .26, hex(0xC62F42))
	petal(.17, -.16, .26, hex(0xB7253C))
	petal(0, 0, .25, hex(0xE5484D))
	return c
}

// sea has a low sun and three waves.
func sea(x, y float64) rgb {
	c := sweep(y, hex(0xBFE3E6), hex(0xF5EBCF))
	c = c.lay(hex(0xF6B85A), inside(disc(x, y, 0, -.12, .34))).light(hex(0xFFE4A8), .5*math.Exp(-math.Max(0, disc(x, y, 0, -.12, .34))/.12))
	for k, w := range []rgb{hex(0x4FB3B8), hex(0x2B8C9C), hex(0x14607C)} {
		f := float64(k)
		top := .02 + .26*f + .055*math.Abs(math.Sin(x*(4.6-.5*f)+f*1.3))*-1 + .05
		c = c.lay(w.lay(hex(0x0D4560), .35*step(0, .4, y-top)), inside(top-y))
		c = c.lay(hex(0xF4FBF6), .85*inside(math.Abs(y-top-.012)-.012))
	}
	return c
}

// dawn is a sun halfway over the horizon, with the thin line of Hale.
func dawn(x, y float64) rgb {
	c := sweep(y, hex(0x6E5A8C), hex(0xE58A7B), hex(0xFFC98C))
	const line = .22
	d := disc(x, y, 0, line, .42)
	if y < line {
		c = c.light(hex(0xFFE0A8), .7*math.Exp(-math.Max(0, d)/.2))
		c = c.lay(hex(0xFFF1CE), inside(d))
	} else {
		c = sweep(y*1.4-.6, hex(0xC96A6B), hex(0x5C4272))
		shine := math.Abs(x) / (.42 - .25*(y-line))
		c = c.light(hex(0xFFD9A0), .8*step(1, .2, shine)*(.5+.5*math.Sin(y*60)))
	}
	return c.lay(hex(0xFFF6E2), inside(math.Abs(y-line)-.012)*step(1, .5, math.Abs(x)))
}

// mountain has snow and a lake below it.
func mountain(x, y float64) rgb {
	c := sweep(y, hex(0xAFC6E0), hex(0xE4EAF0))
	rough := (sky.Noise(x*5+3, 1, 4) - .5) * .16
	top := -.62 + math.Abs(x-.02)*1.05 + rough
	side := -.18 + math.Abs(x+.62)*.75 + rough
	c = c.lay(hex(0x8CA5C2), inside(side-y))
	rock := hex(0x5B7596).lay(hex(0x35496A), step(-.05, .08, x-.02+(sky.Noise(x*3, y*5, 3)-.5)*.3))
	c = c.lay(rock, inside(top-y))
	snow := -.2 + .1*math.Sin(x*17) + .06*math.Sin(x*31+1)
	white := hex(0xFFFFFF).lay(hex(0xBCCDE4), step(-.05, .08, x-.02+(sky.Noise(x*3, y*5, 3)-.5)*.3))
	c = c.lay(white, inside(top-y)*inside(y-snow))
	if y > .42 {
		c = hex(0x3F6E8F).lay(hex(0x9DBFD6), .7*step(.42, .95, y)*(.6+.4*math.Sin(y*70+x*3)))
	}
	return c.lay(hex(0x26405C), inside(math.Abs(y-.42)-.02))
}

// leaf is a young one against the light.
func leaf(x, y float64) rgb {
	c := sweep(y, hex(0xF2F4D8), hex(0xDCE9B4))
	sin, cos := math.Sincos(.75)
	u, v := x*cos+y*sin, -x*sin+y*cos // u along the leaf
	w := .37 * math.Pow(math.Max(0, 1-u*u/.6), .85) * (1 - .25*u)
	blade := hex(0x7DB04A).lay(hex(0x4F8A3A), step(-.01, .01, v))
	vein := math.Abs(math.Mod(math.Abs(v)*.8-u+10, .19)-.095) - .008
	blade = blade.lay(hex(0xB9D77E), .75*inside(vein))
	c = c.lay(blade, inside(math.Abs(v)-w)*inside(math.Abs(u)-.77))
	return c.lay(hex(0xE3F0BC), inside(segment(u, v, -.74, 0, .7, 0)-.012)).lay(hex(0x5E8F3C), inside(segment(u, v, .72, 0, .98, .06)-.022))
}
