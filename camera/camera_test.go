package camera

import (
	"math"
	"testing"

	"d_game/config"
)

// setFeel выставляет параметры камеры и восстанавливает их после теста.
// Камера читает config.Feel в момент использования, поэтому тесты не параллельные.
func setFeel(t *testing.T, round bool, lerp float64) {
	t.Helper()
	old := config.Feel.Camera
	t.Cleanup(func() { config.Feel.Camera = old })
	config.Feel.Camera.RoundToPixel = round
	config.Feel.Camera.FollowLerp = lerp
}

func near(a, b float64) bool { return math.Abs(a-b) < 1e-9 }

// base возвращает базу камеры без тряски: ScreenToWorld(0,0) = -base.
func base(c *Camera) (float64, float64) {
	x, y := c.ScreenToWorld(0, 0)
	return -x, -y
}

func TestNewCamera(t *testing.T) {
	setFeel(t, false, 0.15)
	c := NewCamera(12, -7)
	if c.X != 12 || c.Y != -7 {
		t.Errorf("X,Y = %v,%v", c.X, c.Y)
	}
	c.Update()
	if c.X != 12 || c.Y != -7 {
		t.Errorf("без цели Update не двигает камеру: %v,%v", c.X, c.Y)
	}
}

// AC-8.1
func TestFollowTarget_FirstSnapNoFlyIn(t *testing.T) {
	tests := []struct {
		name         string
		tx, ty       float64
		sw, sh       float64
		wantX, wantY float64
	}{
		{"обычная цель", 100, 100, 340, 240, 70, 20},
		{"начало координат", 0, 0, 340, 240, 170, 120},
		{"отрицательная цель", -50, -20, 340, 240, 220, 140},
		{"нулевой экран", 10, 10, 0, 0, -10, -10},
		{"дробные", 100.5, 50.25, 340, 240, 69.5, 69.75},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setFeel(t, false, 0.15)
			c := NewCamera(0, 0)
			c.FollowTarget(tt.tx, tt.ty, tt.sw, tt.sh)
			if !near(c.X, tt.wantX) || !near(c.Y, tt.wantY) {
				t.Errorf("первая цель: X,Y = %v,%v, want %v,%v", c.X, c.Y, tt.wantX, tt.wantY)
			}
			c.Update()
			if !near(c.X, tt.wantX) || !near(c.Y, tt.wantY) {
				t.Errorf("после Update без смены цели камера не должна дрейфовать: %v,%v", c.X, c.Y)
			}
		})
	}
}

func TestFollowTarget_ConvergesWithinHalfPixel(t *testing.T) {
	tests := []struct {
		name string
		lerp float64
	}{
		{"дефолт 0.15", 0.15},
		{"быстрая 0.5", 0.5},
		{"медленная 0.05", 0.05},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setFeel(t, false, tt.lerp)
			c := NewCamera(0, 0)
			c.FollowTarget(100, 100, 340, 240) // снап: база X=70
			c.FollowTarget(200, 100, 340, 240) // цель X=-30, расстояние 100
			wantX := -200.0 + 170

			// N = ceil(ln(0.5/d0)/ln(1-lerp))
			want := int(math.Ceil(math.Log(0.5/100) / math.Log(1-tt.lerp)))
			got := 0
			for i := 1; i <= 1000; i++ {
				c.Update()
				if math.Abs(c.X-wantX) < 0.5 {
					got = i
					break
				}
			}
			// допуск ±1 кадр на строгость неравенства и погрешность float
			if got < want-1 || got > want+1 || got == 0 {
				t.Errorf("кадров до |Δ|<0.5: %d, формула %d", got, want)
			}
			if !near(c.Y, 120-100+0) && math.Abs(c.Y-20) > 1e-9 {
				t.Errorf("Y не должен меняться: %v", c.Y)
			}
		})
	}
}

func TestFollowTarget_DefaultConfigConverges(t *testing.T) {
	c := NewCamera(0, 0)
	old := config.Feel.Camera
	t.Cleanup(func() { config.Feel.Camera = old })
	config.Feel.Camera.RoundToPixel = false
	c.FollowTarget(0, 0, 340, 240)
	c.FollowTarget(100, 0, 340, 240)
	frames := 0
	for ; frames < 200 && math.Abs(c.X-(70)) >= 0.5; frames++ {
		c.Update()
	}
	if frames >= 200 {
		t.Fatalf("не сошлась за 200 кадров, X=%v", c.X)
	}
}

func TestRoundToPixel(t *testing.T) {
	t.Run("включено: целые X и Y", func(t *testing.T) {
		setFeel(t, true, 0.15)
		c := NewCamera(0, 0)
		c.FollowTarget(100.3, 50.6, 340, 240)
		if c.X != math.Round(c.X) || c.Y != math.Round(c.Y) {
			t.Errorf("X,Y не целые: %v,%v", c.X, c.Y)
		}
		c.FollowTarget(150.4, 90.7, 340, 240)
		for i := 0; i < 10; i++ {
			c.Update()
			if c.X != math.Round(c.X) || c.Y != math.Round(c.Y) {
				t.Fatalf("кадр %d: X,Y не целые: %v,%v", i, c.X, c.Y)
			}
		}
	})
	t.Run("выключено: дробные значения сохраняются", func(t *testing.T) {
		setFeel(t, false, 0.15)
		c := NewCamera(0, 0)
		c.FollowTarget(100.3, 50.6, 340, 240)
		if !near(c.X, 69.7) {
			t.Errorf("X = %v, want 69.7", c.X)
		}
	})
}

// AC-8.2
func TestShake_Sequence(t *testing.T) {
	tests := []struct {
		name            string
		dirX, dirY, amp float64
		frames          int
		wantX, wantY    []float64 // смещение оффсета: после Shake, затем после каждого Update
	}{
		{"вправо, amp 2, 4 кадра", 1, 0, 2, 4,
			[]float64{-2, -1.5, -1, -0.5, 0, 0}, []float64{0, 0, 0, 0, 0, 0}},
		{"вниз, amp 4, 2 кадра", 0, 1, 4, 2,
			[]float64{0, 0, 0, 0}, []float64{-4, -2, 0, 0}},
		{"влево-вверх", -1, -1, 2, 2,
			[]float64{2, 1, 0, 0}, []float64{2, 1, 0, 0}},
		{"1 кадр", 1, 0, 3, 1,
			[]float64{-3, 0, 0}, []float64{0, 0, 0}},
		{"нулевая амплитуда", 1, 0, 0, 4,
			[]float64{0, 0, 0, 0, 0, 0}, []float64{0, 0, 0, 0, 0, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setFeel(t, false, 0.15)
			c := NewCamera(10, 20)
			c.Shake(tt.dirX, tt.dirY, tt.amp, 0, tt.frames)
			for i := range tt.wantX {
				if i > 0 {
					c.Update()
				}
				if !near(c.X-10, tt.wantX[i]) || !near(c.Y-20, tt.wantY[i]) {
					t.Errorf("шаг %d: смещение %v,%v, want %v,%v", i, c.X-10, c.Y-20, tt.wantX[i], tt.wantY[i])
				}
			}
		})
	}
}

func TestShake_JitterBounded(t *testing.T) {
	setFeel(t, false, 0.15)
	c := NewCamera(0, 0)
	c.Shake(0, 0, 0, 2, 10)
	for i := 0; i < 12; i++ {
		k := math.Max(float64(10-i), 0) / 10
		if math.Abs(c.X) > 2*k+1e-9 || math.Abs(c.Y) > 2*k+1e-9 {
			t.Fatalf("кадр %d: джиттер %v,%v вне ±%v", i, c.X, c.Y, 2*k)
		}
		c.Update()
	}
	if c.X != 0 || c.Y != 0 {
		t.Errorf("после тряски оффсет должен быть 0: %v,%v", c.X, c.Y)
	}
}

func TestShake_Priority(t *testing.T) {
	tests := []struct {
		name       string
		updates    int // сколько Update между первой и второй тряской
		amp2       float64
		wantAmpOld bool // вторая тряска отброшена
	}{
		{"слабая не перебивает сильную", 0, 1, true},
		{"сильная заменяет", 0, 3, false},
		{"равная заменяет (amp == residual)", 0, 2, false},
		{"слабая тряска после затухания прежней проходит", 2, 1.2, false},
		{"остаточная амплитуда: чуть слабее отброшена", 2, 0.9, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setFeel(t, false, 0.15)
			c := NewCamera(0, 0)
			c.Shake(1, 0, 2, 0, 4)
			for i := 0; i < tt.updates; i++ {
				c.Update()
			}
			before := c.X
			c.Shake(0, 1, tt.amp2, 0, 4)
			if tt.wantAmpOld {
				if c.X != before || c.Y != 0 {
					t.Errorf("слабая тряска должна быть отброшена: X=%v (было %v) Y=%v", c.X, before, c.Y)
				}
			} else {
				if !near(c.Y, -tt.amp2) || c.X != 0 {
					t.Errorf("новая тряска должна примениться: X=%v Y=%v, want Y=%v", c.X, c.Y, -tt.amp2)
				}
			}
		})
	}
}

func TestShake_NonPositiveFramesIgnored(t *testing.T) {
	for _, frames := range []int{0, -3} {
		setFeel(t, false, 0.15)
		c := NewCamera(0, 0)
		c.Shake(1, 0, 5, 1, frames)
		if c.X != 0 || c.Y != 0 {
			t.Errorf("frames=%d: оффсет %v,%v, want 0", frames, c.X, c.Y)
		}
	}
}

func TestShake_RoundedWhenEnabled(t *testing.T) {
	setFeel(t, true, 0.15)
	c := NewCamera(0, 0)
	c.Shake(1, 0, 2.6, 0, 4) // -2.6 → -3
	if c.X != -3 {
		t.Errorf("X = %v, want -3", c.X)
	}
}

// AC-8.3
func TestConstrain(t *testing.T) {
	// мир 480x480, экран 340x240: X ∈ [-190, 50], Y ∈ [-290, 50]
	tests := []struct {
		name         string
		tx, ty       float64 // цель в мире
		wantX, wantY float64
	}{
		{"цель слева-сверху — упирается в максимум", 0, 0, 50, 50},
		{"цель справа-снизу — упирается в минимум", 1000, 1000, -190, -290},
		{"цель внутри — без ограничения", 240, 240, -70, -120},
		{"цель далеко влево", -5000, 120, 50, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setFeel(t, false, 0.15)
			c := NewCamera(0, 0)
			c.Constrain(480, 480, 340, 240)
			c.FollowTarget(tt.tx, tt.ty, 340, 240)
			if !near(c.X, tt.wantX) || !near(c.Y, tt.wantY) {
				t.Errorf("после FollowTarget: %v,%v, want %v,%v", c.X, c.Y, tt.wantX, tt.wantY)
			}
			for i := 0; i < 300; i++ {
				c.Update()
				bx, by := base(c)
				if bx > 50+1e-9 || bx < -190-1e-9 || by > 50+1e-9 || by < -290-1e-9 {
					t.Fatalf("кадр %d: база %v,%v вне границ", i, bx, by)
				}
			}
			if !near(c.X, tt.wantX) || !near(c.Y, tt.wantY) {
				t.Errorf("после 300 Update: %v,%v, want %v,%v", c.X, c.Y, tt.wantX, tt.wantY)
			}
		})
	}
}

func TestConstrain_ClampsImmediately(t *testing.T) {
	setFeel(t, false, 0.15)
	c := NewCamera(500, -900)
	c.Constrain(480, 480, 340, 240)
	if c.X != 50 || c.Y != -290 {
		t.Errorf("X,Y = %v,%v, want 50,-290", c.X, c.Y)
	}
}

func TestConstrain_SmallMap(t *testing.T) {
	// карта меньше экрана: min > max — результат определяется порядком max/min, главное — без паники и NaN
	setFeel(t, false, 0.15)
	c := NewCamera(0, 0)
	c.Constrain(100, 100, 340, 240)
	c.FollowTarget(50, 50, 340, 240)
	c.Update()
	if math.IsNaN(c.X) || math.IsNaN(c.Y) {
		t.Errorf("NaN: %v,%v", c.X, c.Y)
	}
}

func TestScreenToWorld_IgnoresShake(t *testing.T) {
	tests := []struct {
		name   string
		sx, sy float64
	}{
		{"начало", 0, 0},
		{"центр экрана", 170, 120},
		{"отрицательные", -5, -9},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setFeel(t, true, 0.15)
			c := NewCamera(0, 0)
			c.FollowTarget(100, 100, 340, 240)
			wx0, wy0 := c.ScreenToWorld(tt.sx, tt.sy)
			c.Shake(1, 1, 8, 4, 10)
			wx1, wy1 := c.ScreenToWorld(tt.sx, tt.sy)
			if wx0 != wx1 || wy0 != wy1 {
				t.Errorf("тряска изменила ScreenToWorld: %v,%v → %v,%v", wx0, wy0, wx1, wy1)
			}
			c.Update()
			wx2, wy2 := c.ScreenToWorld(tt.sx, tt.sy)
			if wx0 != wx2 || wy0 != wy2 {
				t.Errorf("Update с тряской изменил ScreenToWorld: %v,%v → %v,%v", wx0, wy0, wx2, wy2)
			}
			// 100 мира при экране 340: база X=70 → экранная 170 это мировая 100
			if tt.name == "центр экрана" && (wx0 != 100 || wy0 != 100) {
				t.Errorf("центр экрана = %v,%v, want 100,100", wx0, wy0)
			}
		})
	}
}
