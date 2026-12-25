package main

import (
	"d_game/config"
	"d_game/controls"
	"d_game/core/game"
	"d_game/core/input"
	"d_game/lighting"
	mainmenuscene "d_game/scenes/main_menu_scene"
	"d_game/sound"
	"fmt"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type state struct {
	screenId int
}

type Game struct {
	inputSystem input.System
	ctx         *game.Context
	frame       int // кадры с запуска, для пост-эффекта
	offscreen   *ebiten.Image
}

func main() {
	ebiten.SetWindowSize(1020, 720)
	ebiten.SetWindowTitle("Ebiten UI Demo")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	// ebiten.SetScreenClearedEveryFrame(false)
	// ebiten.SetVsyncEnabled(false)

	context := game.NewContext()

	g := &Game{
		ctx: context,
	}

	g.inputSystem.Init(input.SystemConfig{
		DevicesEnabled: input.AnyDevice,
	})
	context.Sound = sound.NewBank()
	context.Input = g.inputSystem.NewHandler(0, controls.DefaultKeymap)

	game.ChangeScene(context, mainmenuscene.NewMainMenuController(context))

	err := ebiten.RunGame(g)
	if err != nil {
		log.Print(err)
	}
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return config.ScreenWidth, config.ScreenHeight
}

func (g *Game) Update() error {
	g.inputSystem.Update()
	g.frame++
	if g.ctx.ConsumeHitStopFrame() {
		return nil
	}
	g.ctx.CurrentScene().UpdateWithDelta(config.UpdateWithDelta)
	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	if g.offscreen == nil {
		g.offscreen = ebiten.NewImage(config.ScreenWidth, config.ScreenHeight)
	}
	g.offscreen.Clear()
	g.ctx.CurrentScene().Draw(g.offscreen)
	lighting.DrawPost(screen, g.offscreen, g.frame)
	ebitenutil.DebugPrintAt(screen, fmt.Sprint(ebiten.ActualTPS()), 600, 750)
}
