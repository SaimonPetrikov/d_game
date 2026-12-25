package lighting

import (
	"image"
	"image/color"
	"math"
	"testing"

	"d_game/config"
)

const eps = 1e-9

func near(a, b float64) bool { return math.Abs(a-b) < eps }

func TestAlarmNext(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		in, want Alarm
	}{
		{"off → on", AlarmOff, AlarmOn},
		{"on → police", AlarmOn, AlarmPolice},
		{"police → off", AlarmPolice, AlarmOff},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := tt.in.Next(); got != tt.want {
				t.Errorf("Next(%d) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

// AC-2.1
func TestFalloff(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		d, want float64
	}{
		{"центр", 0, 1},
		{"половина", 0.5, 0.5625},
		{"край", 1, 0},
		{"за краем", 1.5, 0},
		{"очень далеко", 1e12, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := falloff(tt.d); !near(got, tt.want) {
				t.Errorf("falloff(%v) = %v, want %v", tt.d, got, tt.want)
			}
		})
	}
	prev := falloff(0)
	for i := 1; i <= 100; i++ {
		cur := falloff(float64(i) / 100)
		if cur >= prev {
			t.Fatalf("не монотонно в d=%v: %v >= %v", float64(i)/100, cur, prev)
		}
		prev = cur
	}
}

// AC-2.1
func TestConeFalloff(t *testing.T) {
	t.Parallel()
	const half, soft = 0.4, 0.5
	tests := []struct {
		name                  string
		theta, half, softness float64
		want                  float64
	}{
		{"ось", 0, half, soft, 1},
		{"граница сердцевины", 0.2, half, soft, 1},
		{"середина мягкого края", 0.3, half, soft, 0.5},
		{"край", 0.4, half, soft, 0},
		{"за краем", 1, half, soft, 0},
		{"сзади", math.Pi, half, soft, 0},
		{"отрицательный угол симметричен", -0.3, half, soft, 0.5},
		{"без мягкости — жёсткий край", 0.399, half, 0, 1},
		{"нулевой полуугол", 0, 0, soft, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := coneFalloff(tt.theta, tt.half, tt.softness)
			if !near(got, tt.want) {
				t.Errorf("coneFalloff(%v) = %v, want %v", tt.theta, got, tt.want)
			}
			if mirror := coneFalloff(-tt.theta, tt.half, tt.softness); !near(got, mirror) {
				t.Errorf("нет симметрии: %v и %v", got, mirror)
			}
		})
	}
}

// AC-2.3
func TestScreenClip(t *testing.T) {
	t.Parallel()
	screen := image.Rect(0, 0, 340, 240)
	tests := []struct {
		name       string
		room       image.Rectangle
		camX, camY float64
		want       image.Rectangle
		ok         bool
	}{
		{"целиком на экране", image.Rect(10, 20, 100, 120), 0, 0, image.Rect(10, 20, 100, 120), true},
		{"обрезана экраном", image.Rect(300, 200, 500, 400), 0, 0, image.Rect(300, 200, 340, 240), true},
		{"вне экрана", image.Rect(400, 0, 500, 100), 0, 0, image.Rectangle{}, false},
		{"касается края — вне", image.Rect(340, 0, 500, 100), 0, 0, image.Rectangle{}, false},
		{"пустая комната — весь экран", image.Rectangle{}, -1000, -1000, screen, true},
		{"отрицательная дробная камера — floor", image.Rect(100, 100, 200, 200), -0.5, -10.25, image.Rect(99, 89, 199, 189), true},
		{"положительная дробная камера — floor", image.Rect(0, 0, 100, 100), 50.9, 0.9, image.Rect(50, 0, 150, 100), true},
		{"камера уводит комнату с экрана", image.Rect(0, 0, 100, 100), -100, 0, image.Rectangle{}, false},
		{"камера возвращает комнату на экран", image.Rect(400, 0, 500, 100), -200, 0, image.Rect(200, 0, 300, 100), true},
		{"комната больше экрана", image.Rect(-1000, -1000, 1000, 1000), 0, 0, screen, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, ok := screenClip(tt.room, tt.camX, tt.camY, screen)
			if ok != tt.ok {
				t.Fatalf("ok = %v, want %v (clip %v)", ok, tt.ok, got)
			}
			if ok && got != tt.want {
				t.Errorf("clip = %v, want %v", got, tt.want)
			}
		})
	}
}

// AC-3.2
func TestNeonFlicker(t *testing.T) {
	t.Parallel()
	base := config.FlickerFeel{HumDepth: 0.1, HumPeriod: 40, DropPerMille: 40, DropFrames: 3, DropLevel: 0.25}
	with := func(mod func(f *config.FlickerFeel)) config.FlickerFeel {
		f := base
		mod(&f)
		return f
	}
	tests := []struct {
		name     string
		f        config.FlickerFeel
		min, max float64
	}{
		{"общий диапазон", base, 0.25 * 0.9, 1},
		{"без провалов", with(func(f *config.FlickerFeel) { f.DropPerMille = 0 }), 0.9, 1},
		{"всегда провал", with(func(f *config.FlickerFeel) { f.DropPerMille = 1000 }), 0.25 * 0.9, 0.25},
		{"нулевой период гула", with(func(f *config.FlickerFeel) { f.HumPeriod = 0; f.DropPerMille = 0 }), 1, 1},
		{"нулевая длина провала — провалов нет", with(func(f *config.FlickerFeel) { f.DropFrames = 0; f.DropPerMille = 1000 }), 0.9, 1},
		{"значения из конфига", config.Visual.Lights.Neon, 0.25 * 0.92, 1},
		{"нулевой конфиг", config.FlickerFeel{}, 1, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			for _, phase := range []int{0, 17, 1 << 20} {
				for frame := 0; frame < 3000; frame++ {
					got := neonFlicker(frame, phase, tt.f)
					if got < tt.min-eps || got > tt.max+eps {
						t.Fatalf("frame %d phase %d: %v вне [%v, %v]", frame, phase, got, tt.min, tt.max)
					}
					if again := neonFlicker(frame, phase, tt.f); again != got {
						t.Fatalf("не детерминировано: %v != %v", got, again)
					}
				}
			}
		})
	}
}

func TestNeonFlickerDropsAreRareAndPhaseShifted(t *testing.T) {
	t.Parallel()
	f := config.FlickerFeel{DropPerMille: 40, DropFrames: 3, DropLevel: 0.25}
	drops := 0
	const n = 30000
	for frame := 0; frame < n; frame++ {
		if neonFlicker(frame, 0, f) < 1 {
			drops++
		}
		if neonFlicker(frame, 17, f) != neonFlicker(frame+17, 0, f) {
			t.Fatalf("фаза должна быть сдвигом по кадрам (frame %d)", frame)
		}
	}
	if drops == 0 || drops > n/10 {
		t.Errorf("провалов %d из %d: ожидались редкие, но не нулевые", drops, n)
	}
}

// AC-4.3
func TestPoliceStrobe(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name                        string
		frame, phase, period, flash int
		red, blue                   float64
	}{
		{"p=0 красный", 0, 0, 36, 4, 1, 0},
		{"p=3 конец первой вспышки", 3, 0, 36, 4, 1, 0},
		{"p=4 пауза", 4, 0, 36, 4, 0, 0},
		{"p=5 пауза", 5, 0, 36, 4, 0, 0},
		{"p=9 вторая вспышка", 9, 0, 36, 4, 1, 0},
		{"p=12 после двойной", 12, 0, 36, 4, 0, 0},
		{"p=13 пауза", 13, 0, 36, 4, 0, 0},
		{"p=18 синий", 18, 0, 36, 4, 0, 1},
		{"p=23 пауза в синей половине", 23, 0, 36, 4, 0, 0},
		{"p=27 синий", 27, 0, 36, 4, 0, 1},
		{"p=35 выкл", 35, 0, 36, 4, 0, 0},
		{"следующий период", 36, 0, 36, 4, 1, 0},
		{"фаза сдвигает в синюю", 0, 18, 36, 4, 0, 1},
		{"фаза гасит", 0, 5, 36, 4, 0, 0},
		{"отрицательный кадр", -36, 0, 36, 4, 1, 0},
		{"отрицательная фаза", 0, -9, 36, 4, 0, 1},
		{"отрицательный p=35", -1, 0, 36, 4, 0, 0},
		{"большой кадр", 36 * 1_000_000, 0, 36, 4, 1, 0},
		{"period 0", 0, 0, 0, 4, 0, 0},
		{"period отрицательный", 0, 0, -36, 4, 0, 0},
		{"flash 0 — не горит", 0, 0, 36, 0, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			red, blue := policeStrobe(tt.frame, tt.phase, tt.period, tt.flash)
			if red != tt.red || blue != tt.blue {
				t.Errorf("= (%v, %v), want (%v, %v)", red, blue, tt.red, tt.blue)
			}
		})
	}
}

// AC-4.3
func TestBeaconAngle(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name         string
		frame        int
		phase, speed float64
		want         float64
	}{
		{"секунда на скорости π", 60, 0.5, math.Pi, 0.5 + math.Pi},
		{"начало — фаза", 0, 1.2, 4.2, 1.2},
		{"обратное вращение", 30, 0, -2, -1},
		{"нулевая скорость", 1000, 2.4, 0, 2.4},
		{"большой кадр", 3600, 0, 1, 60},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := beaconAngle(tt.frame, tt.phase, tt.speed); math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("= %v, want %v", got, tt.want)
			}
		})
	}
}

// AC-4.2
func TestAlarmPulse(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name          string
		frame, period int
		want          float64
	}{
		{"начало", 0, 60, 0},
		{"четверть", 15, 60, 0.5},
		{"пик", 30, 60, 1},
		{"полный период", 60, 60, 0},
		{"большой кадр", 60*10000 + 30, 60, 1},
		{"period 0", 7, 0, 1},
		{"period отрицательный", 7, -5, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := alarmPulse(tt.frame, tt.period); math.Abs(got-tt.want) > 1e-9 {
				t.Errorf("= %v, want %v", got, tt.want)
			}
		})
	}
}

// AC-4.2
func TestAmbientAt(t *testing.T) {
	t.Parallel()
	base := color.RGBA{R: 10, G: 200, B: 0, A: 255}
	peak := color.RGBA{R: 110, G: 100, B: 255, A: 255}
	tests := []struct {
		name string
		k    float64
		want color.RGBA
	}{
		{"k=0 — base", 0, base},
		{"k=1 — peak", 1, peak},
		{"k=2 зажат в peak", 2, peak},
		{"k<0 зажат в base", -3, base},
		{"середина с округлением", 0.5, color.RGBA{R: 60, G: 150, B: 128, A: 255}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := ambientAt(base, peak, tt.k); got != tt.want {
				t.Errorf("= %v, want %v", got, tt.want)
			}
		})
	}
	if got := ambientAt(color.RGBA{}, color.RGBA{}, 0); got.A != 255 {
		t.Errorf("A = %d, want 255", got.A)
	}
}

type wantDraw struct {
	cone         bool
	angle        float64
	half, radius float64
	clr          color.RGBA
	intensity    float64
}

func circle(f config.LightFeel, k float64) wantDraw {
	return wantDraw{radius: f.Radius, clr: f.Color, intensity: f.Intensity * k}
}

func cone(f config.LightFeel, angle float64) wantDraw {
	return wantDraw{cone: true, angle: angle, half: f.HalfAngle, radius: f.Radius, clr: f.Color, intensity: f.Intensity}
}

func checkDraws(t *testing.T, got []lightDraw, x, y float64, want []wantDraw) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("отрисовок %d, want %d: %+v", len(got), len(want), got)
	}
	for i, w := range want {
		g := got[i]
		if g.cone != w.cone || g.clr != w.clr || !near(g.angle, w.angle) || !near(g.half, w.half) ||
			!near(g.radius, w.radius) || !near(g.intensity, w.intensity) || g.x != x || g.y != y {
			t.Errorf("отрисовка %d = %+v, want %+v в (%v, %v)", i, g, w, x, y)
		}
	}
}

// AC-3.1
func TestLightDraws(t *testing.T) {
	t.Parallel()
	lights := config.Visual.Lights
	alarm := config.Visual.Alarm
	lamp := &lights.LampHall
	neon := &lights.NeonPink
	window := &lights.Window
	torch := &lights.Flashlight
	flash := &lights.Muzzle

	const frame = 100
	// Кадры тревоги: красная вспышка, пауза, синяя вспышка.
	const redAt, darkAt, blueAt = 0, 5, 18

	beacon := func(alarmFrame int) []wantDraw {
		a := beaconAngle(alarmFrame, 1.2, alarm.BeaconSpeed)
		return []wantDraw{cone(alarm.BeaconCone, a), cone(alarm.BeaconCone, a+math.Pi), circle(alarm.BeaconCore, 1)}
	}
	neonK := neonFlicker(frame, 17, lights.Neon)
	lampW := []wantDraw{circle(*lamp, 1)}
	neonW := []wantDraw{circle(*neon, neonK)}
	windowW := []wantDraw{cone(*window, -1.5)}
	torchW := []wantDraw{cone(*torch, 2)}
	flashW := []wantDraw{circle(*flash, 1)}

	tests := []struct {
		name       string
		l          Light
		alarm      Alarm
		alarmFrame int
		want       []wantDraw
	}{
		{"лампа off", Light{Kind: KindLamp, Feel: lamp, Angle: 3}, AlarmOff, redAt, lampW},
		{"лампа on", Light{Kind: KindLamp, Feel: lamp}, AlarmOn, redAt, lampW},
		{"лампа police", Light{Kind: KindLamp, Feel: lamp}, AlarmPolice, redAt, lampW},
		{"неон off", Light{Kind: KindNeon, Feel: neon, Phase: 17}, AlarmOff, redAt, neonW},
		{"неон on", Light{Kind: KindNeon, Feel: neon, Phase: 17}, AlarmOn, redAt, neonW},
		{"неон police", Light{Kind: KindNeon, Feel: neon, Phase: 17}, AlarmPolice, redAt, neonW},
		{"окно off", Light{Kind: KindWindow, Feel: window, Angle: -1.5}, AlarmOff, redAt, windowW},
		{"окно on — без строба", Light{Kind: KindWindow, Feel: window, Angle: -1.5}, AlarmOn, redAt, windowW},
		{"окно police, красная фаза", Light{Kind: KindWindow, Feel: window, Angle: -1.5}, AlarmPolice, redAt,
			[]wantDraw{cone(*window, -1.5), cone(alarm.StrobeRed, -1.5)}},
		{"окно police, синяя фаза", Light{Kind: KindWindow, Feel: window, Angle: -1.5}, AlarmPolice, blueAt,
			[]wantDraw{cone(*window, -1.5), cone(alarm.StrobeBlue, -1.5)}},
		{"окно police, пауза", Light{Kind: KindWindow, Feel: window, Angle: -1.5}, AlarmPolice, darkAt, windowW},
		{"окно police, фаза источника сдвигает строб", Light{Kind: KindWindow, Feel: window, Angle: -1.5, Phase: blueAt}, AlarmPolice, redAt,
			[]wantDraw{cone(*window, -1.5), cone(alarm.StrobeBlue, -1.5)}},
		{"маяк off — не горит", Light{Kind: KindBeacon, Angle: 1.2}, AlarmOff, 30, nil},
		{"маяк on", Light{Kind: KindBeacon, Angle: 1.2}, AlarmOn, 30, beacon(30)},
		{"маяк police", Light{Kind: KindBeacon, Angle: 1.2}, AlarmPolice, 45, beacon(45)},
		{"маяк игнорирует Feel", Light{Kind: KindBeacon, Angle: 1.2, Feel: &config.LightFeel{}}, AlarmOn, 0, beacon(0)},
		{"фонарик off", Light{Kind: KindFlashlight, Feel: torch, Angle: 2}, AlarmOff, redAt, torchW},
		{"фонарик on", Light{Kind: KindFlashlight, Feel: torch, Angle: 2}, AlarmOn, redAt, torchW},
		{"фонарик police", Light{Kind: KindFlashlight, Feel: torch, Angle: 2}, AlarmPolice, redAt, torchW},
		{"вспышка off", Light{Kind: KindFlash, Feel: flash, ttl: 1}, AlarmOff, redAt, flashW},
		{"вспышка on", Light{Kind: KindFlash, Feel: flash, ttl: 2}, AlarmOn, redAt, flashW},
		{"вспышка police", Light{Kind: KindFlash, Feel: flash, ttl: 2}, AlarmPolice, redAt, flashW},
		{"вспышка с ttl 0", Light{Kind: KindFlash, Feel: flash}, AlarmOff, redAt, nil},
		{"Off: лампа", Light{Kind: KindLamp, Feel: lamp, Off: true}, AlarmOff, redAt, nil},
		{"Off: окно в police", Light{Kind: KindWindow, Feel: window, Off: true}, AlarmPolice, redAt, nil},
		{"Off: маяк", Light{Kind: KindBeacon, Off: true}, AlarmOn, redAt, nil},
		{"Feel nil: лампа", Light{Kind: KindLamp}, AlarmOff, redAt, nil},
		{"Feel nil: неон", Light{Kind: KindNeon}, AlarmOn, redAt, nil},
		{"Feel nil: окно в police", Light{Kind: KindWindow}, AlarmPolice, redAt, nil},
		{"Feel nil: фонарик", Light{Kind: KindFlashlight}, AlarmOff, redAt, nil},
		{"Feel nil: вспышка", Light{Kind: KindFlash, ttl: 1}, AlarmOff, redAt, nil},
		{"Radius 0", Light{Kind: KindLamp, Feel: &config.LightFeel{Intensity: 1}}, AlarmOff, redAt, nil},
		{"Radius < 0", Light{Kind: KindLamp, Feel: &config.LightFeel{Radius: -1, Intensity: 1}}, AlarmOff, redAt, nil},
		{"Intensity 0", Light{Kind: KindLamp, Feel: &config.LightFeel{Radius: 10}}, AlarmOff, redAt, nil},
		{"неизвестный Kind", Light{Kind: Kind(99), Feel: lamp}, AlarmOn, redAt, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tt.l.X, tt.l.Y = 12, 34
			got := lightDraws(&tt.l, tt.alarm, frame, tt.alarmFrame, nil)
			checkDraws(t, got, 12, 34, tt.want)
		})
	}
}

func TestLightDrawsAppends(t *testing.T) {
	t.Parallel()
	dst := []lightDraw{{radius: 1}}
	got := lightDraws(&Light{Kind: KindLamp, Feel: &config.Visual.Lights.Player}, AlarmOff, 0, 0, dst)
	if len(got) != 2 || got[0].radius != 1 || got[1].radius != config.Visual.Lights.Player.Radius {
		t.Errorf("lightDraws должен дописывать в dst: %+v", got)
	}
}
