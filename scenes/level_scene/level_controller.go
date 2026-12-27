package level_scene

import (
	"d_game/camera"
	"d_game/config"
	"d_game/controls"
	"d_game/core/astar"
	"d_game/core/game"
	"d_game/core/gobjects"
	"d_game/core/gscene"
	"d_game/core/resolve_collision"
	"d_game/lighting"
	"d_game/objects"
	"d_game/particles"
)

type scene = gscene.Scene[*LevelController]
type gameObject = gobjects.Object
type ObjectType = gobjects.ObjectType

type LevelController struct {
	ctx *game.Context
}

var sceneState = &objects.State[LevelController]{}

func NewLevelController(ctx *game.Context) *LevelController {
	return &LevelController{ctx: ctx}
}

func (c *LevelController) Init(s *gscene.RootScene[*LevelController]) {
	// Сброс состояния уровня: должен идти до s.AddObject(levelMap),
	// потому что tileNode.Init сразу кладёт стены в ctx.Space.
	sceneState = &objects.State[LevelController]{}
	c.ctx.Space = resolve_collision.NewSpace(config.SpaceWidth, config.SpaceHigh, config.CellWidth, config.CellHigh)
	c.ctx.HitStopFrames = 0

	sceneState.PathMap = make(map[[2]int][]astar.Pather)
	sceneState.Cam = camera.NewCamera(20, 20)

	levelMap := newMap()
	sceneState.Tiles = levelMap.levelMap.TileSet
	s.AddObject(levelMap)

	// Слой крови сразу после карты: рисуется под персонажами и трупами.
	sceneState.Blood = particles.NewBloodLayer(
		levelMap.levelMap.WidthCount*config.CellWidth,
		levelMap.levelMap.HeightCount*config.CellHigh,
		sceneState.Cam,
	)
	s.AddGraphics(sceneState.Blood)

	sceneState.Light = lighting.NewMap(sceneState.Cam, config.ScreenWidth, config.ScreenHeight)
	for _, room := range firstMapRooms() {
		sceneState.Light.AddRoom(room)
	}
	for _, light := range firstMapLights() {
		sceneState.Light.Add(light)
	}

	factory := objects.NewFactory(s)
	factory.State = sceneState
	factory.State.Space = c.ctx.Space
	factory.State.HitStop = &c.ctx.HitStopFrames
	factory.State.Sound = c.ctx.Sound

	for _, spec := range firstMapGuards() {
		npc := factory.CreatePoliceman(spec)
		factory.State.NpcLst = append(factory.State.NpcLst, npc)
		factory.State.AddToSpace(npc.Object)
		s.AddObject(npc)
	}

	player := factory.CreatePlayer(c.ctx.Input)
	factory.State.AddToSpace(player.Object)
	sceneState.Player = player
	s.AddObject(player)
	// Свет после игрока: всё созданное позже (трассеры, частицы) рисуется поверх.
	s.AddGraphics(sceneState.Light)
	// Экран смерти: графику подключит сам, когда игрок умрёт.
	s.AddObject(newDeathScreen(player))

	// Камера сразу на игроке: первая цель применяется без подлёта.
	sceneState.Cam.Constrain(
		float64(levelMap.levelMap.WidthCount)*16.0,
		float64(levelMap.levelMap.HeightCount)*16.0,
		config.ScreenWidth,
		config.ScreenHeight,
	)
	center := player.Center()
	sceneState.Cam.FollowTarget(center.X, center.Y, config.ScreenWidth, config.ScreenHeight)
}

func (c *LevelController) Update(delta float64) {
	if c.ctx.Input.ActionIsJustPressed(controls.ActionRestart) {
		// Старая сцена дорабатывает тик: отключаем её hit-stop, чтобы он не попал в новый уровень.
		sceneState.HitStop = nil
		game.ChangeScene(c.ctx, NewLevelController(c.ctx))
		return
	}
	if c.ctx.Input.ActionIsJustPressed(controls.ActionDebugAlarm) {
		sceneState.Light.SetAlarm(sceneState.Light.Alarm().Next())
	}
	sceneState.Light.Update(delta)
}
