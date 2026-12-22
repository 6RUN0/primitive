package primitive

import (
	"fmt"
	"image"
	"testing"
)

// TestTriangleAngleBounds checks both windings, coincident vertices and thin triangles.
func TestTriangleAngleBounds(t *testing.T) {
	for x := -10; x <= 10; x++ {
		for y := -10; y <= 10; y++ {
			for u := -10; u <= 10; u++ {
				for v := -10; v <= 10; v++ {
					shape := Triangle{X2: x, Y2: y, X3: u, Y3: v}
					if shape.Valid() != shape.validByAngles() {
						t.Fatalf("angle bounds disagree for %+v", shape)
					}
				}
			}
		}
	}
}

// TestTriangleSearchMatchesGeneric pins the random stream, undo and alpha
// mutations against the public state operations, including ties.
func TestTriangleSearchMatchesGeneric(t *testing.T) {
	for _, alpha := range []int{0, 1, 128, 255} {
		model := NewModel(buildNoisyTarget(96, 80), Color{128, 128, 128, 255}, 96, 1, 9)
		got := model.Workers[0]
		want := NewWorker(model.Target, deriveWorkerSeed(9, 0))
		want.tables, want.isOpaque = model.tables, true
		for step := 0; step < 8; step++ {
			for _, worker := range []*Worker{got, want} {
				worker.Init(model.Current, model.Score)
				worker.isEstimating = step%2 == 0
			}
			best := want.RandomState(ShapeTypeTriangle, alpha, 0.5)
			best.Energy()
			for i := 1; i < 32; i++ {
				next := want.RandomState(ShapeTypeTriangle, alpha, 0.5)
				if next.Energy() < best.Energy() {
					best = next
				}
			}
			best = HillClimb(best, 30).(*State)
			want.finalEnergy(best)
			result := got.BestHillClimbState(ShapeTypeTriangle, alpha, 32, 30, 1, 0.5)
			if result.Shape.SVG("") != best.Shape.SVG("") || result.Alpha != best.Alpha ||
				result.Score != best.Score || got.Counter != want.Counter || got.Rnd.Int63() != want.Rnd.Int63() {
				t.Fatalf("alpha %d step %d: triangle search differs from generic climb", alpha, step)
			}
			model.Add(result.Shape, result.Alpha)
		}
	}
}

// TestFullCoverageEstimateMatchesSpans catches rounding changes that break ties.
func TestFullCoverageEstimateMatchesSpans(t *testing.T) {
	model := NewModel(buildNoisyTarget(128, 96), Color{90, 110, 150, 255}, 128, 1, 7)
	worker := model.Workers[0]
	for _, mode := range []ShapeType{ShapeTypeTriangle, ShapeTypeRectangle, ShapeTypeRotatedRectangle, ShapeTypeEllipse, ShapeTypeCircle} {
		model.Step(mode, 128, 0, 0.5)
		worker.Init(model.Current, model.Score)
		worker.isEstimating = true
		for alpha := 1; alpha <= 255; alpha++ {
			shape := worker.RandomState(mode, alpha, 0.5).Shape
			want := worker.estimateEnergy(shape.Rasterize(), alpha)
			if got := worker.Energy(shape, alpha); got != want {
				t.Fatalf("mode %d alpha %d: got %v, want %v", mode, alpha, got, want)
			}
		}
	}
}

// BenchmarkStep repeats the same 20-step search so that faster runs do not
// spend a larger fraction of their time fitting small residual details.
func BenchmarkStep(b *testing.B) {
	target := buildNoisyTarget(256, 256)
	for _, mode := range []ShapeType{ShapeTypeTriangle, ShapeTypeRotatedEllipse} {
		for _, workers := range []int{1, 8} {
			b.Run(fmt.Sprintf("mode=%d/j=%d", mode, workers), func(b *testing.B) {
				b.ReportAllocs()
				var model *Model
				for step := 0; b.Loop(); step++ {
					if step%20 == 0 {
						b.StopTimer()
						model = NewModel(target, Color{128, 128, 128, 255}, 256, workers, 1)
						b.StartTimer()
					}
					model.Step(mode, 128, 0, 0.5)
				}
			})
		}
	}
}

// BenchmarkEnergy prices one candidate on each path through Worker.Energy. The
// frozen kernels of energy_reference_test.go are the base for benchstat.
//
//	go test ./primitive -run '^$' -bench Energy -benchtime 30000x -count 6
func BenchmarkEnergy(b *testing.B) {
	model := NewModel(buildNoisyTarget(256, 256), Color{128, 128, 128, 255}, 256, 1, 1)
	worker := model.Workers[0]
	for step := 0; step < 3; step++ {
		model.Step(ShapeTypeTriangle, 128, 0, 0.5)
	}
	worker.Init(model.Current, model.Score)
	buffer := image.NewRGBA(model.Target.Bounds())
	paths := []struct {
		name   string
		energy func(shape Shape) float64
	}{
		{"reference", func(shape Shape) float64 { return refEnergyInto(buffer, worker, shape, 128) }},
		{"kernels", func(shape Shape) float64 {
			tables := worker.tables
			worker.tables = nil
			energy := worker.Energy(shape, 128)
			worker.tables = tables
			return energy
		}},
		{"tables", func(shape Shape) float64 { return worker.Energy(shape, 128) }},
		{"moments", func(shape Shape) float64 {
			worker.isEstimating = true
			energy := worker.Energy(shape, 128)
			worker.isEstimating = false
			return energy
		}},
	}
	for _, shapeType := range allShapeTypes {
		shapes := make([]Shape, 256)
		for i := range shapes {
			shapes[i] = worker.RandomState(shapeType, 128, 0.5).Shape
		}
		for _, path := range paths {
			b.Run(fmt.Sprintf("mode=%d/path=%s", shapeType, path.name), func(b *testing.B) {
				b.ReportAllocs()
				var total float64
				for i := 0; b.Loop(); i++ {
					total += path.energy(shapes[i&255])
				}
				if total < 0 {
					b.Fatal("negative energy")
				}
			})
		}
	}
}
