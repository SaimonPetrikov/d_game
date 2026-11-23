package game

import (
	"d_game/core/gscene"
	"d_game/core/input"
	"d_game/core/resolve_collision"
	"d_game/sound"

	"github.com/ebitenui/ebitenui"
	"github.com/quasilyte/gmath"
)

type Context struct {
	Rand  gmath.Rand
	UI    *ebitenui.UI
	Input *input.Handler
	Space *resolve_collision.Space

	// HitStopFrames — сколько кадров сцена не обновляется (hit-stop).
	HitStopFrames int

	// Sound создаётся в main() один раз на процесс (audio.Context может быть только один).
	Sound *sound.Bank

	WindowWidth  int
	WindowHeight int

	scene gscene.GameRunner
}

func ChangeScene[ControllerAccessor any](ctx *Context, c gscene.Controller[ControllerAccessor]) {
	s := gscene.NewRootScene[ControllerAccessor](c)
	ctx.scene = s
}

func NewContext() *Context {
	return &Context{}
}

func (ctx *Context) CurrentScene() gscene.GameRunner {
	return ctx.scene
}

// ConsumeHitStopFrame: если HitStopFrames > 0 — уменьшает счётчик на 1 и возвращает true.
func (ctx *Context) ConsumeHitStopFrame() bool {
	if ctx.HitStopFrames > 0 {
		ctx.HitStopFrames--
		return true
	}
	return false
}
