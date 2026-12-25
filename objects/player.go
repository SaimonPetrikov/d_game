package objects

import (
	"d_game/config"
	"d_game/controls"
	"d_game/core/gmap"
	"d_game/core/gobjects"
	"d_game/core/gscene"
	"d_game/core/input"
	"d_game/core/resolve_collision"
	utils "d_game/core/utils"
	"d_game/lighting"
	"d_game/sound"
	"math"
	"math/rand"

	"github.com/hajimehoshi/ebiten/v2"
)

//todo сделать круг

type Player[ControllerAccessor any] struct {
	health int
	level  int
	TileId int
	scene  *gscene.Scene[*ControllerAccessor]
	state  *State[ControllerAccessor]
	*input.Handler
	gameObject
	angle        float64
	weapons      [weaponCount]weapon
	current      weaponID
	cooldown     int
	spread       float64
	triggerHeld  bool
	recoilFrames int
	flashFrames  int

	legs              []*ebiten.Image
	legsAngle, stride float64
	legsFrame         int

	light *lighting.Light // свет вокруг игрока; nil, если света нет
}

func newPlayer[ControllerAccessor any](handler *input.Handler, state *State[ControllerAccessor]) *Player[ControllerAccessor] {
	p := &Player[ControllerAccessor]{
		health: 10,
		level:  1,
		gameObject: gobjects.Object{
			Body: gobjects.Body{
				MaxSpeed: config.Feel.Player.MaxSpeed,
				Accel:    config.Feel.Player.Accel,
				Friction: config.Feel.Player.Friction,
			},
			Object: resolve_collision.NewObject(20, 20, config.Feel.Player.Hitbox, config.Feel.Player.Hitbox, "player"),
		},
		Handler: handler,
		state:   state,
	}
	p.weapons[weaponPistol] = weapon{
		feel: &config.Feel.Pistol,
		shot: sound.PistolShot,
		sprites: [2]*ebiten.Image{
			utils.LoadImage("assets/player/Handgun1.png"),
			utils.LoadImage("assets/player/Handgun2.png"),
		},
	}
	p.weapons[weaponMachineGun] = weapon{
		feel: &config.Feel.MachineGun,
		shot: sound.MachineGunShot,
		sprites: [2]*ebiten.Image{
			utils.LoadImage("assets/player/MachineGun1.png"),
			utils.LoadImage("assets/player/MachineGun2.png"),
		},
	}
	p.legs = loadStrip("assets/player/legs.png", config.Visual.PlayerLegs.FrameSize)
	p.spread = p.weapons[p.current].feel.SpreadMin
	start := p.Center()
	p.TileId = gmap.GetTileInSlice(start.X, start.Y)
	p.Sprite = p.weapons[p.current].sprites[0]
	if state.Light != nil {
		p.light = state.Light.Add(lighting.Light{
			Kind: lighting.KindLamp,
			X:    start.X,
			Y:    start.Y,
			Feel: &config.Visual.Lights.Player,
		})
	}

	// sceneState.Player = p

	return p
}

func (p *Player[ControllerAccessor]) Init(s *gscene.Scene[*ControllerAccessor]) {
	//todo вынести в event
	p.scene = s
	s.AddGraphics(p)
}

func (p *Player[ControllerAccessor]) Draw(screen *ebiten.Image) {
	w := &p.weapons[p.current]

	img := w.sprites[0]
	if p.flashFrames > 0 {
		img = w.sprites[1]
	}

	tileOption := &ebiten.DrawImageOptions{}

	// ось вращения спрайта 30x16 — в (8, 8)
	tileOption.GeoM.Translate(-8, -8)
	tileOption.GeoM.Rotate(p.angle)

	center := p.Center()
	// ноги под корпусом, без отдачи
	drawLegs(screen, p.legs, p.legsFrame, p.legsAngle, center, p.state.Cam.X, p.state.Cam.Y, false)
	tileOption.GeoM.Translate(center.X, center.Y)

	// откат спрайта против направления выстрела
	if p.recoilFrames > 0 && w.feel.RecoilFrames > 0 {
		kick := w.feel.RecoilKick * float64(p.recoilFrames) / float64(w.feel.RecoilFrames)
		tileOption.GeoM.Translate(-math.Cos(p.angle)*kick, -math.Sin(p.angle)*kick)
	}

	tileOption.GeoM.Translate(p.state.Cam.X, p.state.Cam.Y)
	screen.DrawImage(img, tileOption)
}

func (p *Player[ControllerAccessor]) Update(delta float64) {
	// Прицел: курсор в мировых координатах без учёта тряски.
	cursor := utils.CursorPosition()
	wx, wy := p.state.Cam.ScreenToWorld(cursor.X, cursor.Y)
	center := p.Center()
	p.angle = math.Atan2(wy-center.Y, wx-center.X)

	if p.ActionIsJustPressed(controls.ActionWeapon1) {
		p.switchWeapon(weaponPistol)
	}
	if p.ActionIsJustPressed(controls.ActionWeapon2) {
		p.switchWeapon(weaponMachineGun)
	}

	wish := Vector{
		X: boolToFloat(p.ActionIsPressed(controls.ActionMoveRight)) - boolToFloat(p.ActionIsPressed(controls.ActionMoveLeft)),
		Y: boolToFloat(p.ActionIsPressed(controls.ActionMoveDown)) - boolToFloat(p.ActionIsPressed(controls.ActionMoveUp)),
	}.Unit()
	p.Steer(wish, delta)
	before := p.Center()
	p.MoveAndSlide(delta, config.Solid)
	p.updateLegs(before, delta)
	p.followLight()

	// Таймеры и восстановление разброса.
	pressed := p.ActionIsPressed(controls.ActionShoot)
	justPressed := pressed && !p.triggerHeld
	p.triggerHeld = pressed

	if p.cooldown > 0 {
		p.cooldown--
	}
	if p.recoilFrames > 0 {
		p.recoilFrames--
	}
	if p.flashFrames > 0 {
		p.flashFrames--
	}
	if !pressed {
		p.spread = recoverSpread(*p.weapons[p.current].feel, p.spread, delta)
	}

	if canFire(*p.weapons[p.current].feel, p.cooldown, pressed, justPressed) {
		p.fire()
	}

	center = p.Center()
	p.state.Cam.FollowTarget(center.X, center.Y, config.ScreenWidth, config.ScreenHeight)
	p.state.Cam.Update()

	if check := p.Check(p.Size.X/2, p.Size.Y/2, "floor"); check != nil {
		p.TileId = gmap.GetTileInSlice(check.Objects[0].Position.X, check.Objects[0].Position.Y)
	}
}

func (p *Player[ControllerAccessor]) IsDisposed() bool {
	return false
}

func (p *Player[ControllerAccessor]) switchWeapon(id weaponID) {
	if id == p.current {
		return
	}
	p.current = id
	p.spread = p.weapons[id].feel.SpreadMin // cooldown сохраняется
}

func (p *Player[ControllerAccessor]) fire() {
	w := &p.weapons[p.current]
	f := w.feel

	center := p.Center()
	angle := shotAngle(p.angle, p.spread, rand.Float64()*2-1)
	p.scene.AddObject(newBullet(center, angle, f, p.state))

	p.state.Sound.Play(w.shot)
	p.cooldown = f.FireInterval
	p.spread = spreadAfterShot(*f, p.spread)
	p.recoilFrames = f.RecoilFrames
	p.flashFrames = f.MuzzleFlashFrames

	dir := Vector{X: math.Cos(p.angle), Y: math.Sin(p.angle)}
	p.state.Cam.Shake(-dir.X, -dir.Y, f.ShakeAmp, f.ShakeJitter, f.ShakeFrames)
	p.ApplyImpulse(Vector{X: -dir.X * f.PlayerImpulse, Y: -dir.Y * f.PlayerImpulse})

	offset := config.Visual.Lights.MuzzleOffset
	p.state.Light.Flash(center.X+dir.X*offset, center.Y+dir.Y*offset, &config.Visual.Lights.Muzzle, f.MuzzleFlashFrames)
}

// updateLegs двигает анимацию ног по смещению от точки before.
func (p *Player[ControllerAccessor]) updateLegs(before Vector, delta float64) {
	feel := config.Visual.PlayerLegs
	step := p.Center().Sub(before)
	var moving bool
	p.legsAngle, p.stride, moving = legsStep(p.legsAngle, p.stride, step, delta, feel)
	p.legsFrame = walkFrame(p.stride, feel, len(p.legs)-1, moving)
}

// followLight держит свет в центре игрока.
func (p *Player[ControllerAccessor]) followLight() {
	if p.light == nil {
		return
	}
	center := p.Center()
	p.light.X, p.light.Y = center.X, center.Y
}

func boolToFloat(b bool) float64 {
	if b {
		return 1
	}
	return 0
}
