package avatars

import (
	"math"

	"github.com/Hale-Linux/brand/sky"
)

var ivory, bronze = hex(0xF3E9DA), hex(0xC6A06A)

// eclipse is the ring of Hale around a dark moon.
func eclipse(x, y float64) rgb {
	c := sweep(y, hex(0x17191D), hex(0x24272C)).lay(hex(0x3A3D43), .5*cloud(x, y, 3))
	c = c.lay(hex(0x0C0D0F), inside(disc(x, y, 0, 0, .5)))
	out := disc(x, y, 0, 0, .5)
	if out > 0 {
		c = c.light(bronze, .8*math.Exp(-out/.07)+.5*math.Exp(-out/.28))
	}
	bead := math.Hypot(x+.36, y+.36)
	c = c.lay(ivory, inside(math.Abs(out)-.014))
	return c.light(ivory, .95*math.Exp(-bead*bead/.004)+.4*math.Exp(-bead/.1))
}

// crescent is a new moon in a deep blue evening.
func crescent(x, y float64) rgb {
	c := sweep(y, hex(0x16264F), hex(0x2C4A86), hex(0x5F7FB4))
	if disc(x, y, -.02, 0, .56) > .03 { // no star shines through the moon
		c = c.stars(x, y, 7, 14, .6)
	}
	d := math.Max(disc(x, y, -.02, 0, .56), -disc(x, y, .24, -.12, .47))
	c = c.light(hex(0xBFD0F0), .4*math.Exp(-math.Max(0, d)/.12))
	return c.lay(hex(0xFBF3E2), inside(d))
}

// planet has a ring of its own.
func planet(x, y float64) rgb {
	c := sweep(y, hex(0x3A1F3D), hex(0x6B3558)).stars(x, y, 23, 16, .95)
	sin, cos := math.Sincos(-.38)
	u, v := x*cos-y*sin, x*sin+y*cos
	band := math.Abs(oval(u, v, 0, 0, .82, .2)) - .035
	ringed := func(c rgb) rgb { return c.lay(hex(0xF4D9C6), .95*inside(band)) }
	if v < 0 {
		c = ringed(c)
	}
	ball := disc(x, y, 0, 0, .46)
	stripes := .5 + .5*math.Sin(v*17+1.4*sky.Noise(u*2, v*5, 3)*3)
	surface := hex(0xE58E73).lay(hex(0xF2B48E), stripes*.7).lay(hex(0x7A2F4C), .75*step(-.1, .75, x*.7+y*.6))
	c = c.lay(surface, inside(ball))
	if v >= 0 {
		c = c.lay(hex(0x4A1E3A), .5*inside(ball)*inside(math.Abs(oval(u, v-.05, 0, 0, .82, .2))-.035))
		c = ringed(c)
	}
	return c
}

// aurora are curtains of green light above a dark shore.
func aurora(x, y float64) rgb {
	c := sweep(y, hex(0x0B1A2A), hex(0x123A44), hex(0x1C5650)).stars(x, y, 41, 18, .2)
	for k := range 3 {
		f := float64(k)
		foot := .32 - .24*f + .2*math.Sin(x*2.3+f*1.9) + .1*math.Sin(x*5.1+f)
		up := foot - y
		if up > 0 {
			ray := .55 + .45*sky.Noise(x*9+f*7, y*.6, 3)*1.4
			light := hex(0x4BE6A2).lay(hex(0x8E7BE8), step(.1, .75, up))
			c = c.light(light, (.85-.16*f)*ray*math.Exp(-up/.3)*step(0, .05, up))
		}
	}
	hill := .55 + .1*math.Sin(x*2.6+.8) + .05*math.Sin(x*6)
	return c.lay(hex(0x07131A), inside(hill-y))
}

// comet crosses a violet sky.
func comet(x, y float64) rgb {
	c := sweep(y, hex(0x2A1E5C), hex(0x5A3F9E), hex(0x9A74C8)).stars(x, y, 5, 12, .9)
	const hx, hy = .3, .28
	sin, cos := math.Sincos(math.Pi * 1.23)
	u, v := (x-hx)*cos+(y-hy)*sin, -(x-hx)*sin+(y-hy)*cos
	if u > -.2 {
		for _, tail := range [][3]float64{{0, .055, .95}, {.16, .035, .5}, {-.13, .03, .4}} {
			w := tail[1] + math.Max(0, u)*.13
			c = c.light(hex(0xF6E7FF), tail[2]*math.Exp(-math.Pow((v-tail[0]*math.Max(0, u))/w, 2))*step(1.6, 0, u)*step(-.12, .05, u))
		}
	}
	d := math.Hypot(x-hx, y-hy)
	c = c.light(ivory, .8*math.Exp(-d/.12))
	return c.lay(hex(0xFFFBF2), inside(d-.115))
}

// lighthouse sends its light over the evening sea.
func lighthouse(x, y float64) rgb {
	c := sweep(y, hex(0x23405C), hex(0x4A7391), hex(0xE3B48C))
	const lamp = -.42
	for _, side := range []float64{-1, 1} {
		if u := x * side; u > 0 {
			beam := math.Abs(y-lamp+u*.12*side) / (.03 + u*.2)
			c = c.light(hex(0xFFE9B0), .75*math.Exp(-beam*beam*1.4)*step(1.3, .1, u))
		}
	}
	c = c.lay(hex(0x1E3A4E).lay(hex(0x6F8C98), .6*step(.62, .5, y)), inside(.48-y))
	wide := mix(.12, .2, (y+.3)/.9)
	tower := math.Max(math.Abs(x)-wide, math.Max(-.32-y, y-.62))
	wall := hex(0xF6EFE4)
	if math.Mod(y+2.02, .4) < .2 {
		wall = hex(0xC2503F)
	}
	c = c.lay(wall.lay(hex(0x4A3340), .45*step(-.02, .2, x)), inside(tower))
	c = c.lay(hex(0x26333F), inside(math.Max(math.Abs(x)-.17, math.Abs(y+.33)-.022)))
	c = c.lay(hex(0xFFF3C9), inside(math.Max(math.Abs(x)-.085, math.Abs(y-lamp)-.075)))
	c = c.lay(hex(0x26333F), inside(math.Max(math.Abs(x)-.13*(y+.66)/.17, math.Max(-.66-y, y+.49))))
	rock := .6 + .07*math.Sin(x*4+1) + .5*math.Max(0, math.Abs(x)-.45)
	return c.lay(hex(0x1B2A35), inside(rock-y))
}

// constellation are seven stars with lines between them.
func constellation(x, y float64) rgb {
	c := sweep(y, hex(0x0F1B33), hex(0x1C2F55)).lay(hex(0x35558F), .55*cloud(x*.8+y*.5, y*.5-x*.4, 9)).stars(x, y, 77, 26, .95)
	at := [][2]float64{{-.62, -.28}, {-.34, -.4}, {-.1, -.2}, {.14, -.02}, {.1, .36}, {.56, .42}, {.6, .02}}
	for _, l := range [][2]int{{0, 1}, {1, 2}, {2, 3}, {3, 4}, {4, 5}, {5, 6}, {6, 3}} {
		a, b := at[l[0]], at[l[1]]
		c = c.lay(hex(0x9FB9E6), .8*inside(segment(x, y, a[0], a[1], b[0], b[1])-.009))
	}
	for i, s := range at {
		r := []float64{.05, .04, .045, .055, .04, .06, .045}[i]
		d := math.Hypot(x-s[0], y-s[1])
		c = c.light(hex(0xCFE0FF), .8*math.Exp(-d/.07)).lay(hex(0xFFFDF6), inside(d-r))
	}
	return c
}

// cat looks at the full moon. It is seen from behind.
func cat(x, y float64) rgb {
	c := sweep(y, hex(0x3B4A52), hex(0x73868A))
	d := disc(x, y, .06, -.1, .66)
	c = c.light(hex(0xF7E6C0), .5*math.Exp(-math.Max(0, d)/.16))
	moon := hex(0xF8E7C2).lay(hex(0xE2C692), .7*step(.45, .65, sky.Noise(x*2.4+4, y*2.4+2, 3)))
	c = c.lay(moon, inside(d))
	fur := hex(0x23272B)
	body := oval(x, y, -.02, .42, .27, .4)
	head := oval(x, y, -.02, -.1, .19, .165)
	c = c.lay(fur, inside(body)).lay(fur, inside(head))
	for _, side := range []float64{-1, 1} {
		u := (x+.02)*side - .11
		ear := math.Max(-.36-y, math.Max(y+.12, math.Abs(u+(y+.36)*-.06)-(y+.36)*.4))
		c = c.lay(fur, inside(ear))
	}
	tail := math.Abs(math.Hypot(x-.3, y-.36)-.22) - .042
	if x > .2 {
		c = c.lay(fur, inside(tail)*step(.16, .24, x))
	}
	return c.lay(fur, inside(.64+.03*math.Sin(x*3)-y))
}
