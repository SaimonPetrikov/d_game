package resolve_collision

import (
	"fmt"
	"math"
	"sort"
	"testing"
)

const hitTol = 0.5 // допуск из-за «+1» в IntersectionPointsLine

func rect(x, y, w, h float64) *ConvexPolygon { return NewRectangle(x, y, w, h) }

// AC-3.1
func TestSegmentPolygonHit(t *testing.T) {
	t.Parallel()
	wall := rect(80, 80, 16, 16)
	tests := []struct {
		name       string
		from, to   Vector
		poly       *ConvexPolygon
		wantHit    bool
		wantPoint  Vector
		wantNormal Vector
		wantDist   float64
		tol        float64
	}{
		{"перпендикулярно слева", Vector{X: 60, Y: 88}, Vector{X: 100, Y: 88}, wall, true, Vector{X: 80, Y: 88}, Vector{X: -1}, 20, hitTol},
		{"перпендикулярно справа налево", Vector{X: 120, Y: 88}, Vector{X: 70, Y: 88}, wall, true, Vector{X: 96, Y: 88}, Vector{X: 1}, 24, hitTol},
		{"сверху вниз", Vector{X: 88, Y: 60}, Vector{X: 88, Y: 100}, wall, true, Vector{X: 88, Y: 80}, Vector{Y: -1}, 20, hitTol},
		{"снизу вверх", Vector{X: 88, Y: 120}, Vector{X: 88, Y: 70}, wall, true, Vector{X: 88, Y: 96}, Vector{Y: 1}, 24, hitTol},
		{"промах мимо", Vector{X: 60, Y: 40}, Vector{X: 100, Y: 40}, wall, false, Vector{}, Vector{}, 0, 0},
		{"промах: отрезок параллелен грани рядом", Vector{X: 60, Y: 97}, Vector{X: 120, Y: 97}, wall, false, Vector{}, Vector{}, 0, 0},
		{"отрезок кончается до грани", Vector{X: 60, Y: 88}, Vector{X: 75, Y: 88}, wall, false, Vector{}, Vector{}, 0, 0},
		{"отрезок направлен от стены", Vector{X: 60, Y: 88}, Vector{X: 20, Y: 88}, wall, false, Vector{}, Vector{}, 0, 0},
		{"диагональ через угол", Vector{X: 70, Y: 70}, Vector{X: 90, Y: 90}, wall, true, Vector{X: 80, Y: 80}, Vector{X: -1}, math.Hypot(10, 10), hitTol},
		{"старт внутри полигона", Vector{X: 88, Y: 88}, Vector{X: 120, Y: 88}, wall, true, Vector{X: 88, Y: 88}, Vector{X: -1}, 0, 1e-9},
		{"старт внутри, вверх", Vector{X: 88, Y: 88}, Vector{X: 88, Y: 40}, wall, true, Vector{X: 88, Y: 88}, Vector{Y: 1}, 0, 1e-9},
		{"цель 8x8, целиком пересечена за шаг 15 px", Vector{X: 75, Y: 84}, Vector{X: 90, Y: 84}, rect(80, 80, 8, 8), true, Vector{X: 80, Y: 84}, Vector{X: -1}, 5, hitTol},
		{"шаг 36 px сквозь стену 16 px", Vector{X: 70, Y: 88}, Vector{X: 106, Y: 88}, wall, true, Vector{X: 80, Y: 88}, Vector{X: -1}, 10, hitTol},
		{"шаг 36 px вертикально сквозь стену", Vector{X: 88, Y: 70}, Vector{X: 88, Y: 106}, wall, true, Vector{X: 88, Y: 80}, Vector{Y: -1}, 10, hitTol},
		{"наклонный под углом 30°", Vector{X: 60, Y: 78}, Vector{X: 100, Y: 101}, wall, true, Vector{X: 80, Y: 89.5}, Vector{X: -1}, 20 / math.Cos(math.Atan2(23, 40)), 1.0},
		{"большие координаты", Vector{X: 1e5 - 20, Y: 1e5 + 8}, Vector{X: 1e5 + 20, Y: 1e5 + 8}, rect(1e5, 1e5, 16, 16), true, Vector{X: 1e5, Y: 1e5 + 8}, Vector{X: -1}, 20, 1.0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, ok := SegmentPolygonHit(tt.from, tt.to, tt.poly)
			if ok != tt.wantHit {
				t.Fatalf("hit = %v, want %v (got %+v)", ok, tt.wantHit, got)
			}
			if !ok {
				return
			}
			if math.Abs(got.Point.X-tt.wantPoint.X) > tt.tol || math.Abs(got.Point.Y-tt.wantPoint.Y) > tt.tol {
				t.Errorf("Point = %v, want %v ±%v", got.Point, tt.wantPoint, tt.tol)
			}
			if math.Abs(got.Dist-tt.wantDist) > tt.tol+0.5 {
				t.Errorf("Dist = %v, want %v", got.Dist, tt.wantDist)
			}
			if math.Abs(got.Normal.X-tt.wantNormal.X) > 1e-6 || math.Abs(got.Normal.Y-tt.wantNormal.Y) > 1e-6 {
				t.Errorf("Normal = %v, want %v", got.Normal, tt.wantNormal)
			}
			// нормаль всегда «навстречу» отрезку
			if dir := tt.to.Sub(tt.from).Unit(); got.Normal.Dot(dir) > 1e-9 {
				t.Errorf("нормаль %v не направлена навстречу отрезку %v", got.Normal, dir)
			}
		})
	}
}

func TestSegmentPolygonHit_ZeroLengthOutside(t *testing.T) {
	t.Parallel()
	_, ok := SegmentPolygonHit(Vector{X: 10, Y: 10}, Vector{X: 10, Y: 10}, rect(80, 80, 16, 16))
	if ok {
		t.Error("нулевой отрезок вне полигона не должен давать попадание")
	}
}

// Перпендикулярные попадания в стену 16x16 при разных входных высотах и скоростях шага.
func TestSegmentPolygonHit_PerpendicularSweep(t *testing.T) {
	t.Parallel()
	wall := rect(80, 80, 16, 16)
	for _, y := range []float64{81, 84, 88, 92, 95} {
		for _, step := range []float64{15, 36, 60} {
			t.Run(fmt.Sprintf("y=%v/step=%v", y, step), func(t *testing.T) {
				t.Parallel()
				from := Vector{X: 79 - step/2, Y: y}
				to := Vector{X: from.X + step, Y: y}
				got, ok := SegmentPolygonHit(from, to, wall)
				if !ok {
					t.Fatalf("нет попадания: %v → %v", from, to)
				}
				if math.Abs(got.Point.X-80) > hitTol || math.Abs(got.Point.Y-y) > hitTol {
					t.Errorf("Point = %v, want (80, %v)", got.Point, y)
				}
			})
		}
	}
}

// AC-3.2: из нескольких полигонов выбирается ближайший по Dist.
func TestSegmentPolygonHit_NearestOfSeveral(t *testing.T) {
	t.Parallel()
	npc := rect(50, 84, 8, 8)    // 50..58
	wall := rect(80, 80, 16, 16) // 80..96
	tests := []struct {
		name     string
		from, to Vector
		polys    []*ConvexPolygon
		wantIdx  int
		wantDist float64
	}{
		{"NPC перед стеной", Vector{X: 40, Y: 88}, Vector{X: 120, Y: 88}, []*ConvexPolygon{wall, npc}, 1, 10},
		{"стена перед NPC", Vector{X: 40, Y: 88}, Vector{X: 130, Y: 88}, []*ConvexPolygon{rect(110, 84, 8, 8), wall}, 1, 40},
		{"порядок полигонов не важен", Vector{X: 40, Y: 88}, Vector{X: 120, Y: 88}, []*ConvexPolygon{npc, wall}, 0, 10},
		{"NPC за отрезком не учитывается", Vector{X: 40, Y: 88}, Vector{X: 45, Y: 88}, []*ConvexPolygon{npc, wall}, -1, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			best, bestIdx := SegmentHit{}, -1
			for idx, p := range tt.polys {
				h, ok := SegmentPolygonHit(tt.from, tt.to, p)
				if ok && (bestIdx < 0 || h.Dist < best.Dist) {
					best, bestIdx = h, idx
				}
			}
			if bestIdx != tt.wantIdx {
				t.Fatalf("выбран индекс %d, want %d", bestIdx, tt.wantIdx)
			}
			if bestIdx >= 0 && math.Abs(best.Dist-tt.wantDist) > 1 {
				t.Errorf("Dist = %v, want %v", best.Dist, tt.wantDist)
			}
		})
	}
}

func addObj(sp *Space, x, y, w, h float64, tags ...string) *Object {
	o := NewObject(x, y, w, h, tags...)
	sp.Add(o)
	return o
}

func names(objs []*Object, m map[*Object]string) []string {
	out := make([]string, 0, len(objs))
	for _, o := range objs {
		out = append(out, m[o])
	}
	sort.Strings(out)
	return out
}

// AC-3.3
func TestObjectsAlongSegment(t *testing.T) {
	t.Parallel()
	sp := NewSpace(480, 480, 16, 16)
	a := addObj(sp, 2, 2, 8, 8, "enemy")   // клетка (0,0)
	b := addObj(sp, 20, 2, 24, 8, "enemy") // клетки (1,0)-(2,0): занимает 2 клетки
	c := addObj(sp, 52, 2, 8, 8, "solid")  // клетка (3,0)
	d := addObj(sp, 2, 100, 8, 8, "enemy") // далеко по Y, клетка (0,6)
	e := addObj(sp, 20, 2, 8, 8, "corpse") // клетка (1,0), другой тег
	names0 := map[*Object]string{a: "a", b: "b", c: "c", d: "d", e: "e"}

	tests := []struct {
		name     string
		from, to Vector
		tags     []string
		want     []string
	}{
		{"отрезок внутри одной клетки", Vector{X: 3, Y: 4}, Vector{X: 9, Y: 6}, []string{"enemy"}, []string{"a"}},
		{"точка (from == to)", Vector{X: 4, Y: 4}, Vector{X: 4, Y: 4}, []string{"enemy"}, []string{"a"}},
		{"через 3 клетки, без дублей многоклеточного объекта", Vector{X: 3, Y: 4}, Vector{X: 40, Y: 4}, []string{"enemy"}, []string{"a", "b"}},
		{"несколько тегов — любой из них", Vector{X: 3, Y: 4}, Vector{X: 60, Y: 4}, []string{"enemy", "solid"}, []string{"a", "b", "c"}},
		{"через 4 клетки, только solid", Vector{X: 3, Y: 4}, Vector{X: 60, Y: 4}, []string{"solid"}, []string{"c"}},
		{"обратное направление", Vector{X: 60, Y: 4}, Vector{X: 3, Y: 4}, []string{"enemy"}, []string{"a", "b"}},
		{"без тегов — все объекты ячеек", Vector{X: 3, Y: 4}, Vector{X: 25, Y: 4}, nil, []string{"a", "b", "e"}},
		{"тег отсутствует", Vector{X: 3, Y: 4}, Vector{X: 60, Y: 4}, []string{"nope"}, []string{}},
		{"вертикальный отрезок до далёкого объекта", Vector{X: 4, Y: 4}, Vector{X: 4, Y: 104}, []string{"enemy"}, []string{"a", "d"}},
		{"пустая область", Vector{X: 200, Y: 200}, Vector{X: 220, Y: 220}, []string{"enemy"}, []string{}},
		{"за границами пространства", Vector{X: -50, Y: -50}, Vector{X: -10, Y: -10}, []string{"enemy"}, []string{}},
		{"частично за границей", Vector{X: -20, Y: 4}, Vector{X: 4, Y: 4}, []string{"enemy"}, []string{"a"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sp.ObjectsAlongSegment(tt.from, tt.to, tt.tags...)
			seen := map[*Object]bool{}
			for _, o := range got {
				if seen[o] {
					t.Errorf("дубль объекта %s", names0[o])
				}
				seen[o] = true
			}
			gn := names(got, names0)
			if fmt.Sprint(gn) != fmt.Sprint(tt.want) {
				t.Errorf("got %v, want %v", gn, tt.want)
			}
		})
	}
}

// AC-6.1
func TestReflect(t *testing.T) {
	t.Parallel()
	s := 1 / math.Sqrt2
	tests := []struct {
		name string
		v, n Vector
		want Vector
	}{
		{"лоб в лоб", Vector{X: 1}, Vector{X: -1}, Vector{X: -1}},
		{"под 45° от пола", Vector{X: s, Y: s}, Vector{Y: -1}, Vector{X: s, Y: -s}},
		{"вдоль поверхности не меняется", Vector{X: 1}, Vector{Y: 1}, Vector{X: 1}},
		{"нулевой вектор", Vector{}, Vector{X: 1}, Vector{}},
		{"большая скорость", Vector{X: 900, Y: 300}, Vector{X: -1}, Vector{X: -900, Y: 300}},
		{"нормаль по диагонали", Vector{X: 1}, Vector{X: s, Y: s}, Vector{Y: -1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := Reflect(tt.v, tt.n)
			if math.Abs(got.X-tt.want.X) > 1e-9 || math.Abs(got.Y-tt.want.Y) > 1e-9 {
				t.Errorf("Reflect(%v, %v) = %v, want %v", tt.v, tt.n, got, tt.want)
			}
		})
	}
}
