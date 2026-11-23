package particles

import (
	"image/color"

	"d_game/camera"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// BloodLayer — постоянный слой пятен размером с карту.
type BloodLayer struct {
	img  *ebiten.Image
	w, h int
	cam  *camera.Camera
}

func NewBloodLayer(w, h int, cam *camera.Camera) *BloodLayer {
	return &BloodLayer{img: ebiten.NewImage(w, h), w: w, h: h, cam: cam}
}

// Stamp рисует квадрат size px с центром в мировой точке (x, y); вне карты — игнор.
func (l *BloodLayer) Stamp(x, y, size float64, clr color.RGBA) {
	if x < 0 || y < 0 || x >= float64(l.w) || y >= float64(l.h) {
		return
	}
	vector.DrawFilledRect(l.img, float32(x-size/2), float32(y-size/2), float32(size), float32(size), clr, false)
}

func (l *BloodLayer) Draw(screen *ebiten.Image) {
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(l.cam.X, l.cam.Y)
	screen.DrawImage(l.img, op)
}

func (l *BloodLayer) IsDisposed() bool {
	return false
}
