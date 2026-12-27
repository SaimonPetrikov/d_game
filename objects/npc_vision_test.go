package objects

import (
	"math"
	"testing"

	"d_game/config"
	"d_game/core/resolve_collision"
)

// AC-3.2
func TestAngleDiff(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		a, b float64
		want float64
	}{
		{"равные", 1, 1, 0},
		{"четверть", 0, math.Pi / 2, math.Pi / 2},
		{"противоположные", 0, math.Pi, math.Pi},
		{"через ±π", 3.0, -3.0, 2*math.Pi - 6},
		{"полный оборот", 0.5, 0.5 + 2*math.Pi, 0},
		{"много оборотов", 0.25, 0.75 + 20*math.Pi, 0.5},
		{"отрицательные", -0.5, -1.5, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			for _, got := range []float64{angleDiff(tt.a, tt.b), angleDiff(tt.b, tt.a)} {
				if math.Abs(got-tt.want) > 1e-9 || got < 0 || got > math.Pi {
					t.Errorf("angleDiff(%v, %v) = %v, want %v", tt.a, tt.b, got, tt.want)
				}
			}
		})
	}
}

// AC-3.1
func TestInVisionCone(t *testing.T) {
	t.Parallel()
	const half, rng, near = math.Pi / 3, 160.0, 24.0
	polar := func(a, d float64) Vector { return Vector{X: d * math.Cos(a), Y: d * math.Sin(a)} }
	tests := []struct {
		name   string
		to     Vector
		facing float64
		want   bool
	}{
		{"прямо", Vector{X: 100}, 0, true},
		{"за спиной", Vector{X: -100}, 0, false},
		{"за спиной вплотную", Vector{X: -20}, 0, true},
		{"ровно на круге", Vector{X: -24}, 0, true},
		{"чуть дальше круга", Vector{X: -24.01}, 0, false},
		{"на краю конуса", polar(half-1e-12, 100), 0, true},
		{"за краем конуса", polar(half+0.01, 100), 0, false},
		{"за краем конуса снизу", polar(-half-0.01, 100), 0, false},
		{"на дальности", Vector{X: 160}, 0, true},
		{"за дальностью", Vector{X: 160.5}, 0, false},
		{"нулевое расстояние", Vector{}, 0, true},
		{"переход через ±π", polar(-3.1, 100), 3.1, true},
		{"очень далеко", Vector{X: 1e9}, 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := inVisionCone(Vector{}, tt.to, tt.facing, half, rng, near); got != tt.want {
				t.Errorf("inVisionCone(%v, facing %v) = %v, want %v", tt.to, tt.facing, got, tt.want)
			}
		})
	}
}

func rectObject(x, y, w, h float64, tag string) *resolve_collision.Object {
	o := resolve_collision.NewObject(x, y, w, h, tag)
	o.SetShape(resolve_collision.NewRectangle(x, y, w, h))
	return o
}

// AC-3.3
func TestLineOfSight(t *testing.T) {
	t.Parallel()
	from, to := Vector{X: 8, Y: 40}, Vector{X: 120, Y: 40}
	tests := []struct {
		name     string
		objects  []*resolve_collision.Object
		from, to Vector
		want     bool
	}{
		{"пусто", nil, from, to, true},
		{"стена между", []*resolve_collision.Object{rectObject(48, 32, 16, 16, config.Solid)}, from, to, false},
		{"стена в стороне", []*resolve_collision.Object{rectObject(48, 64, 16, 16, config.Solid)}, from, to, true},
		{"стена за целью", []*resolve_collision.Object{rectObject(144, 32, 16, 16, config.Solid)}, from, to, true},
		{"стена по диагонали", []*resolve_collision.Object{rectObject(48, 48, 16, 16, config.Solid)}, Vector{X: 24, Y: 24}, Vector{X: 88, Y: 88}, false},
		{"пол не закрывает", []*resolve_collision.Object{rectObject(48, 32, 16, 16, "floor")}, from, to, true},
		{"from == to", []*resolve_collision.Object{rectObject(48, 32, 16, 16, config.Solid)}, from, from, true},
		{"solid без Shape пропускается", []*resolve_collision.Object{resolve_collision.NewObject(48, 32, 16, 16, config.Solid)}, from, to, true},
		{"вторая стена из двух", []*resolve_collision.Object{
			rectObject(48, 64, 16, 16, config.Solid), rectObject(80, 32, 16, 16, config.Solid)}, from, to, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			sp := resolve_collision.NewSpace(320, 160, 16, 16)
			for _, o := range tt.objects {
				sp.Add(o)
			}
			if got := lineOfSight(sp, tt.from, tt.to); got != tt.want {
				t.Errorf("lineOfSight = %v, want %v", got, tt.want)
			}
		})
	}
	t.Run("без Space видно всё", func(t *testing.T) {
		t.Parallel()
		if !lineOfSight(nil, from, to) {
			t.Error("want true")
		}
	})
}

// P3: в реакции и бою конус не нужен, дальность и стены — нужны.
func TestCanSee(t *testing.T) {
	t.Parallel()
	guard := centerOf(10, 5)
	tests := []struct {
		name  string
		ai    aiState
		walls []int
		dx    float64
		dead  bool
		want  bool
	}{
		{"патруль: впереди", aiPatrol, nil, 100, false, true},
		{"патруль: за спиной", aiPatrol, nil, -100, false, false},
		{"проверка: за спиной", aiInvestigate, nil, -100, false, false},
		{"осмотр: за спиной", aiLookAround, nil, -100, false, false},
		{"возврат: за спиной", aiReturn, nil, -100, false, false},
		{"реакция: за спиной", aiReact, nil, -100, false, true},
		{"бой: за спиной", aiCombat, nil, -100, false, true},
		{"бой: дальше дальности", aiCombat, nil, 170, false, false},
		{"бой: стена", aiCombat, []int{at(12, 5)}, 64, false, false},
		{"вплотную за стеной не виден", aiPatrol, []int{at(9, 5)}, -24, false, false},
		{"мёртвый игрок", aiCombat, nil, 40, true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			w := newWorld(t, tt.walls...)
			p := w.guard(t, 0, at(10, 5))
			pl := w.player(t, Vector{X: guard.X + tt.dx, Y: guard.Y})
			pl.dead = tt.dead
			p.ai = tt.ai
			target, ok := p.canSee()
			if ok != tt.want {
				t.Fatalf("canSee = %v, want %v", ok, tt.want)
			}
			if ok && target != pl.Center() {
				t.Errorf("target = %v, want %v", target, pl.Center())
			}
		})
	}
}
