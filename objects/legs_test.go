package objects

import (
	"math"
	"testing"

	"d_game/config"
)

// AC-6.1
func TestStripFrames(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name              string
		width, size, want int
	}{
		{"семь кадров", 112, 16, 7},
		{"пять кадров", 80, 16, 5},
		{"уже кадра", 15, 16, 0},
		{"ровно кадр", 16, 16, 1},
		{"остаток отбрасывается", 47, 16, 2},
		{"нулевая ширина", 0, 16, 0},
		{"нулевой кадр", 112, 0, 0},
		{"отрицательный кадр", 112, -16, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := stripFrames(tt.width, tt.size); got != tt.want {
				t.Errorf("stripFrames(%d, %d) = %d, want %d", tt.width, tt.size, got, tt.want)
			}
		})
	}
}

// AC-6.1
func TestWalkFrame(t *testing.T) {
	t.Parallel()
	const d, w = 5.0, 6
	f := config.LegsFeel{FrameDistance: d}
	tests := []struct {
		name   string
		stride float64
		f      config.LegsFeel
		frames int
		moving bool
		want   int
	}{
		{"начало движения", 0, f, w, true, 1},
		{"перед вторым кадром", d - 0.001, f, w, true, 1},
		{"второй кадр", d, f, w, true, 2},
		{"конец цикла", d*w - 0.001, f, w, true, w},
		{"цикл замкнулся", d * w, f, w, true, 1},
		{"большой путь", d*w*1000 + d*2, f, w, true, 3},
		{"покой", 12, f, w, false, 0},
		{"нет кадров шага", 12, f, 0, true, 0},
		{"пустая лента (n-1 = -1)", 12, f, -1, true, 0},
		{"FrameDistance 0", 12, config.LegsFeel{}, w, true, 1},
		{"FrameDistance < 0", 12, config.LegsFeel{FrameDistance: -1}, w, true, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := walkFrame(tt.stride, tt.f, tt.frames, tt.moving); got != tt.want {
				t.Errorf("walkFrame = %d, want %d", got, tt.want)
			}
		})
	}
}

// sameAngle сравнивает углы с точностью до 2π.
func sameAngle(a, b float64) bool { return math.Abs(math.Remainder(a-b, 2*math.Pi)) < 1e-9 }

// AC-6.2
func TestTurnTowards(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name              string
		cur, target, step float64
		want              float64
	}{
		{"3.0 → -3.0 через π: угол растёт", 3, -3, 0.1, 3.1},
		{"-3.0 → 3.0 через -π: угол убывает", -3, 3, 0.1, -3.1},
		{"вперёд без перехода", 0, 1, 0.25, 0.25},
		{"назад", 0, -1, 0.25, -0.25},
		{"не перелетает цель", 0, 0.1, 1, 0.1},
		{"ровно шаг", 0, 0.5, 0.5, 0.5},
		{"короткий переход через π доходит до цели", 3, -3, 1, -3},
		{"maxStep 0 — сразу цель", 1, -2, 0, -2},
		{"maxStep < 0 — сразу цель", 1, -2, -5, -2},
		{"уже на цели", 2, 2, 0.1, 2},
		{"цель отличается на 2π", 0, 2 * math.Pi, 0.1, 2 * math.Pi},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := turnTowards(tt.cur, tt.target, tt.step); math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("turnTowards(%v, %v, %v) = %v, want %v", tt.cur, tt.target, tt.step, got, tt.want)
			}
		})
	}
}

// AC-6.2
func TestLegsStep(t *testing.T) {
	t.Parallel()
	const delta = 0.125 // точные двоичные числа: порог без погрешности
	f := config.LegsFeel{MinSpeed: 8, TurnRate: 4}
	instant := config.LegsFeel{MinSpeed: 8}
	tests := []struct {
		name                  string
		angle, stride         float64
		step                  Vector
		delta                 float64
		f                     config.LegsFeel
		wantAngle, wantStride float64
		wantMoving            bool
	}{
		{"ровно порог — движется", 0, 0, Vector{X: 1}, delta, f, 0, 1, true},
		{"ниже порога — покой, угол сохранён", 2, 9, Vector{X: 0.99}, delta, f, 2, 0, false},
		{"без смещения", 1.5, 9, Vector{}, delta, f, 1.5, 0, false},
		{"без смещения и без порога", 1.5, 9, Vector{}, delta, config.LegsFeel{}, 1.5, 0, false},
		{"delta 0", 1.5, 9, Vector{X: 10}, 0, f, 1.5, 0, false},
		{"delta < 0", 1.5, 9, Vector{X: 10}, -1, f, 1.5, 0, false},
		{"путь накапливается по длине шага", 0, 10, Vector{X: 3, Y: 4}, delta, instant, math.Atan2(4, 3), 15, true},
		{"поворот ограничен TurnRate*delta", 0, 0, Vector{Y: 2}, delta, f, 0.5, 2, true},
		{"мгновенный поворот назад", 0, 0, Vector{X: -2}, delta, instant, math.Pi, 2, true},
		{"вверх", 0, 0, Vector{Y: -2}, delta, instant, -math.Pi / 2, 2, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			angle, stride, moving := legsStep(tt.angle, tt.stride, tt.step, tt.delta, tt.f)
			if !sameAngle(angle, tt.wantAngle) || math.Abs(stride-tt.wantStride) > 1e-9 || moving != tt.wantMoving {
				t.Errorf("= (%v, %v, %v), want (%v, %v, %v)", angle, stride, moving, tt.wantAngle, tt.wantStride, tt.wantMoving)
			}
		})
	}
}
