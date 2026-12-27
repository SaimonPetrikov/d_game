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
	"github.com/hajimehoshi/ebiten/v2/colorm"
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

	dead        bool
	hurtFrames  int // белый силуэт после попадания
	corpseAngle float64
	landed      bool
	spriteDead  *ebiten.Image

	legs              []*ebiten.Image
	legsAngle, stride float64
	legsFrame         int

	light *lighting.Light // свет вокруг игрока; nil, если света нет
}

func newPlayer[ControllerAccessor any](handler *input.Handler, state *State[ControllerAccessor]) *Player[ControllerAccessor] {
	p := &Player[ControllerAccessor]{
		health: max(1, config.Feel.Player.Hits),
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
	// Без Shape пуле охранника не во что попадать.
	p.SetShape(resolve_collision.NewRectangle(20, 20, config.Feel.Player.Hitbox, config.Feel.Player.Hitbox))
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
	p.spriteDead = utils.LoadImage("assets/player/player_dead.png")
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
	center := p.Center()
	if p.dead && p.hurtFrames <= 0 {
		// труп: 20x20, вращение вокруг центра
		var geom ebiten.GeoM
		geom.Translate(-10, -10)
		geom.Rotate(p.corpseAngle)
		geom.Translate(center.X+p.state.Cam.X, center.Y+p.state.Cam.Y)
		screen.DrawImage(p.spriteDead, &ebiten.DrawImageOptions{GeoM: geom})
		return
	}

	w := &p.weapons[p.current]

	img := w.sprites[0]
	if p.flashFrames > 0 {
		img = w.sprites[1]
	}

	var geom ebiten.GeoM
	// ось вращения спрайта 30x16 — в (8, 8)
	geom.Translate(-8, -8)
	geom.Rotate(p.angle)

	// ноги под корпусом, без отдачи
	if !p.dead {
		drawLegs(screen, p.legs, p.legsFrame, p.legsAngle, center, p.state.Cam.X, p.state.Cam.Y, false)
	}
	geom.Translate(center.X, center.Y)

	// откат спрайта против направления выстрела
	if p.recoilFrames > 0 && w.feel.RecoilFrames > 0 {
		kick := w.feel.RecoilKick * float64(p.recoilFrames) / float64(w.feel.RecoilFrames)
		geom.Translate(-math.Cos(p.angle)*kick, -math.Sin(p.angle)*kick)
	}

	geom.Translate(p.state.Cam.X, p.state.Cam.Y)
	if p.hurtFrames > 0 {
		colorm.DrawImage(screen, img, whiteSilhouette, &colorm.DrawImageOptions{GeoM: geom})
		return
	}
	screen.DrawImage(img, &ebiten.DrawImageOptions{GeoM: geom})
}

// TakeHit принимает попадание пули с направлением dir. Возвращает true, если игрок убит этим попаданием.
// На мёртвом игроке — no-op.
func (p *Player[ControllerAccessor]) TakeHit(dir Vector, knockback float64) (killed bool) {
	if p.dead {
		return false
	}
	p.health--
	p.hurtFrames = config.Feel.Impact.PlayerFlashFrames
	if p.health > 0 {
		return false
	}

	p.dead = true
	p.Speed = Vector{}
	p.ApplyImpulse(Vector{X: dir.X * knockback, Y: dir.Y * knockback})
	p.corpseAngle = math.Atan2(dir.Y, dir.X) + config.Feel.Player.CorpseAngleOffset
	return true
}

// updateDead — физика трупа: ввод, прицел и оружие не читаются.
func (p *Player[ControllerAccessor]) updateDead(delta float64) {
	p.Body.Friction = config.Feel.Npc.CorpseFriction
	p.ApplyFriction(delta)
	p.MoveAndSlide(delta, config.Solid)
	if !p.landed && p.Speed.X == 0 && p.Speed.Y == 0 {
		p.landed = true
		p.state.Sound.Play(sound.BodyFall)
	}
	p.followLight()
	p.followCamera()
}

// followCamera ведёт камеру за центром игрока.
func (p *Player[ControllerAccessor]) followCamera() {
	center := p.Center()
	p.state.Cam.FollowTarget(center.X, center.Y, config.ScreenWidth, config.ScreenHeight)
	p.state.Cam.Update()
}

func (p *Player[ControllerAccessor]) Update(delta float64) {
	if p.hurtFrames > 0 {
		p.hurtFrames--
	}
	if p.dead {
		p.updateDead(delta)
		return
	}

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

	p.followCamera()

	if check := p.Check(p.Size.X/2, p.Size.Y/2, "floor"); check != nil {
		p.TileId = gmap.GetTileInSlice(check.Objects[0].Position.X, check.Objects[0].Position.Y)
	}
}

// IsDead — игрок убит.
func (p *Player[ControllerAccessor]) IsDead() bool {
	return p.dead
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
	p.scene.AddObject(newBullet(center, angle, f, nil, p.state))
	p.state.Noise(center, config.Feel.Npc.HearRadius, nil)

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
