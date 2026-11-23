package objects

import (
	"fmt"
	"math"
	"testing"

	"d_game/config"
)

// AC-2.1: авто/полуавто × нажато × фронт × cooldown.
func TestCanFire(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name                 string
		auto                 bool
		cooldown             int
		pressed, justPressed bool
		want                 bool
	}{
		{"авто: зажато, cooldown 0", true, 0, true, false, true},
		{"авто: фронт, cooldown 0", true, 0, true, true, true},
		{"авто: отпущено", true, 0, false, false, false},
		{"авто: зажато, cooldown>0", true, 3, true, false, false},
		{"авто: фронт, cooldown>0", true, 1, true, true, false},
		{"авто: отпущено, cooldown>0", true, 5, false, false, false},
		{"авто: justPressed без pressed", true, 0, false, true, false},
		{"полуавто: фронт, cooldown 0", false, 0, true, true, true},
		{"полуавто: зажато без фронта", false, 0, true, false, false},
		{"полуавто: отпущено", false, 0, false, false, false},
		{"полуавто: фронт, cooldown>0", false, 2, true, true, false},
		{"полуавто: зажато, cooldown>0", false, 2, true, false, false},
		{"полуавто: отпущено, cooldown>0", false, 2, false, false, false},
		{"полуавто: justPressed без pressed", false, 0, false, true, false},
		{"отрицательный cooldown не блокирует", false, -1, true, true, true},
		{"большой cooldown", true, 1 << 30, true, true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := canFire(config.WeaponFeel{Auto: tt.auto}, tt.cooldown, tt.pressed, tt.justPressed)
			if got != tt.want {
				t.Errorf("canFire(auto=%v, cd=%d, pressed=%v, just=%v) = %v, want %v",
					tt.auto, tt.cooldown, tt.pressed, tt.justPressed, got, tt.want)
			}
		})
	}
}

func TestCanFire_RealWeapons(t *testing.T) {
	t.Parallel()
	if canFire(config.Feel.Pistol, 0, true, false) {
		t.Error("пистолет не должен стрелять при зажатой кнопке без фронта")
	}
	if !canFire(config.Feel.Pistol, 0, true, true) {
		t.Error("пистолет должен стрелять по фронту")
	}
	if !canFire(config.Feel.MachineGun, 0, true, false) {
		t.Error("автомат должен стрелять при зажатой кнопке")
	}
}

// AC-2.2
func TestSpreadAfterShot(t *testing.T) {
	t.Parallel()
	mg := config.WeaponFeel{SpreadMin: 0.02, SpreadMax: 0.18, SpreadPerShot: 0.02}
	tests := []struct {
		name   string
		f      config.WeaponFeel
		spread float64
		want   float64
	}{
		{"растёт на шаг", mg, 0.02, 0.04},
		{"упирается в максимум", mg, 0.17, 0.18},
		{"уже на максимуме", mg, 0.18, 0.18},
		{"выше максимума — обрезается", mg, 0.5, 0.18},
		{"пистолет: SpreadPerShot=0", config.Feel.Pistol, config.Feel.Pistol.SpreadMin, config.Feel.Pistol.SpreadMin},
		{"из нуля", mg, 0, 0.02},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := spreadAfterShot(tt.f, tt.spread); math.Abs(got-tt.want) > 1e-12 {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSpreadAfterShot_NeverExceedsMax(t *testing.T) {
	t.Parallel()
	f := config.Feel.MachineGun
	s := f.SpreadMin
	for i := 0; i < 100; i++ {
		s = spreadAfterShot(f, s)
		if s > f.SpreadMax {
			t.Fatalf("выстрел %d: spread %v > max %v", i, s, f.SpreadMax)
		}
	}
	if s != f.SpreadMax {
		t.Errorf("после серии spread = %v, want %v", s, f.SpreadMax)
	}
}

func TestRecoverSpread(t *testing.T) {
	t.Parallel()
	f := config.WeaponFeel{SpreadMin: 0.02, SpreadMax: 0.18, SpreadRecovery: 0.5}
	tests := []struct {
		name          string
		f             config.WeaponFeel
		spread, delta float64
		want          float64
	}{
		{"уменьшается", f, 0.18, 0.1, 0.13},
		{"не ниже минимума", f, 0.03, 0.1, 0.02},
		{"уже на минимуме", f, 0.02, 1.0 / 60, 0.02},
		{"ниже минимума — поднимается до минимума", f, 0.0, 0.1, 0.02},
		{"нулевая дельта", f, 0.1, 0, 0.1},
		{"нулевое восстановление (пистолет)", config.Feel.Pistol, 0.01, 1, 0.01},
		{"большая дельта", f, 0.18, 1000, 0.02},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := recoverSpread(tt.f, tt.spread, tt.delta); math.Abs(got-tt.want) > 1e-12 {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestShotAngle(t *testing.T) {
	t.Parallel()
	tests := []struct {
		aim, spread, r float64
		want           float64
	}{
		{1.0, 0.2, -1, 0.8},
		{1.0, 0.2, 0, 1.0},
		{1.0, 0.2, 1, 1.2},
		{-math.Pi, 0.5, 0.5, -math.Pi + 0.25},
		{0.3, 0, 1, 0.3},
		{0, 0.1, 0.5, 0.05},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("aim=%v/spread=%v/r=%v", tt.aim, tt.spread, tt.r), func(t *testing.T) {
			t.Parallel()
			if got := shotAngle(tt.aim, tt.spread, tt.r); math.Abs(got-tt.want) > 1e-12 {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
