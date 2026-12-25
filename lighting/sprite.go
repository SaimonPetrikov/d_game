package lighting

import (
	"math"

	"d_game/config"

	"github.com/hajimehoshi/ebiten/v2"
)

// Спрайты света генерируются один раз на процесс (вызываются из игрового цикла).
var (
	radialCache *ebiten.Image
	coneCache   = map[float64]*ebiten.Image{} // по полууглу
)

func radialSprite() *ebiten.Image {
	if radialCache == nil {
		size := config.Visual.Light.TextureSize
		radialCache = newSprite(size, radialPixels(size))
	}
	return radialCache
}

func coneSprite(half float64) *ebiten.Image {
	img, ok := coneCache[half]
	if !ok {
		size := config.Visual.Light.TextureSize
		img = newSprite(size, conePixels(size, half, config.Visual.Light.ConeSoftness))
		coneCache[half] = img
	}
	return img
}

func newSprite(size int, pixels []byte) *ebiten.Image {
	img := ebiten.NewImage(size, size)
	img.WritePixels(pixels)
	return img
}

// radialPixels — мягкий круг: premultiplied белые пиксели RGBA.
func radialPixels(size int) []byte {
	return spritePixels(size, func(dx, dy, radius float64) float64 {
		return falloff(math.Hypot(dx, dy) / radius)
	})
}

// conePixels — мягкий конус с вершиной в центре текстуры и осью +X.
func conePixels(size int, half, softness float64) []byte {
	return spritePixels(size, func(dx, dy, radius float64) float64 {
		return falloff(math.Hypot(dx, dy)/radius) * coneFalloff(math.Atan2(dy, dx), half, softness)
	})
}

// spritePixels заполняет квадрат size×size яркостью value(dx, dy, radius) от центра пикселя.
func spritePixels(size int, value func(dx, dy, radius float64) float64) []byte {
	pixels := make([]byte, 4*size*size)
	radius := float64(size) / 2
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			v := uint8(math.Round(255 * value(float64(x)+0.5-radius, float64(y)+0.5-radius, radius)))
			i := 4 * (y*size + x)
			pixels[i], pixels[i+1], pixels[i+2], pixels[i+3] = v, v, v, v
		}
	}
	return pixels
}
