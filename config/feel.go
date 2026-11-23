package config

import "image/color"

// Все величины «ощущения от игры». Таймеры — в кадрах (60 кадров = 1 с),
// скорости — px/с, ускорения — px/с², углы — в радианах.

type FeelConfig struct {
	Player     PlayerFeel
	Pistol     WeaponFeel
	MachineGun WeaponFeel
	Bullet     BulletFeel
	Npc        NpcFeel
	Impact     ImpactFeel
	Camera     CameraFeel
	Blood      ParticleFeel
	Sparks     ParticleFeel
	Dust       ParticleFeel
	Sound      SoundFeel
}

type PlayerFeel struct {
	MaxSpeed, Accel, Friction float64
	Hitbox                    float64 // сторона AABB, px
	MuzzleOffset              float64 // px от центра до дула
}

type WeaponFeel struct {
	Auto           bool
	FireInterval   int // кадры между выстрелами
	BulletSpeed    float64
	SpreadMin      float64
	SpreadMax      float64
	SpreadPerShot  float64
	SpreadRecovery float64 // рад/с, только при отпущенной кнопке

	RecoilKick        float64 // px
	RecoilFrames      int
	MuzzleFlashFrames int

	ShakeAmp, ShakeJitter float64
	ShakeFrames           int

	PlayerImpulse float64 // px/с
	Knockback     float64 // px/с, импульс трупу
}

type BulletFeel struct {
	MaxFrames    int
	TracerLength float64
	TracerWidth  float64
	GlowWidth    float64
	TracerColor  color.RGBA
	GlowColor    color.RGBA // premultiplied
}

type NpcFeel struct {
	WalkSpeed         float64
	CorpseFriction    float64
	CorpseAngleOffset float64
}

type ImpactFeel struct {
	HitStopKillFrames int
	NpcFlashFrames    int
	WallDamage        float64
}

type CameraFeel struct {
	FollowLerp   float64
	RoundToPixel bool
}

type ParticleFeel struct {
	CountMin, CountMax int
	Spread             float64
	SpeedMin, SpeedMax float64
	Friction           float64
	LifeMin, LifeMax   int
	Size               float64
	Colors             []color.RGBA
	FadeOut            bool
	Collide            bool
	Stamp              bool
	StampSize          float64
}

type SoundFeel struct {
	Master float64
	Voices int

	PistolShot     float64
	MachineGunShot float64
	EnemyHit       float64
	BodyFall       float64
	WallHit        float64
}

var Feel = FeelConfig{
	Player: PlayerFeel{
		MaxSpeed:     90,
		Accel:        1200,
		Friction:     1500,
		Hitbox:       12,
		MuzzleOffset: 20,
	},
	Pistol: WeaponFeel{
		Auto:              false,
		FireInterval:      8,
		BulletSpeed:       900,
		SpreadMin:         0.01,
		SpreadMax:         0.01,
		SpreadPerShot:     0,
		SpreadRecovery:    0,
		RecoilKick:        2,
		RecoilFrames:      3,
		MuzzleFlashFrames: 2,
		ShakeAmp:          2,
		ShakeJitter:       0.5,
		ShakeFrames:       6,
		PlayerImpulse:     0,
		Knockback:         200,
	},
	MachineGun: WeaponFeel{
		Auto:              true,
		FireInterval:      6,
		BulletSpeed:       900,
		SpreadMin:         0.02,
		SpreadMax:         0.18,
		SpreadPerShot:     0.02,
		SpreadRecovery:    0.5,
		RecoilKick:        1,
		RecoilFrames:      2,
		MuzzleFlashFrames: 1,
		ShakeAmp:          1.5,
		ShakeJitter:       0.5,
		ShakeFrames:       4,
		PlayerImpulse:     0,
		Knockback:         150,
	},
	Bullet: BulletFeel{
		MaxFrames:    90,
		TracerLength: 12,
		TracerWidth:  1,
		GlowWidth:    3,
		TracerColor:  color.RGBA{R: 255, G: 240, B: 180, A: 255},
		GlowColor:    color.RGBA{R: 90, G: 70, B: 30, A: 90},
	},
	Npc: NpcFeel{
		WalkSpeed:         24,
		CorpseFriction:    800,
		CorpseAngleOffset: 0,
	},
	Impact: ImpactFeel{
		HitStopKillFrames: 3,
		NpcFlashFrames:    1,
		WallDamage:        0.1,
	},
	Camera: CameraFeel{
		FollowLerp:   0.15,
		RoundToPixel: true,
	},
	Blood: ParticleFeel{
		CountMin: 8, CountMax: 14,
		Spread:   0.45,
		SpeedMin: 60, SpeedMax: 240,
		Friction: 900,
		LifeMin:  8, LifeMax: 24,
		Size: 1,
		Colors: []color.RGBA{
			{R: 120, G: 10, B: 15, A: 255},
			{R: 150, G: 15, B: 20, A: 255},
			{R: 90, G: 5, B: 10, A: 255},
		},
		Collide:   true,
		Stamp:     true,
		StampSize: 2,
	},
	Sparks: ParticleFeel{
		CountMin: 5, CountMax: 8,
		Spread:   0.8,
		SpeedMin: 90, SpeedMax: 260,
		Friction: 1200,
		LifeMin:  4, LifeMax: 9,
		Size: 1,
		Colors: []color.RGBA{
			{R: 255, G: 255, B: 255, A: 255},
			{R: 255, G: 230, B: 90, A: 255},
			{R: 255, G: 150, B: 40, A: 255},
		},
		FadeOut: true,
	},
	Dust: ParticleFeel{
		CountMin: 3, CountMax: 6,
		Spread:   1.0,
		SpeedMin: 15, SpeedMax: 45,
		Friction: 60,
		LifeMin:  14, LifeMax: 28,
		Size: 1,
		// premultiplied alpha
		Colors: []color.RGBA{
			{R: 90, G: 90, B: 90, A: 120},
			{R: 70, G: 70, B: 70, A: 90},
			{R: 110, G: 110, B: 110, A: 140},
		},
		FadeOut: true,
	},
	Sound: SoundFeel{
		Master:         0.8,
		Voices:         4,
		PistolShot:     0.7,
		MachineGunShot: 0.6,
		EnemyHit:       0.8,
		BodyFall:       0.7,
		WallHit:        0.5,
	},
}
