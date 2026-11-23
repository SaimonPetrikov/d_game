package particles

import (
	"image/color"
	"math"
	"testing"

	"d_game/config"
	"d_game/core/resolve_collision"
)

type testC struct{}

type stamp struct {
	x, y, size float64
	clr        color.RGBA
}

type fakeStamper struct{ stamps []stamp }

func (f *fakeStamper) Stamp(x, y, size float64, clr color.RGBA) {
	f.stamps = append(f.stamps, stamp{x, y, size, clr})
}

const dt = 1.0 / 60

var red = color.RGBA{R: 200, A: 255}

func runUntilDisposed(b *Burst[testC], maxFrames int) int {
	for i := 1; i <= maxFrames; i++ {
		b.Update(dt)
		if b.IsDisposed() {
			return i
		}
	}
	return -1
}

func baseFeel() *config.ParticleFeel {
	return &config.ParticleFeel{
		CountMin: 10, CountMax: 10,
		Spread:   0.3,
		SpeedMin: 60, SpeedMax: 120,
		Friction: 0,
		LifeMin:  5, LifeMax: 12,
		Size:      1,
		Colors:    []color.RGBA{red},
		Stamp:     true,
		StampSize: 2,
	}
}

// AC-7.1
func TestBurst_LifetimeAndStamps(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		mod        func(p *config.ParticleFeel)
		wantCount  int
		wantStamps int
	}{
		{"Stamp=true: отпечаток на каждую частицу", func(p *config.ParticleFeel) {}, 10, 10},
		{"Stamp=false: 0 отпечатков", func(p *config.ParticleFeel) { p.Stamp = false }, 10, 0},
		{"одна частица", func(p *config.ParticleFeel) { p.CountMin, p.CountMax = 1, 1 }, 1, 1},
		{"ноль частиц", func(p *config.ParticleFeel) { p.CountMin, p.CountMax = 0, 0 }, 0, 0},
		{"фиксированная жизнь", func(p *config.ParticleFeel) { p.LifeMin, p.LifeMax = 7, 7 }, 10, 10},
		{"сильное трение гасит скорость раньше жизни", func(p *config.ParticleFeel) { p.Friction = 1e6; p.LifeMin, p.LifeMax = 100, 100 }, 10, 10},
		{"без цветов — белый", func(p *config.ParticleFeel) { p.Colors = nil }, 10, 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := baseFeel()
			tt.mod(p)
			fs := &fakeStamper{}
			b := NewBurst[testC](50, 50, 0, p, Env{Stamp: fs})
			if len(b.particles) != tt.wantCount {
				t.Fatalf("частиц %d, want %d", len(b.particles), tt.wantCount)
			}
			if tt.wantCount > 0 && b.IsDisposed() {
				t.Fatal("свежий всплеск не должен быть disposed")
			}
			n := runUntilDisposed(b, p.LifeMax+1)
			if n < 0 {
				t.Fatalf("за LifeMax+1=%d кадров всплеск не завершился", p.LifeMax+1)
			}
			if !b.IsDisposed() {
				t.Error("IsDisposed должен быть true")
			}
			if len(fs.stamps) != tt.wantStamps {
				t.Errorf("отпечатков %d, want %d", len(fs.stamps), tt.wantStamps)
			}
			for _, s := range fs.stamps {
				if s.size != p.StampSize {
					t.Errorf("размер отпечатка %v, want %v", s.size, p.StampSize)
				}
			}
			// повторные Update после завершения безопасны и не добавляют отпечатков
			b.Update(dt)
			if len(fs.stamps) != tt.wantStamps {
				t.Errorf("после завершения появились лишние отпечатки: %d", len(fs.stamps))
			}
		})
	}
}

func TestBurst_StampColorFromPalette(t *testing.T) {
	t.Parallel()
	p := baseFeel()
	fs := &fakeStamper{}
	b := NewBurst[testC](0, 0, 0, p, Env{Stamp: fs})
	runUntilDisposed(b, 100)
	for _, s := range fs.stamps {
		if s.clr != red {
			t.Errorf("цвет %v, want %v", s.clr, red)
		}
	}
	p2 := baseFeel()
	p2.Colors = nil
	fs2 := &fakeStamper{}
	b2 := NewBurst[testC](0, 0, 0, p2, Env{Stamp: fs2})
	runUntilDisposed(b2, 100)
	for _, s := range fs2.stamps {
		if s.clr != (color.RGBA{255, 255, 255, 255}) {
			t.Errorf("цвет по умолчанию %v, want белый", s.clr)
		}
	}
}

func TestBurst_NilStamperNoPanic(t *testing.T) {
	t.Parallel()
	b := NewBurst[testC](0, 0, 0, baseFeel(), Env{})
	if runUntilDisposed(b, 100) < 0 {
		t.Error("всплеск без Stamper должен завершаться")
	}
}

func TestNewBurst_Parameters(t *testing.T) {
	t.Parallel()
	p := baseFeel()
	p.CountMin, p.CountMax = 3, 7
	p.Spread = 0
	p.SpeedMin, p.SpeedMax = 40, 90
	p.LifeMin, p.LifeMax = 4, 9
	angle := math.Pi / 2
	seenCounts := map[int]bool{}
	for trial := 0; trial < 200; trial++ {
		b := NewBurst[testC](10, 20, angle, p, Env{})
		n := len(b.particles)
		if n < 3 || n > 7 {
			t.Fatalf("число частиц %d вне [3,7]", n)
		}
		seenCounts[n] = true
		for _, pt := range b.particles {
			if pt.x != 10 || pt.y != 20 {
				t.Fatalf("старт %v,%v, want 10,20", pt.x, pt.y)
			}
			sp := math.Hypot(pt.vx, pt.vy)
			if sp < 40-1e-9 || sp > 90+1e-9 {
				t.Fatalf("скорость %v вне [40,90]", sp)
			}
			if math.Abs(pt.vx) > 1e-9 || pt.vy <= 0 {
				t.Fatalf("при Spread=0 и angle=π/2 скорость должна быть вниз: %v,%v", pt.vx, pt.vy)
			}
			if pt.life < 4 || pt.life > 9 || pt.life != pt.lifeMax {
				t.Fatalf("жизнь %d/%d вне [4,9]", pt.life, pt.lifeMax)
			}
		}
	}
	if len(seenCounts) < 3 {
		t.Errorf("разброс числа частиц не наблюдается: %v", seenCounts)
	}
}

func TestNewBurst_SpreadBounds(t *testing.T) {
	t.Parallel()
	p := baseFeel()
	p.CountMin, p.CountMax = 200, 200
	p.Spread = 0.4
	b := NewBurst[testC](0, 0, 1.0, p, Env{})
	for _, pt := range b.particles {
		a := math.Atan2(pt.vy, pt.vx)
		if math.Abs(a-1.0) > 0.4+1e-9 {
			t.Fatalf("угол %v вне 1.0±0.4", a)
		}
	}
}

func wallSpace(t *testing.T) *resolve_collision.Space {
	t.Helper()
	sp := resolve_collision.NewSpace(160, 160, 16, 16) // 10x10 клеток
	w := resolve_collision.NewObject(80, 0, 16, 16, config.Solid)
	w.SetShape(resolve_collision.NewRectangle(80, 0, 16, 16))
	sp.Add(w)
	return sp
}

// AC-7.2
func TestBurst_WallCollision(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		x, y, angle float64
		collide     bool
		stampOn     bool
		wantStamps  int
		check       func(t *testing.T, s []stamp)
	}{
		{
			name: "в сторону стены: отпечатки внутри клетки стены, никто не прошёл",
			x:    60, y: 8, angle: 0, collide: true, stampOn: true, wantStamps: 20,
			check: func(t *testing.T, s []stamp) {
				for _, st := range s {
					if st.x < 80 || st.x >= 96 {
						t.Errorf("отпечаток x=%v вне клетки стены [80,96)", st.x)
					}
					if st.y < 0 || st.y >= 16 {
						t.Errorf("отпечаток y=%v вне строки клеток", st.y)
					}
				}
			},
		},
		{
			name: "Collide=false: частицы пролетают сквозь стену",
			x:    60, y: 8, angle: 0, collide: false, stampOn: true, wantStamps: 20,
			check: func(t *testing.T, s []stamp) {
				beyond := 0
				for _, st := range s {
					if st.x >= 96 {
						beyond++
					}
				}
				if beyond == 0 {
					t.Error("без Collide хотя бы часть частиц должна пройти стену")
				}
			},
		},
		{
			name: "от стены: улетают за карту без отпечатков, стена не задета",
			x:    60, y: 8, angle: math.Pi, collide: true, stampOn: true, wantStamps: 0,
			check: func(t *testing.T, s []stamp) {
				for _, st := range s {
					if st.x >= 80 {
						t.Errorf("отпечаток x=%v не должен быть у стены", st.x)
					}
				}
			},
		},
		{
			name: "вылет за карту: частицы гаснут без отпечатка",
			x:    140, y: 100, angle: 0, collide: true, stampOn: true, wantStamps: 0,
			check: func(t *testing.T, s []stamp) {},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			p := baseFeel()
			p.CountMin, p.CountMax = 20, 20
			p.Spread = 0.2
			p.SpeedMin, p.SpeedMax = 240, 300
			p.LifeMin, p.LifeMax = 60, 60
			p.Collide = tt.collide
			p.Stamp = tt.stampOn
			fs := &fakeStamper{}
			b := NewBurst[testC](tt.x, tt.y, tt.angle, p, Env{Space: wallSpace(t), Stamp: fs})
			if runUntilDisposed(b, p.LifeMax+1) < 0 {
				t.Fatal("всплеск не завершился")
			}
			if len(fs.stamps) != tt.wantStamps {
				t.Fatalf("отпечатков %d, want %d", len(fs.stamps), tt.wantStamps)
			}
			tt.check(t, fs.stamps)
		})
	}
}

func TestBurst_FrictionStopsParticles(t *testing.T) {
	t.Parallel()
	p := baseFeel()
	p.Friction = 3000 // 100 px/с² за кадр * ... гасит скорость 60..120 за 1–2 кадра
	p.LifeMin, p.LifeMax = 1000, 1000
	fs := &fakeStamper{}
	b := NewBurst[testC](0, 0, 0, p, Env{Stamp: fs})
	if n := runUntilDisposed(b, 20); n < 0 || n > 3 {
		t.Fatalf("частицы должны остановиться трением за пару кадров, n=%d", n)
	}
	if len(fs.stamps) != 10 {
		t.Errorf("отпечатков %d, want 10", len(fs.stamps))
	}
}

func TestBurst_MotionIsTimeIntegrated(t *testing.T) {
	t.Parallel()
	p := baseFeel()
	p.CountMin, p.CountMax = 1, 1
	p.Spread = 0
	p.SpeedMin, p.SpeedMax = 60, 60
	p.LifeMin, p.LifeMax = 30, 30
	b := NewBurst[testC](0, 0, 0, p, Env{})
	for i := 0; i < 6; i++ {
		b.Update(dt)
	}
	if got := b.particles[0].x; math.Abs(got-6) > 1e-9 {
		t.Errorf("x = %v, want 6 (60 px/с · 6 кадров)", got)
	}
	if got := b.particles[0].y; math.Abs(got) > 1e-9 {
		t.Errorf("y = %v, want 0", got)
	}
}
