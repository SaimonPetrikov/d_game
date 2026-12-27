package config

import (
	"image/color"
	"math"
)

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

	NpcPistol WeaponFeel // пистолет охранника
	NpcBullet BulletFeel // трассер охранника
}

type PlayerFeel struct {
	MaxSpeed, Accel, Friction float64
	Hitbox                    float64 // сторона AABB, px
	MuzzleOffset              float64 // px от центра до дула

	Hits              int     // попаданий до смерти; <= 0 — одно
	CorpseAngleOffset float64 // поправка угла спрайта трупа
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

	RunSpeed        float64 // бой и проверка точки, px/с
	TurnRate        float64 // поворот взгляда, рад/с; 0 — мгновенно
	ReactionFrames  int     // от «увидел» до права на выстрел
	VisionHalfAngle float64 // полуугол конуса обзора
	VisionRange     float64 // дальность обзора, px
	NearRadius      float64 // круг «вплотную», px
	HearRadius      float64 // слышимость выстрела сквозь стены, px
	AimTolerance    float64 // допуск ствола до цели, рад
	StopDistance    float64 // ближе в бою не подходит, px
	ArriveRadius    float64 // узел пути пройден, px
	LookFrames      int     // длительность осмотра
	LookSwing       float64 // размах осмотра, рад
	MuzzleOffset    float64 // px от центра до дула
}

type ImpactFeel struct {
	HitStopKillFrames int
	NpcFlashFrames    int
	WallDamage        float64

	HitStopDeathFrames int // замирание при смерти игрока
	PlayerFlashFrames  int // белый силуэт и вспышка при попадании в игрока

	PlayerHitShakeAmp, PlayerHitShakeJitter float64
	PlayerHitShakeFrames                    int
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

		Hits:              1,
		CorpseAngleOffset: 0,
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
		TracerColor:  Pal.Flashlight,
		GlowColor:    Premul(Pal.Street, 90),
	},
	Npc: NpcFeel{
		WalkSpeed:         24,
		CorpseFriction:    800,
		CorpseAngleOffset: 0,

		RunSpeed:        70,
		TurnRate:        12,
		ReactionFrames:  12,
		VisionHalfAngle: math.Pi / 3,
		VisionRange:     160,
		NearRadius:      24,
		HearRadius:      192,
		AimTolerance:    0.15,
		StopDistance:    32,
		ArriveRadius:    3,
		LookFrames:      90,
		LookSwing:       0.9,
		MuzzleOffset:    20,
	},
	Impact: ImpactFeel{
		HitStopKillFrames: 3,
		NpcFlashFrames:    1,
		WallDamage:        0.1,

		HitStopDeathFrames:   10,
		PlayerFlashFrames:    1,
		PlayerHitShakeAmp:    4,
		PlayerHitShakeJitter: 1,
		PlayerHitShakeFrames: 10,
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
		Size:      1,
		Colors:    colorList(Pal.BloodDark, Pal.BloodDark, Pal.Blood),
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
		Size:    1,
		Colors:  colorList(Pal.White, Pal.Flashlight, Pal.Street),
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
		Colors:  colorList(Premul(Pal.WallEdge, 120), Premul(Pal.WallEdge, 90), Premul(Pal.WallTop, 110)),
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
	NpcPistol: WeaponFeel{
		Auto:              false,
		FireInterval:      30,
		BulletSpeed:       520,
		SpreadMin:         0.06,
		SpreadMax:         0.06,
		SpreadPerShot:     0,
		SpreadRecovery:    0,
		RecoilKick:        2,
		RecoilFrames:      3,
		MuzzleFlashFrames: 2,
		ShakeAmp:          0,
		ShakeJitter:       0,
		ShakeFrames:       0,
		PlayerImpulse:     0,
		Knockback:         200,
	},
	NpcBullet: BulletFeel{
		MaxFrames:    90,
		TracerLength: 18,
		TracerWidth:  1,
		GlowWidth:    3,
		TracerColor:  Pal.NeonCyan,
		GlowColor:    Premul(Pal.NeonCyan, 80),
	},
}
