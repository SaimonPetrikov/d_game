package objects

import (
	"d_game/config"
	utils "d_game/core/utils"
	"image"
	"log"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
)

// stripFrames — число кадров в горизонтальной ленте.
func stripFrames(width, frameSize int) int {
	if frameSize <= 0 {
		return 0
	}
	return width / frameSize
}

// loadStrip режет горизонтальную ленту на кадры frameSize×frameSize.
func loadStrip(path string, frameSize int) []*ebiten.Image {
	img := utils.LoadImage(path)
	n := stripFrames(img.Bounds().Dx(), frameSize)
	if n == 0 {
		log.Printf("objects: strip %s is narrower than one frame", path)
		return nil
	}
	frames := make([]*ebiten.Image, n)
	for i := range frames {
		frames[i] = img.SubImage(image.Rect(i*frameSize, 0, (i+1)*frameSize, frameSize)).(*ebiten.Image)
	}
	return frames
}

// walkFrame — номер кадра ленты: 0 — покой, 1…walkFrames — цикл шага по пройденному пути.
func walkFrame(stride float64, f config.LegsFeel, walkFrames int, moving bool) int {
	if !moving || walkFrames <= 0 {
		return 0
	}
	if f.FrameDistance <= 0 {
		return 1
	}
	return 1 + int(stride/f.FrameDistance)%walkFrames
}

// turnTowards поворачивает cur к target по кратчайшей дуге не более чем на maxStep.
// maxStep <= 0 — сразу цель.
func turnTowards(cur, target, maxStep float64) float64 {
	diff := math.Remainder(target-cur, 2*math.Pi)
	if maxStep <= 0 || math.Abs(diff) <= maxStep {
		return target
	}
	return cur + math.Copysign(maxStep, diff)
}

// legsStep обновляет угол ног и пройденный путь по фактическому смещению step за кадр.
func legsStep(angle, stride float64, step Vector, delta float64, f config.LegsFeel) (newAngle, newStride float64, moving bool) {
	dist := math.Hypot(step.X, step.Y)
	moving = dist > 0 && delta > 0 && dist/delta >= f.MinSpeed
	if !moving {
		return angle, 0, false
	}
	return turnTowards(angle, math.Atan2(step.Y, step.X), f.TurnRate*delta), stride + dist, true
}

// drawLegs рисует кадр ног с пивотом в центре кадра; white — белым силуэтом.
func drawLegs(screen *ebiten.Image, frames []*ebiten.Image, frame int, angle float64, center Vector, camX, camY float64, white bool) {
	if frame < 0 || frame >= len(frames) {
		return
	}
	img := frames[frame]
	b := img.Bounds()

	var geom ebiten.GeoM
	geom.Translate(-float64(b.Dx())/2, -float64(b.Dy())/2)
	geom.Rotate(angle)
	geom.Translate(center.X+camX, center.Y+camY)

	if white {
		colorm.DrawImage(screen, img, whiteSilhouette, &colorm.DrawImageOptions{GeoM: geom})
		return
	}
	screen.DrawImage(img, &ebiten.DrawImageOptions{GeoM: geom})
}
