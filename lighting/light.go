// Package lighting — карта освещённости уровня и пост-эффект экрана.
package lighting

import (
	"image"
	"image/color"
	"math"

	"d_game/config"
)

// Kind — тип источника света.
type Kind int

const (
	KindLamp Kind = iota
	KindNeon
	KindWindow
	KindBeacon
	KindFlashlight
	KindFlash // короткая вспышка, создаётся только через Map.Flash
)

// Alarm — режим тревоги.
type Alarm int

const (
	AlarmOff Alarm = iota
	AlarmOn
	AlarmPolice
	alarmCount
)

// Next — следующий режим по кругу.
func (a Alarm) Next() Alarm {
	return (a + 1) % alarmCount
}

// Light — источник света в мировых координатах.
type Light struct {
	Kind  Kind
	X, Y  float64           // мировые px
	Angle float64           // конус: направление; маяк: начальная фаза
	Phase int               // сдвиг в кадрах: мерцание, строб
	Room  image.Rectangle   // клип в мировых px; пустой — RoomAt(X, Y) при Draw
	Feel  *config.LightFeel // не используется у KindBeacon
	Off   bool
	ttl   int // KindFlash
}

// falloff — мягкий спад яркости по относительному расстоянию d от источника.
func falloff(d float64) float64 {
	if d >= 1 {
		return 0
	}
	k := 1 - d*d
	return k * k
}

// coneFalloff — яркость по углу theta от оси конуса с полууглом half;
// softness — доля полуугла под мягкий край.
func coneFalloff(theta, half, softness float64) float64 {
	a := math.Abs(theta)
	if a >= half {
		return 0
	}
	inner := half * (1 - softness)
	if a <= inner {
		return 1
	}
	t := (half - a) / (half - inner)
	return t * t * (3 - 2*t)
}

// screenClip переводит комнату в экранные координаты и обрезает экраном.
// Пустая комната — весь экран. false — комната вне экрана.
func screenClip(room image.Rectangle, camX, camY float64, screen image.Rectangle) (image.Rectangle, bool) {
	if room.Empty() {
		return screen, true
	}
	offset := image.Pt(int(math.Floor(camX)), int(math.Floor(camY)))
	clip := room.Add(offset).Intersect(screen)
	return clip, !clip.Empty()
}

// neonFlicker — множитель яркости неона: гул и редкие детерминированные провалы.
func neonFlicker(frame, phase int, f config.FlickerFeel) float64 {
	t := frame + phase
	k := 1.0
	if f.HumPeriod > 0 {
		k -= f.HumDepth * (0.5 + 0.5*math.Sin(2*math.Pi*float64(t)/float64(f.HumPeriod)))
	}
	if f.DropFrames > 0 && int(hash(uint32(t/f.DropFrames))%1000) < f.DropPerMille {
		k *= f.DropLevel
	}
	return k
}

// hash — целочисленное перемешивание бит.
func hash(v uint32) uint32 {
	v = (v ^ (v >> 16)) * 0x45d9f3b
	v = (v ^ (v >> 16)) * 0x45d9f3b
	return v ^ (v >> 16)
}

// lightDraw — одна отрисовка спрайта света.
type lightDraw struct {
	cone                      bool
	half, x, y, angle, radius float64
	clr                       color.RGBA
	intensity                 float64
}

// draw — отрисовка с параметрами f в точке источника l.
func (l *Light) draw(f *config.LightFeel, cone bool, angle, k float64) lightDraw {
	d := lightDraw{
		cone:      cone,
		x:         l.X,
		y:         l.Y,
		radius:    f.Radius,
		clr:       f.Color,
		intensity: f.Intensity * k,
	}
	if cone {
		d.half, d.angle = f.HalfAngle, angle
	}
	return d
}

// appendVisible добавляет отрисовку, если у неё есть радиус и яркость.
func appendVisible(dst []lightDraw, d lightDraw) []lightDraw {
	if d.radius <= 0 || d.intensity <= 0 {
		return dst
	}
	return append(dst, d)
}

// lightDraws добавляет в dst отрисовки источника l на текущем кадре.
func lightDraws(l *Light, a Alarm, frame, alarmFrame int, dst []lightDraw) []lightDraw {
	if l.Off {
		return dst
	}
	if l.Kind == KindBeacon {
		return beaconDraws(l, a, alarmFrame, dst)
	}
	if l.Feel == nil || l.Feel.Radius <= 0 || l.Feel.Intensity <= 0 {
		return dst
	}
	switch l.Kind {
	case KindLamp:
		dst = appendVisible(dst, l.draw(l.Feel, false, 0, 1))
	case KindNeon:
		dst = appendVisible(dst, l.draw(l.Feel, false, 0, neonFlicker(frame, l.Phase, config.Visual.Lights.Neon)))
	case KindWindow:
		dst = appendVisible(dst, l.draw(l.Feel, true, l.Angle, 1))
		if a == AlarmPolice {
			f := config.Visual.Alarm
			red, blue := policeStrobe(alarmFrame, l.Phase, f.StrobePeriod, f.StrobeFlashFrames)
			dst = appendVisible(dst, l.draw(&f.StrobeRed, true, l.Angle, red))
			dst = appendVisible(dst, l.draw(&f.StrobeBlue, true, l.Angle, blue))
		}
	case KindFlashlight:
		dst = appendVisible(dst, l.draw(l.Feel, true, l.Angle, 1))
	case KindFlash:
		if l.ttl > 0 {
			dst = appendVisible(dst, l.draw(l.Feel, false, 0, 1))
		}
	}
	return dst
}

// beaconDraws — маяк горит только в тревогу: два встречных конуса и ядро.
func beaconDraws(l *Light, a Alarm, alarmFrame int, dst []lightDraw) []lightDraw {
	if a == AlarmOff {
		return dst
	}
	f := config.Visual.Alarm
	angle := beaconAngle(alarmFrame, l.Angle, f.BeaconSpeed)
	dst = appendVisible(dst, l.draw(&f.BeaconCone, true, angle, 1))
	dst = appendVisible(dst, l.draw(&f.BeaconCone, true, angle+math.Pi, 1))
	return appendVisible(dst, l.draw(&f.BeaconCore, false, 0, 1))
}

// policeStrobe — яркость красного и синего стробов: полпериода на цвет, в каждой половине двойная вспышка.
func policeStrobe(frame, phase, period, flash int) (red, blue float64) {
	if period <= 0 {
		return 0, 0
	}
	p := ((frame+phase)%period + period) % period
	half := period / 2
	q, isRed := p, p < half
	if !isRed {
		q -= half
	}
	if !(q < flash || (q >= 2*flash && q < 3*flash)) {
		return 0, 0
	}
	if isRed {
		return 1, 0
	}
	return 0, 1
}

// beaconAngle — направление луча маяка с начальной фазой phase и скоростью speed рад/с.
func beaconAngle(alarmFrame int, phase, speed float64) float64 {
	return phase + speed*float64(alarmFrame)*config.UpdateWithDelta
}

// alarmPulse — пульсация тревоги 0..1 с периодом period кадров.
func alarmPulse(alarmFrame, period int) float64 {
	if period <= 0 {
		return 1
	}
	return 0.5 - 0.5*math.Cos(2*math.Pi*float64(alarmFrame)/float64(period))
}

// ambientAt — цвет темноты между base и peak; k зажимается в [0, 1].
func ambientAt(base, peak color.RGBA, k float64) color.RGBA {
	k = math.Max(0, math.Min(k, 1))
	lerp := func(a, b uint8) uint8 {
		return uint8(math.Round(float64(a) + (float64(b)-float64(a))*k))
	}
	out := base
	out.R, out.G, out.B, out.A = lerp(base.R, peak.R), lerp(base.G, peak.G), lerp(base.B, peak.B), 255
	return out
}
