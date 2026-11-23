package gobjects

import (
	"fmt"
	"math"
	"testing"

	"d_game/core/resolve_collision"
)

type vec = resolve_collision.Vector

const dt = 1.0 / 60.0

func TestMoveTowards(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		v, tgt   vec
		maxDelta float64
		want     vec
	}{
		{"догон на шаг", vec{X: 0}, vec{X: 10}, 3, vec{X: 3}},
		{"перелёт — ровно цель", vec{X: 0}, vec{X: 10}, 30, vec{X: 10}},
		{"шаг равен дистанции", vec{X: 0}, vec{X: 10}, 10, vec{X: 10}},
		{"нулевой шаг", vec{X: 1, Y: 2}, vec{X: 10}, 0, vec{X: 1, Y: 2}},
		{"отрицательный шаг трактуется как 0", vec{X: 1}, vec{X: 10}, -5, vec{X: 1}},
		{"уже в цели", vec{X: 5, Y: 5}, vec{X: 5, Y: 5}, 1, vec{X: 5, Y: 5}},
		{"диагональ 3-4-5", vec{}, vec{X: 3, Y: 4}, 2.5, vec{X: 1.5, Y: 2}},
		{"отрицательное направление", vec{X: 0}, vec{X: -10}, 4, vec{X: -4}},
		{"большие значения", vec{X: 1e9}, vec{X: -1e9}, 1e9, vec{X: 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := MoveTowards(tt.v, tt.tgt, tt.maxDelta)
			inDelta(t, tt.want.X, got.X, 1e-9)
			inDelta(t, tt.want.Y, got.Y, 1e-9)
		})
	}
}

func newBody(maxSpeed, accel, friction float64) *Object {
	return &Object{Body: Body{MaxSpeed: maxSpeed, Accel: accel, Friction: friction}}
}

// AC-1.1
func TestSteer_FramesToMaxSpeed(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name                      string
		maxSpeed, accel, friction float64
		wantAccelFrames           int
		wantStopFrames            int
	}{
		{"дефолты Feel.Player", 90, 1200, 1500, 5, 4},
		{"быстрый разгон: за 1 кадр", 90, 6000, 6000, 1, 1},
		{"кратные значения", 100, 1200, 1200, 5, 5},
		{"медленный", 10, 60, 60, 10, 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			o := newBody(tt.maxSpeed, tt.accel, tt.friction)
			frames := 0
			for o.Speed.X < tt.maxSpeed && frames < 1000 {
				o.Steer(vec{X: 1}, dt)
				frames++
			}
			equal(t, tt.wantAccelFrames, frames, "кадров разгона")
			inDelta(t, tt.maxSpeed, o.Speed.X, 1e-9)

			frames = 0
			for o.Speed.X != 0 && frames < 1000 {
				prev := o.Speed.X
				o.Steer(vec{}, dt)
				frames++
				greaterOrEqual(t, o.Speed.X, 0.0, "знак не меняется (было %v)", prev)
			}
			equal(t, tt.wantStopFrames, frames, "кадров торможения")
		})
	}
}

// AC-1.2
func TestSteer_DiagonalNotFasterThanMax(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		wish vec
	}{
		{"вправо-вниз", vec{X: 1, Y: 1}.Unit()},
		{"влево-вверх", vec{X: -1, Y: -1}.Unit()},
		{"неравная диагональ", vec{X: 1, Y: 0.3}.Unit()},
		{"ось", vec{X: 0, Y: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			o := newBody(90, 1200, 1500)
			for i := 0; i < 30; i++ {
				o.Steer(tt.wish, dt)
				lessOrEqual(t, o.Speed.Magnitude(), 90+1e-6)
			}
			inDelta(t, 90, o.Speed.Magnitude(), 1e-6)
		})
	}
}

func TestSteer_ChangeDirection(t *testing.T) {
	t.Parallel()
	o := newBody(90, 1200, 1500)
	o.Speed = vec{X: 90}
	o.Steer(vec{X: -1}, dt)
	inDelta(t, 70, o.Speed.X, 1e-9, "разворот идёт через торможение, а не мгновенно")
	lessOrEqual(t, o.Speed.Magnitude(), 90+1e-6)
}

func TestApplyFriction(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		speed    vec
		friction float64
		delta    float64
		want     vec
	}{
		{"уменьшает модуль", vec{X: 100}, 600, dt, vec{X: 90}},
		{"до нуля, не ниже", vec{X: 5}, 6000, dt, vec{}},
		{"направление сохраняется", vec{X: -30, Y: 40}, 1200, dt, vec{X: -18, Y: 24}},
		{"нулевая скорость", vec{}, 1000, dt, vec{}},
		{"нулевое трение", vec{X: 7}, 0, dt, vec{X: 7}},
		{"нулевая дельта", vec{X: 7}, 100, 0, vec{X: 7}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			o := newBody(0, 0, tt.friction)
			o.Speed = tt.speed
			o.ApplyFriction(tt.delta)
			inDelta(t, tt.want.X, o.Speed.X, 1e-9)
			inDelta(t, tt.want.Y, o.Speed.Y, 1e-9)
		})
	}
}

func TestApplyImpulse(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		start vec
		dv    vec
		want  vec
	}{
		{"из покоя", vec{}, vec{X: 200}, vec{X: 200}},
		{"суммируется", vec{X: 50, Y: 10}, vec{X: -20, Y: 5}, vec{X: 30, Y: 15}},
		{"превышает MaxSpeed", vec{X: 90}, vec{X: 500}, vec{X: 590}},
		{"нулевой импульс", vec{X: 1}, vec{}, vec{X: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			o := newBody(90, 1, 1)
			o.Speed = tt.start
			o.ApplyImpulse(tt.dv)
			equal(t, tt.want, o.Speed)
		})
	}
}

// testWorld — пространство 30x30 клеток по 16 px со стенами solid в заданных клетках.
func testWorld(t *testing.T, walls [][2]int) *resolve_collision.Space {
	t.Helper()
	sp := resolve_collision.NewSpace(480, 480, 16, 16)
	for _, w := range walls {
		o := resolve_collision.NewObject(float64(w[0]*16), float64(w[1]*16), 16, 16, "solid")
		o.SetShape(resolve_collision.NewRectangle(float64(w[0]*16), float64(w[1]*16), 16, 16))
		sp.Add(o)
	}
	return sp
}

func newMover(sp *resolve_collision.Space, x, y, size float64, speed vec) *Object {
	ro := resolve_collision.NewObject(x, y, size, size, "player")
	ro.SetShape(resolve_collision.NewRectangle(x, y, size, size))
	if sp != nil {
		sp.Add(ro)
	}
	return &Object{Object: ro, Speed: speed}
}

// AC-1.3, AC-1.4 и граничные случаи MoveAndSlide.
func TestMoveAndSlide(t *testing.T) {
	t.Parallel()
	column := [][2]int{{5, 3}, {5, 4}, {5, 5}, {5, 6}, {5, 7}, {5, 8}} // x 80..96, y 48..144
	tests := []struct {
		name         string
		walls        [][2]int
		x, y, size   float64
		speed        vec
		delta        float64
		frames       int
		wantX, wantY float64 // ожидаемая позиция, NaN — не проверять
		wantHitX     bool
		wantHitY     bool
		wantSpeedX0  bool // Speed.X обнулена
		wantSpeedY0  bool
	}{
		{
			name: "упор вправо вплотную", walls: column, x: 60, y: 82, size: 12,
			speed: vec{X: 300}, delta: dt, frames: 10,
			wantX: 68, wantY: 82, wantHitX: true, wantSpeedX0: true,
		},
		{
			name: "упор влево вплотную", walls: column, x: 120, y: 82, size: 12,
			speed: vec{X: -300}, delta: dt, frames: 10,
			wantX: 96, wantY: 82, wantHitX: true, wantSpeedX0: true,
		},
		{
			name: "упор вниз вплотную", walls: [][2]int{{4, 8}, {5, 8}, {6, 8}}, x: 82, y: 100, size: 12,
			speed: vec{Y: 300}, delta: dt, frames: 10,
			wantX: 82, wantY: 116, wantHitY: true, wantSpeedY0: true,
		},
		{
			name: "упор вверх вплотную", walls: [][2]int{{4, 3}, {5, 3}, {6, 3}}, x: 82, y: 70, size: 12,
			speed: vec{Y: -300}, delta: dt, frames: 10,
			wantX: 82, wantY: 64, wantHitY: true, wantSpeedY0: true,
		},
		{
			name: "AC-1.3 диагональ в стену: скольжение по Y", walls: column, x: 60, y: 70, size: 12,
			speed: vec{X: 300, Y: 60}, delta: dt, frames: 10,
			wantX: 68, wantY: 80, wantHitX: true, wantSpeedX0: true,
		},
		{
			name: "AC-1.4 3000 px/с не туннелирует стену 16 px", walls: column, x: 60, y: 82, size: 12,
			speed: vec{X: 3000}, delta: dt, frames: 1,
			wantX: 68, wantY: 82, wantHitX: true, wantSpeedX0: true,
		},
		{
			name: "3000 px/с влево не туннелирует", walls: column, x: 120, y: 82, size: 12,
			speed: vec{X: -3000}, delta: dt, frames: 1,
			wantX: 96, wantY: 82, wantHitX: true, wantSpeedX0: true,
		},
		{
			name: "3000 px/с вниз не туннелирует", walls: [][2]int{{4, 8}, {5, 8}, {6, 8}}, x: 82, y: 100, size: 12,
			speed: vec{Y: 3000}, delta: dt, frames: 1,
			wantX: 82, wantY: 116, wantHitY: true, wantSpeedY0: true,
		},
		{
			name: "большая дельта (шаг 100 px)", walls: column, x: 20, y: 82, size: 12,
			speed: vec{X: 3000}, delta: 1.0 / 30, frames: 1,
			wantX: 68, wantY: 82, wantHitX: true, wantSpeedX0: true,
		},
		{
			name: "свободное движение", walls: column, x: 20, y: 20, size: 12,
			speed: vec{X: 60, Y: 30}, delta: dt, frames: 2,
			wantX: 22, wantY: 21,
		},
		{
			name: "нулевая скорость", walls: column, x: 60, y: 82, size: 12,
			speed: vec{}, delta: dt, frames: 3, wantX: 60, wantY: 82,
		},
		{
			name: "объект уже вплотную: стоит", walls: column, x: 68, y: 82, size: 12,
			speed: vec{X: 100}, delta: dt, frames: 1,
			wantX: 68, wantY: 82, wantHitX: true, wantSpeedX0: true,
		},
		{
			name: "угол: диагональ в одиночную клетку, упор по Y и скольжение по X", walls: [][2]int{{5, 5}}, x: 60, y: 60, size: 12,
			speed: vec{X: 600, Y: 600}, delta: dt, frames: 5,
			wantX: math.NaN(), wantY: 68, wantHitY: true, wantSpeedY0: true,
		},
		{
			name: "старт внутри стены: от центра клетки наружу можно", walls: [][2]int{{5, 5}}, x: 78, y: 82, size: 8,
			speed: vec{X: -300}, delta: dt, frames: 3,
			wantX: 63, wantY: 82,
		},
		{
			name: "старт внутри стены: вглубь нельзя", walls: [][2]int{{5, 5}}, x: 78, y: 82, size: 8,
			speed: vec{X: 300}, delta: dt, frames: 3,
			wantX: 78, wantY: 82, wantHitX: true, wantSpeedX0: true,
		},
		{
			name: "тег не solid игнорируется", walls: nil, x: 60, y: 82, size: 12,
			speed: vec{X: 300}, delta: dt, frames: 1, wantX: 65, wantY: 82,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			sp := testWorld(t, tt.walls)
			o := newMover(sp, tt.x, tt.y, tt.size, tt.speed)

			var anyHitX, anyHitY bool
			for i := 0; i < tt.frames; i++ {
				hx, hy := o.MoveAndSlide(tt.delta, "solid")
				anyHitX = anyHitX || hx
				anyHitY = anyHitY || hy
			}
			if !math.IsNaN(tt.wantX) {
				inDelta(t, tt.wantX, o.Position.X, 1e-6, "X")
			}
			if !math.IsNaN(tt.wantY) {
				inDelta(t, tt.wantY, o.Position.Y, 1e-6, "Y")
			}
			equal(t, tt.wantHitX, anyHitX, "hitX")
			equal(t, tt.wantHitY, anyHitY, "hitY")
			if tt.wantSpeedX0 {
				isZero(t, o.Speed.X)
			}
			if tt.wantSpeedY0 {
				isZero(t, o.Speed.Y)
			}
			// ни при каких условиях тело не должно оказаться внутри стены целиком
			for _, w := range tt.walls {
				wx, wy := float64(w[0]*16), float64(w[1]*16)
				overlapX := o.Position.X < wx+16 && o.Position.X+tt.size > wx
				overlapY := o.Position.Y < wy+16 && o.Position.Y+tt.size > wy
				if tt.name != "старт внутри стены: от центра клетки наружу можно" &&
					tt.name != "старт внутри стены: вглубь нельзя" {
					isFalse(t, overlapX && overlapY, "тело пересекло стену %v: pos=%v", w, o.Position)
				}
			}
		})
	}
}

// AC-1.3: Right() == wall.X.
func TestMoveAndSlide_RightEqualsWallX(t *testing.T) {
	t.Parallel()
	sp := testWorld(t, [][2]int{{5, 4}, {5, 5}, {5, 6}})
	o := newMover(sp, 50, 70, 12, vec{X: 200, Y: 120})
	for i := 0; i < 20; i++ {
		o.MoveAndSlide(dt, "solid")
	}
	inDelta(t, 80.0, o.Right(), 1e-6)
	isZero(t, o.Speed.X)
	notZero(t, o.Speed.Y, "по Y движение продолжается")
	greater(t, o.Position.Y, 70.0)
}

func TestMoveAndSlide_NoSpace(t *testing.T) {
	t.Parallel()
	o := newMover(nil, 10, 10, 8, vec{X: 60, Y: -120})
	hx, hy := o.MoveAndSlide(0.5, "solid")
	isFalse(t, hx)
	isFalse(t, hy)
	inDelta(t, 40, o.Position.X, 1e-9)
	inDelta(t, -50, o.Position.Y, 1e-9)
	equal(t, vec{X: 60, Y: -120}, o.Speed, "скорость не меняется")
}

func TestMoveAndSlide_SpaceCellsFollowObject(t *testing.T) {
	t.Parallel()
	sp := testWorld(t, nil)
	o := newMover(sp, 10, 10, 8, vec{X: 600})
	for i := 0; i < 6; i++ {
		o.MoveAndSlide(dt, "solid")
	}
	inDelta(t, 70, o.Position.X, 1e-9)
	cx, cy := o.CellPosition()
	equal(t, 4, cx)
	equal(t, 0, cy)
}

// --- минимальные ассерты (testify в go.mod нет) ---

func msgf(msg []any) string {
	if len(msg) == 0 {
		return ""
	}
	if f, ok := msg[0].(string); ok {
		return fmt.Sprintf(f, msg[1:]...)
	}
	return fmt.Sprint(msg...)
}

func inDelta(t *testing.T, want, got, delta float64, msg ...any) {
	t.Helper()
	if math.IsNaN(got) || math.Abs(want-got) > delta {
		t.Errorf("want %v, got %v (delta %v) %s", want, got, delta, msgf(msg))
	}
}

func equal[T comparable](t *testing.T, want, got T, msg ...any) {
	t.Helper()
	if want != got {
		t.Errorf("want %v, got %v %s", want, got, msgf(msg))
	}
}

func isTrue(t *testing.T, v bool, msg ...any) {
	t.Helper()
	if !v {
		t.Errorf("expected true %s", msgf(msg))
	}
}

func isFalse(t *testing.T, v bool, msg ...any) {
	t.Helper()
	if v {
		t.Errorf("expected false %s", msgf(msg))
	}
}

func isZero(t *testing.T, v float64, msg ...any) {
	t.Helper()
	if v != 0 {
		t.Errorf("expected 0, got %v %s", v, msgf(msg))
	}
}

func notZero(t *testing.T, v float64, msg ...any) {
	t.Helper()
	if v == 0 {
		t.Errorf("expected non-zero %s", msgf(msg))
	}
}

func lessOrEqual(t *testing.T, got, max float64, msg ...any) {
	t.Helper()
	if got > max {
		t.Errorf("%v > %v %s", got, max, msgf(msg))
	}
}

func greaterOrEqual(t *testing.T, got, min float64, msg ...any) {
	t.Helper()
	if got < min {
		t.Errorf("%v < %v %s", got, min, msgf(msg))
	}
}

func greater(t *testing.T, got, min float64, msg ...any) {
	t.Helper()
	if got <= min {
		t.Errorf("%v <= %v %s", got, min, msgf(msg))
	}
}

// Регресс: невыровненный старт при движении в +X/+Y не должен заходить в стену (Check считал край как pos+size+d-1).
func TestMoveAndSlide_UnalignedStartRegression(t *testing.T) {
	t.Parallel()
	vWall := [][2]int{{4, 0}} // x 64..80, y 0..16
	hWall := [][2]int{{0, 4}} // x 0..16, y 64..80
	tests := []struct {
		name   string
		walls  [][2]int
		x, y   float64
		speed  vec
		frames int
		right  float64 // >0 — проверить Right()
		bottom float64 // >0 — проверить Bottom()
		left   float64 // >0 — проверить Position.X
		top    float64 // >0 — проверить Position.Y
	}{
		{name: "+X x=51.5 v=60", walls: vWall, x: 51.5, y: 2, speed: vec{X: 60}, frames: 10, right: 64},
		{name: "+Y y=49.7 v=60", walls: hWall, x: 2, y: 49.7, speed: vec{Y: 60}, frames: 10, bottom: 64},
		{name: "+X x=40.3 v=300", walls: vWall, x: 40.3, y: 2, speed: vec{X: 300}, frames: 10, right: 64},
		{name: "+X x=50.9 v=90", walls: vWall, x: 50.9, y: 2, speed: vec{X: 90}, frames: 10, right: 64},
		{name: "+X x=51.99 v=61", walls: vWall, x: 51.99, y: 2, speed: vec{X: 61}, frames: 10, right: 64},
		{name: "+X x=33.37 v=3000", walls: vWall, x: 33.37, y: 2, speed: vec{X: 3000}, frames: 3, right: 64},
		{name: "+Y y=40.1 v=300", walls: hWall, x: 2, y: 40.1, speed: vec{Y: 300}, frames: 10, bottom: 64},
		{name: "+Y y=49.99 v=61", walls: hWall, x: 2, y: 49.99, speed: vec{Y: 61}, frames: 10, bottom: 64},
		{name: "+Y y=20.77 v=3000", walls: hWall, x: 2, y: 20.77, speed: vec{Y: 3000}, frames: 3, bottom: 64},
		{name: "-X x=95.5 v=-60 (прежнее поведение)", walls: vWall, x: 95.5, y: 2, speed: vec{X: -60}, frames: 30, left: 80},
		{name: "-X x=90.3 v=-3000", walls: vWall, x: 90.3, y: 2, speed: vec{X: -3000}, frames: 3, left: 80},
		{name: "-Y y=90.7 v=-60 (прежнее поведение)", walls: hWall, x: 2, y: 90.7, speed: vec{Y: -60}, frames: 30, top: 80},
		{name: "-Y y=100.01 v=-3000", walls: hWall, x: 2, y: 100.01, speed: vec{Y: -3000}, frames: 3, top: 80},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			sp := resolve_collision.NewSpace(160, 160, 16, 16)
			for _, w := range tt.walls {
				o := resolve_collision.NewObject(float64(w[0]*16), float64(w[1]*16), 16, 16, "solid")
				o.SetShape(resolve_collision.NewRectangle(float64(w[0]*16), float64(w[1]*16), 16, 16))
				sp.Add(o)
			}
			o := newMover(sp, tt.x, tt.y, 12, tt.speed)
			for i := 0; i < tt.frames; i++ {
				o.MoveAndSlide(dt, "solid")
			}
			if tt.right > 0 {
				inDelta(t, tt.right, o.Right(), 1e-6, "Right")
				isZero(t, o.Speed.X)
			}
			if tt.bottom > 0 {
				inDelta(t, tt.bottom, o.Bottom(), 1e-6, "Bottom")
				isZero(t, o.Speed.Y)
			}
			if tt.left > 0 {
				inDelta(t, tt.left, o.Position.X, 1e-6, "X")
				isZero(t, o.Speed.X)
			}
			if tt.top > 0 {
				inDelta(t, tt.top, o.Position.Y, 1e-6, "Y")
				isZero(t, o.Speed.Y)
			}
		})
	}
}

// Диагональный Steer с дефолтами Feel.Player от X=0 раньше давал Right()=64.208.
func TestMoveAndSlide_DiagonalSteerDefaultsRegression(t *testing.T) {
	t.Parallel()
	for _, startX := range []float64{0, 0.37, 13.9} {
		sp := resolve_collision.NewSpace(160, 160, 16, 16)
		for y := 0; y < 10; y++ {
			o := resolve_collision.NewObject(64, float64(y*16), 16, 16, "solid")
			o.SetShape(resolve_collision.NewRectangle(64, float64(y*16), 16, 16))
			sp.Add(o)
		}
		o := newMover(sp, startX, 2, 12, vec{})
		o.Body = Body{MaxSpeed: 90, Accel: 1200, Friction: 1500} // дефолты Feel.Player
		wish := vec{X: 1, Y: 1}.Unit()
		for i := 0; i < 90; i++ {
			o.Steer(wish, dt)
			o.MoveAndSlide(dt, "solid")
			if o.Right() > 64+1e-6 {
				t.Fatalf("startX=%v кадр %d: Right()=%v зашёл в стену", startX, i, o.Right())
			}
		}
		inDelta(t, 64, o.Right(), 1e-6, "Right, startX=%v", startX)
	}
}

// При точном касании стены диагональное движение скользит: X не меняется, Y идёт, Speed.Y не обнуляется.
func TestMoveAndSlide_SlideAlongExactContact(t *testing.T) {
	t.Parallel()
	sp := resolve_collision.NewSpace(160, 160, 16, 16)
	for y := 0; y < 10; y++ {
		o := resolve_collision.NewObject(64, float64(y*16), 16, 16, "solid")
		o.SetShape(resolve_collision.NewRectangle(64, float64(y*16), 16, 16))
		sp.Add(o)
	}
	o := newMover(sp, 52, 2, 12, vec{X: 60, Y: 60})
	for i := 0; i < 10; i++ {
		hx, hy := o.MoveAndSlide(dt, "solid")
		isEq := hx == (i == 0) // Speed.X обнуляется при первом упоре
		isTrue(t, isEq, "hitX только на первом кадре, got %v at %d", hx, i)
		isFalse(t, hy, "hitY")
		inDelta(t, 52, o.Position.X, 1e-9, "X не меняется")
	}
	inDelta(t, 12, o.Position.Y, 1e-9, "Y")
	inDelta(t, 60, o.Speed.Y, 1e-9, "Speed.Y не обнуляется")
	isZero(t, o.Speed.X)
}
