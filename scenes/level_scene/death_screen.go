package level_scene

import (
	"d_game/config"
	"d_game/objects"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Размер глифа отладочного шрифта Ebiten, px.
const (
	debugGlyphWidth  = 6
	debugGlyphHeight = 16
)

// deathScreen затемняет кадр и предлагает рестарт после смерти игрока.
type deathScreen struct {
	player  *objects.Player[LevelController]
	scene   *scene
	shown   bool
	frames  int
	textImg *ebiten.Image // создаётся лениво в Draw
}

func newDeathScreen(player *objects.Player[LevelController]) *deathScreen {
	return &deathScreen{player: player}
}

// Init не добавляет графику: экран должен лечь поверх всего, что будет на сцене в момент смерти.
func (d *deathScreen) Init(s *scene) {
	d.scene = s
}

func (d *deathScreen) Update(delta float64) {
	if !d.shown && d.player != nil && d.player.IsDead() {
		d.shown = true
		d.scene.AddGraphics(d)
	}
	if d.shown {
		d.frames++
	}
}

// Draw рисует в экранных координатах, без камеры.
func (d *deathScreen) Draw(screen *ebiten.Image) {
	feel := &config.Visual.Death
	alpha := deathAlpha(d.frames, feel.FadeFrames, feel.DimAlpha)
	vector.DrawFilledRect(screen, 0, 0, config.ScreenWidth, config.ScreenHeight, config.Premul(feel.DimColor, alpha), false)

	if d.frames < feel.TextDelay {
		return
	}
	if d.textImg == nil {
		d.textImg = ebiten.NewImage(len(feel.Text)*debugGlyphWidth+1, debugGlyphHeight)
		ebitenutil.DebugPrintAt(d.textImg, feel.Text, 0, 0)
	}
	size := d.textImg.Bounds().Size()
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(feel.TextScale, feel.TextScale)
	op.GeoM.Translate(
		(config.ScreenWidth-float64(size.X)*feel.TextScale)/2,
		(config.ScreenHeight-float64(size.Y)*feel.TextScale)/2,
	)
	op.ColorScale.ScaleWithColor(feel.TextColor)
	screen.DrawImage(d.textImg, op)
}

func (d *deathScreen) IsDisposed() bool {
	return false
}

// deathAlpha — непрозрачность затемнения: нарастает до max за fadeFrames кадров.
func deathAlpha(frames, fadeFrames int, max uint8) uint8 {
	if frames <= 0 {
		return 0
	}
	if fadeFrames <= 0 || frames >= fadeFrames {
		return max
	}
	return uint8(int(max) * frames / fadeFrames)
}
