package primitive

import (
	"math"

	"github.com/fogleman/gg"
)

// Triangle is a triangle with integer vertices.
type Triangle struct {
	Worker *Worker
	X1, Y1 int
	X2, Y2 int
	X3, Y3 int
}

// NewRandomTriangle returns a valid triangle near a random point.
func NewRandomTriangle(worker *Worker) *Triangle {
	t := &Triangle{Worker: worker}
	t.randomize()
	return t
}

func (t *Triangle) randomize() {
	worker := t.Worker
	rnd := worker.Rnd
	x1 := rnd.Intn(worker.W)
	y1 := rnd.Intn(worker.H)
	x2 := x1 + rnd.Intn(31) - 15
	y2 := y1 + rnd.Intn(31) - 15
	x3 := x1 + rnd.Intn(31) - 15
	y3 := y1 + rnd.Intn(31) - 15
	*t = Triangle{worker, x1, y1, x2, y2, x3, y3}
	t.Mutate()
}

// A triangle owns no slices. Saving its value keeps rejected moves off the heap.
func (t *Triangle) climb(state *State, maxAge int) {
	for age := 0; age < maxAge; age++ {
		previous := *t
		t.Mutate()
		alpha := state.Alpha
		if state.MutateAlpha {
			alpha = clampInt(alpha+t.Worker.Rnd.Intn(21)-10, 1, 255)
		}
		score := t.Worker.Energy(t, alpha)
		if score >= state.Score {
			*t = previous
			continue
		}
		state.Alpha, state.Score = alpha, score
		age = -1
	}
}

// Draw adds the shape to the path of dc; dc applies the scale.
func (t *Triangle) Draw(dc *gg.Context, _ float64) {
	dc.LineTo(float64(t.X1), float64(t.Y1))
	dc.LineTo(float64(t.X2), float64(t.Y2))
	dc.LineTo(float64(t.X3), float64(t.Y3))
	dc.ClosePath()
	dc.Fill()
}

// SVG returns the element of the shape with attrs added.
func (t *Triangle) SVG(attrs string) string {
	xs := []float64{float64(t.X1), float64(t.X2), float64(t.X3)}
	ys := []float64{float64(t.Y1), float64(t.Y2), float64(t.Y3)}
	return buildSVGElement("path", attrs, "d=\""+closedSVGPath(xs, ys)+"\"")
}

// Copy returns an independent copy.
func (t *Triangle) Copy() Shape {
	a := *t
	return &a
}

// Mutate moves one vertex, repeating until the triangle is valid.
func (t *Triangle) Mutate() {
	w := t.Worker.W
	h := t.Worker.H
	rnd := t.Worker.Rnd
	const m = 16
	for {
		switch rnd.Intn(3) {
		case 0:
			t.X1 = clampInt(t.X1+int(rnd.NormFloat64()*16), -m, w-1+m)
			t.Y1 = clampInt(t.Y1+int(rnd.NormFloat64()*16), -m, h-1+m)
		case 1:
			t.X2 = clampInt(t.X2+int(rnd.NormFloat64()*16), -m, w-1+m)
			t.Y2 = clampInt(t.Y2+int(rnd.NormFloat64()*16), -m, h-1+m)
		case 2:
			t.X3 = clampInt(t.X3+int(rnd.NormFloat64()*16), -m, w-1+m)
			t.Y3 = clampInt(t.Y3+int(rnd.NormFloat64()*16), -m, h-1+m)
		}
		if t.Valid() {
			break
		}
	}
}

// Valid requires all angles above 15 degrees.
func (t *Triangle) Valid() bool {
	// All vertices share |cross|, so the largest dot gives the smallest angle.
	// 1/4 < tan(15 degrees) < 1/3. Keep the angle test near the cutoff for ties.
	ux, uy := float64(t.X2-t.X1), float64(t.Y2-t.Y1)
	vx, vy := float64(t.X3-t.X1), float64(t.Y3-t.Y1)
	wx, wy := float64(t.X3-t.X2), float64(t.Y3-t.Y2)
	cross := math.Abs(ux*vy - uy*vx)
	dot := max(ux*vx+uy*vy, -ux*wx-uy*wy, vx*wx+vy*wy)
	if 4*cross <= dot {
		return false
	}
	if 3*cross >= dot {
		return true
	}
	return t.validByAngles()
}

func (t *Triangle) validByAngles() bool {
	const minDegrees = 15
	var a1, a2, a3 float64
	{
		x1 := float64(t.X2 - t.X1)
		y1 := float64(t.Y2 - t.Y1)
		x2 := float64(t.X3 - t.X1)
		y2 := float64(t.Y3 - t.Y1)
		d1 := math.Sqrt(x1*x1 + y1*y1)
		d2 := math.Sqrt(x2*x2 + y2*y2)
		x1 /= d1
		y1 /= d1
		x2 /= d2
		y2 /= d2
		a1 = degrees(math.Acos(x1*x2 + y1*y2))
	}
	{
		x1 := float64(t.X1 - t.X2)
		y1 := float64(t.Y1 - t.Y2)
		x2 := float64(t.X3 - t.X2)
		y2 := float64(t.Y3 - t.Y2)
		d1 := math.Sqrt(x1*x1 + y1*y1)
		d2 := math.Sqrt(x2*x2 + y2*y2)
		x1 /= d1
		y1 /= d1
		x2 /= d2
		y2 /= d2
		a2 = degrees(math.Acos(x1*x2 + y1*y2))
	}
	a3 = 180 - a1 - a2
	return a1 > minDegrees && a2 > minDegrees && a3 > minDegrees
}

// Rasterize returns the covered scanlines, cropped to the image.
func (t *Triangle) Rasterize() []Scanline {
	buf := t.Worker.Lines[:0]
	lines := rasterizeTriangle(t.X1, t.Y1, t.X2, t.Y2, t.X3, t.Y3, buf)
	return cropScanlines(lines, t.Worker.W, t.Worker.H)
}

func rasterizeTriangle(x1, y1, x2, y2, x3, y3 int, buf []Scanline) []Scanline {
	if y1 > y3 {
		x1, x3 = x3, x1
		y1, y3 = y3, y1
	}
	if y1 > y2 {
		x1, x2 = x2, x1
		y1, y2 = y2, y1
	}
	if y2 > y3 {
		x2, x3 = x3, x2
		y2, y3 = y3, y2
	}
	if y2 == y3 {
		return rasterizeTriangleBottom(x1, y1, x2, y2, x3, y3, buf)
	} else if y1 == y2 {
		return rasterizeTriangleTop(x1, y1, x2, y2, x3, y3, buf)
	}
	x4 := x1 + int((float64(y2-y1)/float64(y3-y1))*float64(x3-x1))
	y4 := y2
	buf = rasterizeTriangleBottom(x1, y1, x2, y2, x4, y4, buf)
	buf = rasterizeTriangleTop(x2, y2, x4, y4, x3, y3, buf)
	return buf
}

func rasterizeTriangleBottom(x1, y1, x2, y2, x3, y3 int, buf []Scanline) []Scanline {
	s1 := float64(x2-x1) / float64(y2-y1)
	s2 := float64(x3-x1) / float64(y3-y1)
	ax := float64(x1)
	bx := float64(x1)
	for y := y1; y <= y2; y++ {
		a := int(ax)
		b := int(bx)
		ax += s1
		bx += s2
		if a > b {
			a, b = b, a
		}
		buf = append(buf, Scanline{y, a, b, 0xffff})
	}
	return buf
}

func rasterizeTriangleTop(x1, y1, x2, y2, x3, y3 int, buf []Scanline) []Scanline {
	s1 := float64(x3-x1) / float64(y3-y1)
	s2 := float64(x3-x2) / float64(y3-y2)
	ax := float64(x3)
	bx := float64(x3)
	for y := y3; y > y1; y-- {
		ax -= s1
		bx -= s2
		a := int(ax)
		b := int(bx)
		if a > b {
			a, b = b, a
		}
		buf = append(buf, Scanline{y, a, b, 0xffff})
	}
	return buf
}
