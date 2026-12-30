package wintray

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
)

// The logo's tower (assets/icon.svg coordinates), drawn here so the tray needs no
// image files: solid when the vault is locked, outline when it is open.

type pt struct{ x, y float64 }

var tower = []pt{{32, 29}, {48, 23}, {48, 33}, {56, 30}, {56, 22}, {64, 19}, {72, 22}, {72, 30},
	{80, 33}, {80, 23}, {96, 29}, {96, 46}, {87, 55}, {96, 96}, {64, 87}, {32, 96}, {41, 55}, {32, 46}}

var keyholeStem = []pt{{59, 66}, {69, 66}, {73, 83}, {55, 83}}

func inside(p pt, poly []pt) bool {
	in := false
	for i, j := 0, len(poly)-1; i < len(poly); j, i = i, i+1 {
		a, b := poly[i], poly[j]
		if (a.y > p.y) != (b.y > p.y) && p.x < (b.x-a.x)*(p.y-a.y)/(b.y-a.y)+a.x {
			in = !in
		}
	}
	return in
}

func segmentDist(p, a, b pt) float64 {
	dx, dy := b.x-a.x, b.y-a.y
	t := math.Max(0, math.Min(1, ((p.x-a.x)*dx+(p.y-a.y)*dy)/(dx*dx+dy*dy)))
	return math.Hypot(p.x-a.x-t*dx, p.y-a.y-t*dy)
}

// ground is the curved line under the tower (a cubic Bézier), as segments.
var ground = func() (out []pt) {
	a, b, c, d := pt{21, 105}, pt{50, 89}, pt{78, 89}, pt{107, 105}
	for i := 0; i <= 16; i++ {
		t := float64(i) / 16
		u := 1 - t
		out = append(out, pt{u*u*u*a.x + 3*u*u*t*b.x + 3*u*t*t*c.x + t*t*t*d.x, u*u*u*a.y + 3*u*u*t*b.y + 3*u*t*t*c.y + t*t*t*d.y})
	}
	return
}()

func painted(p pt, unlocked bool) bool {
	const half = 4.0 // half the line width
	for i := 1; i < len(ground); i++ {
		if segmentDist(p, ground[i-1], ground[i]) <= half {
			return true
		}
	}
	keyhole := math.Hypot(p.x-64, p.y-62) <= 10.5 || inside(p, keyholeStem)
	if !unlocked {
		return inside(p, tower) && !keyhole
	}
	if keyhole {
		return true
	}
	for i, j := 0, len(tower)-1; i < len(tower); j, i = i, i+1 {
		if segmentDist(p, tower[i], tower[j]) <= half {
			return true
		}
	}
	return false
}

// iconPNG renders the tray icon in the brand orange, which reads on both the
// light and the dark taskbar.
func iconPNG(size int, unlocked bool) []byte {
	const sub = 4 // samples per pixel and axis, for smooth edges
	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	scale := 96 / float64(size)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			hits := 0
			for sy := 0; sy < sub; sy++ {
				for sx := 0; sx < sub; sx++ {
					p := pt{16 + (float64(x)+(float64(sx)+.5)/sub)*scale, 14 + (float64(y)+(float64(sy)+.5)/sub)*scale}
					if painted(p, unlocked) {
						hits++
					}
				}
			}
			img.SetNRGBA(x, y, color.NRGBA{R: 0xea, G: 0x58, B: 0x0c, A: uint8(hits * 255 / (sub * sub))})
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}
