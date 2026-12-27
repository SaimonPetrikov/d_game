package config

import "image/color"

// Все визуальные величины. Расстояния — px, углы — радианы, длительности — кадры.

type VisualConfig struct {
	Light               LightingFeel
	Lights              LightsFeel
	Alarm               AlarmFeel
	Post                PostFeel
	PlayerLegs, NpcLegs LegsFeel
	Death               DeathFeel
}

// DeathFeel — экран смерти.
type DeathFeel struct {
	FadeFrames int   // нарастание затемнения
	DimAlpha   uint8 // итоговая непрозрачность
	DimColor   color.RGBA
	TextDelay  int    // кадры до надписи
	Text       string // только Latin-1: отладочный шрифт
	TextColor  color.RGBA
	TextScale  float64 // масштаб глифов 6×16
}

type LightingFeel struct {
	Ambient      color.RGBA // цвет темноты
	Glow         float64    // доля аддитивного свечения
	TextureSize  int        // сторона текстуры спрайта света
	ConeSoftness float64    // доля полуугла под мягкий край конуса
}

// LightFeel — параметры источника света. HalfAngle используется только конусами.
type LightFeel struct {
	Color     color.RGBA
	Radius    float64
	Intensity float64
	HalfAngle float64
}

// FlickerFeel — мерцание неона: ровный гул и редкие провалы.
type FlickerFeel struct {
	HumDepth     float64
	HumPeriod    int
	DropPerMille int
	DropFrames   int
	DropLevel    float64
}

type LightsFeel struct {
	LampHall, LampOffice, LampCorridor, LampVault LightFeel
	NeonPink, NeonCyan                            LightFeel
	Neon                                          FlickerFeel
	Window, Flashlight                            LightFeel

	Muzzle       LightFeel // длительность = WeaponFeel.MuzzleFlashFrames
	MuzzleOffset float64   // px от центра игрока
	Hit          LightFeel // длительность = ImpactFeel.NpcFlashFrames
	Spark        LightFeel
	SparkFrames  int
	SparkBackoff float64 // сдвиг от стены по нормали

	Player LightFeel // слабый свет вокруг игрока
}

type AlarmFeel struct {
	PulsePeriod int
	PulseDepth  float64
	PulseColor  color.RGBA

	BeaconCone, BeaconCore LightFeel
	BeaconSpeed            float64 // рад/с

	StrobeRed, StrobeBlue           LightFeel
	StrobePeriod, StrobeFlashFrames int
}

type PostFeel struct {
	Enabled bool

	VignetteStrength, VignetteRadius, VignetteSoftness float64

	ScanlineStrength float64
	ScanlinePeriod   int

	BandSpeed    float64 // px/кадр
	BandHeight   float64
	BandStrength float64
	BandShift    float64
}

type LegsFeel struct {
	FrameSize     int     // сторона кадра ленты
	FrameDistance float64 // путь на один кадр шага
	MinSpeed      float64 // px/с, ниже — покой
	TurnRate      float64 // рад/с, 0 — мгновенно
}

var Visual = VisualConfig{
	Light: LightingFeel{
		Ambient:      Pal.Ambient,
		Glow:         0.16,
		TextureSize:  128,
		ConeSoftness: 0.35,
	},
	Lights: LightsFeel{
		LampHall:     LightFeel{Color: Pal.LampHall, Radius: 96, Intensity: 0.9},
		LampOffice:   LightFeel{Color: Pal.LampOffice, Radius: 64, Intensity: 0.9},
		LampCorridor: LightFeel{Color: Pal.LampCorridor, Radius: 72, Intensity: 0.8},
		LampVault:    LightFeel{Color: Pal.LampVault, Radius: 72, Intensity: 0.9},
		NeonPink:     LightFeel{Color: Pal.NeonPink, Radius: 56, Intensity: 0.8},
		NeonCyan:     LightFeel{Color: Pal.NeonCyan, Radius: 48, Intensity: 0.8},
		Neon: FlickerFeel{
			HumDepth:     0.08,
			HumPeriod:    47,
			DropPerMille: 40,
			DropFrames:   3,
			DropLevel:    0.25,
		},
		Window:       LightFeel{Color: Pal.Street, Radius: 88, Intensity: 0.6, HalfAngle: 0.45},
		Flashlight:   LightFeel{Color: Pal.Flashlight, Radius: 80, Intensity: 0.85, HalfAngle: 0.32},
		Muzzle:       LightFeel{Color: Pal.Flashlight, Radius: 56, Intensity: 1.0},
		MuzzleOffset: 4,
		Hit:          LightFeel{Color: Pal.White, Radius: 24, Intensity: 1.0},
		Spark:        LightFeel{Color: Pal.Street, Radius: 20, Intensity: 0.7},
		SparkFrames:  2,
		SparkBackoff: 2,
		Player:       LightFeel{Color: Pal.LampCorridor, Radius: 40, Intensity: 0.3},
	},
	Alarm: AlarmFeel{
		PulsePeriod:       60,
		PulseDepth:        0.3,
		PulseColor:        Pal.Alarm,
		BeaconCone:        LightFeel{Color: Pal.Alarm, Radius: 96, Intensity: 0.9, HalfAngle: 0.28},
		BeaconCore:        LightFeel{Color: Pal.Alarm, Radius: 14, Intensity: 0.9},
		BeaconSpeed:       4.2,
		StrobeRed:         LightFeel{Color: Pal.Alarm, Radius: 96, Intensity: 0.9, HalfAngle: 0.5},
		StrobeBlue:        LightFeel{Color: Pal.PoliceBlue, Radius: 96, Intensity: 1.0, HalfAngle: 0.5},
		StrobePeriod:      36,
		StrobeFlashFrames: 4,
	},
	Post: PostFeel{
		Enabled:          true,
		VignetteStrength: 0.45,
		VignetteRadius:   0.45,
		VignetteSoftness: 0.5,
		ScanlineStrength: 0.10,
		ScanlinePeriod:   2,
		BandSpeed:        0.6,
		BandHeight:       12,
		BandStrength:     0.05,
		BandShift:        1,
	},
	PlayerLegs: LegsFeel{FrameSize: 16, FrameDistance: 5, MinSpeed: 6, TurnRate: 18},
	NpcLegs:    LegsFeel{FrameSize: 16, FrameDistance: 3, MinSpeed: 4, TurnRate: 12},
	Death: DeathFeel{
		FadeFrames: 30,
		DimAlpha:   160,
		DimColor:   Pal.Outline,
		TextDelay:  20,
		Text:       "PRESS R TO RESTART",
		TextColor:  Pal.NeonPink,
		TextScale:  2,
	},
}
