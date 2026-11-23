package camera

import (
	"math"
	"math/rand"

	"d_game/config"
)

// Camera хранит оффсет отрисовки мира. X, Y = база + тряска (с округлением до пикселя
// при config.Feel.Camera.RoundToPixel); их читают все Draw.
type Camera struct {
	X, Y float64

	baseX, baseY     float64
	targetX, targetY float64
	followed         bool

	hasBounds                  bool
	minX, maxX, minY, maxY     float64
	shakeDirX, shakeDirY       float64
	shakeAmp, shakeJitter      float64
	shakeTotal, shakeLeft      int
	shakeOffsetX, shakeOffsetY float64
}

func NewCamera(x, y float64) *Camera {
	return &Camera{
		X:       x,
		Y:       y,
		baseX:   x,
		baseY:   y,
		targetX: x,
		targetY: y,
	}
}

// FollowTarget задаёт цель — центр экрана на точке (targetX, targetY) мира.
// При первом вызове база сразу ставится в цель.
func (c *Camera) FollowTarget(targetX, targetY, screenWidth, screenHeight float64) {
	c.targetX = -targetX + screenWidth/2.0
	c.targetY = -targetY + screenHeight/2.0
	if !c.followed {
		c.followed = true
		c.baseX, c.baseY = c.targetX, c.targetY
		c.clampBase()
		c.apply()
	}
}

// Update сглаживает базу к цели, ограничивает её границами и добавляет тряску.
func (c *Camera) Update() {
	if c.followed {
		lerp := config.Feel.Camera.FollowLerp
		c.baseX += (c.targetX - c.baseX) * lerp
		c.baseY += (c.targetY - c.baseY) * lerp
	}
	c.clampBase()

	if c.shakeLeft > 0 {
		c.shakeLeft--
	}
	c.updateShakeOffset()
	c.apply()
}

// Constrain запоминает границы камеры и сразу ограничивает базу.
func (c *Camera) Constrain(tilemapWidthPixels, tilemapHeightPixels, screenWidth, screenHeight float64) {
	c.hasBounds = true
	c.maxX = 50.0
	c.maxY = 50.0
	c.minX = screenWidth - tilemapWidthPixels - 50
	c.minY = screenHeight - tilemapHeightPixels - 50
	c.clampBase()
	c.apply()
}

// Shake запускает тряску: смещение оффсета = −dir·amp·k + rnd·jitter·k, k = остаток/всего кадров.
// Новая тряска заменяет текущую, если её amp не меньше остаточной амплитуды текущей.
func (c *Camera) Shake(dirX, dirY, amp, jitter float64, frames int) {
	if frames <= 0 {
		return
	}
	if c.shakeLeft > 0 && c.shakeTotal > 0 {
		residual := c.shakeAmp * float64(c.shakeLeft) / float64(c.shakeTotal)
		if amp < residual {
			return
		}
	}
	c.shakeDirX, c.shakeDirY = dirX, dirY
	c.shakeAmp, c.shakeJitter = amp, jitter
	c.shakeTotal, c.shakeLeft = frames, frames
	c.updateShakeOffset()
	c.apply()
}

// ScreenToWorld переводит экранные координаты в мировые без учёта тряски.
func (c *Camera) ScreenToWorld(sx, sy float64) (float64, float64) {
	return sx - c.baseX, sy - c.baseY
}

func (c *Camera) updateShakeOffset() {
	if c.shakeLeft <= 0 || c.shakeTotal <= 0 {
		c.shakeOffsetX, c.shakeOffsetY = 0, 0
		return
	}
	k := float64(c.shakeLeft) / float64(c.shakeTotal)
	c.shakeOffsetX = -c.shakeDirX*c.shakeAmp*k + (rand.Float64()*2-1)*c.shakeJitter*k
	c.shakeOffsetY = -c.shakeDirY*c.shakeAmp*k + (rand.Float64()*2-1)*c.shakeJitter*k
}

func (c *Camera) clampBase() {
	if !c.hasBounds {
		return
	}
	c.baseX = math.Max(math.Min(c.baseX, c.maxX), c.minX)
	c.baseY = math.Max(math.Min(c.baseY, c.maxY), c.minY)
}

func (c *Camera) apply() {
	c.X = c.baseX + c.shakeOffsetX
	c.Y = c.baseY + c.shakeOffsetY
	if config.Feel.Camera.RoundToPixel {
		c.X = math.Round(c.X)
		c.Y = math.Round(c.Y)
	}
}
