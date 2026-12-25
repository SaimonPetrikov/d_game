package lighting

import (
	"image"
	"testing"

	"d_game/camera"
	"d_game/config"
)

func newTestMap() *Map {
	return NewMap(camera.NewCamera(0, 0), config.ScreenWidth, config.ScreenHeight)
}

func TestNewMap(t *testing.T) {
	t.Parallel()
	m := newTestMap()
	if m.img != nil {
		t.Error("NewMap не должен создавать изображения")
	}
	if m.w != config.ScreenWidth || m.h != config.ScreenHeight || m.Alarm() != AlarmOff || m.IsDisposed() {
		t.Errorf("неожиданное начальное состояние: %+v", m)
	}
}

func TestMapAdd(t *testing.T) {
	t.Parallel()
	m := newTestMap()
	src := Light{Kind: KindLamp, X: 1}
	p := m.Add(src)
	p.X = 5
	if src.X != 1 {
		t.Error("Add должен копировать источник")
	}
	if len(m.lights) != 1 || m.lights[0] != p || m.lights[0].X != 5 {
		t.Error("указатель из Add должен управлять источником на карте")
	}
}

// AC-2.4
func TestMapRoomAt(t *testing.T) {
	t.Parallel()
	first := image.Rect(10, 10, 50, 50)
	second := image.Rect(40, 40, 100, 100)
	m := newTestMap()
	m.AddRoom(first)
	m.AddRoom(second)

	tests := []struct {
		name string
		x, y float64
		want image.Rectangle
		ok   bool
	}{
		{"внутри первой", 20, 20, first, true},
		{"внутри второй", 80, 80, second, true},
		{"пересечение — первая по порядку", 45, 45, first, true},
		{"левая верхняя граница включается", 10, 10, first, true},
		{"правая граница не включается", 100, 80, image.Rectangle{}, false},
		{"нижняя граница не включается", 80, 100, image.Rectangle{}, false},
		{"дробная точка у правой границы", 99.9, 80, second, true},
		{"дробная точка чуть левее комнаты — floor", 9.9, 20, image.Rectangle{}, false},
		{"отрицательные координаты", -0.5, -0.5, image.Rectangle{}, false},
		{"вне всех комнат", 1000, 1000, image.Rectangle{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, ok := m.RoomAt(tt.x, tt.y)
			if ok != tt.ok || got != tt.want {
				t.Errorf("RoomAt = %v, %v, want %v, %v", got, ok, tt.want, tt.ok)
			}
		})
	}
	t.Run("без комнат", func(t *testing.T) {
		t.Parallel()
		if _, ok := newTestMap().RoomAt(0, 0); ok {
			t.Error("ok должен быть false")
		}
	})
}

// AC-4.1
func TestMapAlarmCounters(t *testing.T) {
	t.Parallel()
	type step struct {
		set     bool
		alarm   Alarm
		updates int
	}
	set := func(a Alarm) step { return step{set: true, alarm: a} }
	upd := func(n int) step { return step{updates: n} }

	tests := []struct {
		name                      string
		steps                     []step
		wantAlarm                 Alarm
		wantFrame, wantAlarmFrame int
	}{
		{"без тревоги растёт только frame", []step{upd(3)}, AlarmOff, 3, 0},
		{"в тревогу растут оба", []step{upd(2), set(AlarmOn), upd(3)}, AlarmOn, 5, 3},
		{"On → Police не сбрасывает", []step{set(AlarmOn), upd(3), set(AlarmPolice), upd(2)}, AlarmPolice, 5, 5},
		{"Off замораживает alarmFrame", []step{set(AlarmOn), upd(3), set(AlarmOff), upd(2)}, AlarmOff, 5, 3},
		{"повторное включение начинает с нуля", []step{set(AlarmOn), upd(3), set(AlarmOff), set(AlarmOn)}, AlarmOn, 3, 0},
		{"Off → Police тоже обнуляет", []step{set(AlarmOn), upd(3), set(AlarmOff), set(AlarmPolice), upd(1)}, AlarmPolice, 4, 1},
		{"повторный On не сбрасывает", []step{set(AlarmOn), upd(3), set(AlarmOn)}, AlarmOn, 3, 3},
		{"Off → Off", []step{upd(1), set(AlarmOff)}, AlarmOff, 1, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			m := newTestMap()
			for _, s := range tt.steps {
				if s.set {
					m.SetAlarm(s.alarm)
				}
				for i := 0; i < s.updates; i++ {
					m.Update(config.UpdateWithDelta)
				}
			}
			if m.Alarm() != tt.wantAlarm || m.frame != tt.wantFrame || m.alarmFrame != tt.wantAlarmFrame {
				t.Errorf("alarm=%d frame=%d alarmFrame=%d, want %d %d %d",
					m.Alarm(), m.frame, m.alarmFrame, tt.wantAlarm, tt.wantFrame, tt.wantAlarmFrame)
			}
		})
	}
}

// AC-3.3
func TestMapFlash(t *testing.T) {
	t.Parallel()
	f := &config.Visual.Lights.Muzzle
	tests := []struct {
		name  string
		feel  *config.LightFeel
		ttls  []int
		alive []int // число вспышек после 0, 1, 2… Update
	}{
		{"два кадра", f, []int{2}, []int{1, 1, 0}},
		{"один кадр", f, []int{1}, []int{1, 0}},
		{"разные сроки", f, []int{1, 3, 2}, []int{3, 2, 1, 0, 0}},
		{"frames 0 — no-op", f, []int{0}, []int{0, 0}},
		{"frames < 0 — no-op", f, []int{-1}, []int{0}},
		{"feel nil — no-op", nil, []int{5}, []int{0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			m := newTestMap()
			for _, ttl := range tt.ttls {
				m.Flash(3, 4, tt.feel, ttl)
			}
			for i, want := range tt.alive {
				if i > 0 {
					m.Update(config.UpdateWithDelta)
				}
				if len(m.flashes) != want {
					t.Fatalf("после %d Update вспышек %d, want %d", i, len(m.flashes), want)
				}
				for j := range m.flashes {
					fl := &m.flashes[j]
					if fl.Kind != KindFlash || fl.X != 3 || fl.Y != 4 || fl.Feel != tt.feel {
						t.Errorf("вспышка = %+v", *fl)
					}
					if n := len(lightDraws(fl, AlarmOff, 0, 0, nil)); n != 1 {
						t.Errorf("живая вспышка даёт %d отрисовок", n)
					}
				}
			}
			if len(m.lights) != 0 {
				t.Error("Flash не должен добавлять постоянные источники")
			}
		})
	}
}

func TestMapFlashNil(t *testing.T) {
	t.Parallel()
	var m *Map
	m.Flash(1, 2, &config.Visual.Lights.Muzzle, 3) // не должно паниковать
}

func TestMapAmbient(t *testing.T) {
	t.Parallel()
	base := config.Visual.Light.Ambient
	a := config.Visual.Alarm
	peak := ambientAt(base, a.PulseColor, a.PulseDepth)
	tests := []struct {
		name       string
		alarm      Alarm
		alarmFrame int
		peak       bool
	}{
		{"без тревоги", AlarmOff, a.PulsePeriod / 2, false},
		{"тревога, начало пульса", AlarmOn, 0, false},
		{"тревога, пик", AlarmOn, a.PulsePeriod / 2, true},
		{"полиция, пик", AlarmPolice, a.PulsePeriod / 2, true},
		{"тревога, конец периода", AlarmOn, a.PulsePeriod, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			m := newTestMap()
			m.alarm, m.alarmFrame = tt.alarm, tt.alarmFrame
			want := base
			if tt.peak {
				want = peak
			}
			if got := m.ambient(); got != want {
				t.Errorf("ambient = %v, want %v", got, want)
			}
		})
	}
}
