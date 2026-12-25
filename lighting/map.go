package lighting

import (
	"image"
	"image/color"
	"math"

	"d_game/camera"
	"d_game/config"

	"github.com/hajimehoshi/ebiten/v2"
)

// multiplyBlend умножает сцену на карту освещённости, альфа сцены не меняется.
var multiplyBlend = ebiten.Blend{
	BlendFactorSourceRGB:        ebiten.BlendFactorDestinationColor,
	BlendFactorSourceAlpha:      ebiten.BlendFactorZero,
	BlendFactorDestinationRGB:   ebiten.BlendFactorZero,
	BlendFactorDestinationAlpha: ebiten.BlendFactorOne,
	BlendOperationRGB:           ebiten.BlendOperationAdd,
	BlendOperationAlpha:         ebiten.BlendOperationAdd,
}

// Map — карта освещённости размером с логический экран. Реализует gscene.Graphics.
type Map struct {
	cam               *camera.Camera
	w, h              int
	rooms             []image.Rectangle
	lights            []*Light
	flashes           []Light
	alarm             Alarm
	frame, alarmFrame int
	img               *ebiten.Image
	draws             []lightDraw // буфер, чтобы не выделять память каждый кадр
}

// NewMap не создаёт изображений: img появляется при первом Draw.
func NewMap(cam *camera.Camera, w, h int) *Map {
	return &Map{cam: cam, w: w, h: h}
}

// AddRoom добавляет комнату; порядок добавления — приоритет RoomAt.
func (m *Map) AddRoom(r image.Rectangle) {
	m.rooms = append(m.rooms, r)
}

// Add добавляет постоянный источник и возвращает указатель для управления им.
func (m *Map) Add(l Light) *Light {
	p := &l
	m.lights = append(m.lights, p)
	return p
}

// Flash зажигает короткую вспышку на frames кадров. На nil-карте, при f == nil или frames <= 0 — no-op.
func (m *Map) Flash(x, y float64, f *config.LightFeel, frames int) {
	if m == nil || f == nil || frames <= 0 {
		return
	}
	m.flashes = append(m.flashes, Light{Kind: KindFlash, X: x, Y: y, Feel: f, ttl: frames})
}

// RoomAt возвращает первую комнату, содержащую мировую точку (x, y).
func (m *Map) RoomAt(x, y float64) (image.Rectangle, bool) {
	p := image.Pt(int(math.Floor(x)), int(math.Floor(y)))
	for _, r := range m.rooms {
		if p.In(r) {
			return r, true
		}
	}
	return image.Rectangle{}, false
}

// SetAlarm меняет режим тревоги; при включении пульсация и маяки стартуют с начала.
func (m *Map) SetAlarm(a Alarm) {
	if m.alarm == AlarmOff && a != AlarmOff {
		m.alarmFrame = 0
	}
	m.alarm = a
}

func (m *Map) Alarm() Alarm {
	return m.alarm
}

// Update продвигает время света на кадр.
func (m *Map) Update(_ float64) {
	m.frame++
	if m.alarm != AlarmOff {
		m.alarmFrame++
	}

	live := m.flashes[:0]
	for _, f := range m.flashes {
		if f.ttl--; f.ttl > 0 {
			live = append(live, f)
		}
	}
	m.flashes = live
}

// Draw накладывает освещение на уже нарисованную сцену.
func (m *Map) Draw(screen *ebiten.Image) {
	if m.img == nil {
		m.img = ebiten.NewImage(m.w, m.h)
	}
	m.img.Fill(m.ambient())
	for _, l := range m.lights {
		m.drawLight(l)
	}
	for i := range m.flashes {
		m.drawLight(&m.flashes[i])
	}

	screen.DrawImage(m.img, &ebiten.DrawImageOptions{Blend: multiplyBlend})
	if g := float32(config.Visual.Light.Glow); g > 0 {
		op := &ebiten.DrawImageOptions{Blend: ebiten.BlendLighter}
		op.ColorScale.Scale(g, g, g, 1)
		screen.DrawImage(m.img, op)
	}
}

// ambient — цвет темноты; в тревогу пульсирует цветом тревоги.
func (m *Map) ambient() color.RGBA {
	base := config.Visual.Light.Ambient
	if m.alarm == AlarmOff {
		return base
	}
	f := config.Visual.Alarm
	return ambientAt(base, f.PulseColor, alarmPulse(m.alarmFrame, f.PulsePeriod)*f.PulseDepth)
}

func (m *Map) IsDisposed() bool {
	return false
}

// drawLight рисует источник на карте освещённости с клипом по его комнате.
func (m *Map) drawLight(l *Light) {
	room := l.Room
	if room.Empty() {
		room, _ = m.RoomAt(l.X, l.Y) // не найдена — без клипа
	}
	clip, ok := screenClip(room, m.cam.X, m.cam.Y, m.img.Bounds())
	if !ok {
		return
	}
	m.draws = lightDraws(l, m.alarm, m.frame, m.alarmFrame, m.draws[:0])
	if len(m.draws) == 0 {
		return
	}
	// Координаты отрисовки в под-изображение — координаты исходного изображения.
	dst := m.img.SubImage(clip).(*ebiten.Image)
	for _, d := range m.draws {
		var sprite *ebiten.Image
		if d.cone {
			sprite = coneSprite(d.half)
		} else {
			sprite = radialSprite()
		}
		half := float64(sprite.Bounds().Dx()) / 2
		op := &ebiten.DrawImageOptions{Blend: ebiten.BlendLighter, Filter: ebiten.FilterLinear}
		op.GeoM.Translate(-half, -half)
		op.GeoM.Scale(d.radius/half, d.radius/half)
		op.GeoM.Rotate(d.angle)
		op.GeoM.Translate(d.x+m.cam.X, d.y+m.cam.Y)
		op.ColorScale.ScaleWithColor(d.clr)
		i := float32(d.intensity)
		op.ColorScale.Scale(i, i, i, 1)
		dst.DrawImage(sprite, op)
	}
}
