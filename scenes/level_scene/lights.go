package level_scene

import (
	"image"
	"math"

	"d_game/config"
	"d_game/lighting"
)

// Комнаты first_map в мировых px. Прямоугольники включают свои стены.
var (
	roomOffice = image.Rect(160, 112, 256, 224)
	roomVault  = image.Rect(240, 112, 352, 224)
	roomHall   = image.Rect(0, 0, 176, 320)
	roomNorth  = image.Rect(160, 0, 480, 128)
	roomEast   = image.Rect(336, 96, 480, 240)
	roomSouth  = image.Rect(0, 208, 480, 320)
)

// firstMapRooms — комнаты в порядке приоритета: сначала внутренние, потом коридоры.
func firstMapRooms() []image.Rectangle {
	return []image.Rectangle{roomOffice, roomVault, roomHall, roomNorth, roomEast, roomSouth}
}

// firstMapLights — постоянные источники света first_map.
func firstMapLights() []lighting.Light {
	feel := &config.Visual.Lights

	lamp := func(x, y float64, room image.Rectangle, f *config.LightFeel) lighting.Light {
		return lighting.Light{Kind: lighting.KindLamp, X: x, Y: y, Room: room, Feel: f}
	}
	neon := func(x, y float64, phase int, room image.Rectangle, f *config.LightFeel) lighting.Light {
		return lighting.Light{Kind: lighting.KindNeon, X: x, Y: y, Phase: phase, Room: room, Feel: f}
	}
	window := func(x, y, angle float64, phase int, room image.Rectangle) lighting.Light {
		return lighting.Light{Kind: lighting.KindWindow, X: x, Y: y, Angle: angle, Phase: phase, Room: room, Feel: &feel.Window}
	}
	beacon := func(x, y, phase float64, room image.Rectangle) lighting.Light {
		return lighting.Light{Kind: lighting.KindBeacon, X: x, Y: y, Angle: phase, Room: room}
	}

	return []lighting.Light{
		lamp(80, 64, roomHall, &feel.LampHall),
		lamp(80, 216, roomHall, &feel.LampHall),
		neon(20, 140, 0, roomHall, &feel.NeonPink),
		lamp(216, 72, roomNorth, &feel.LampCorridor),
		lamp(424, 56, roomNorth, &feel.LampCorridor),
		neon(312, 20, 17, roomNorth, &feel.NeonCyan),
		lamp(408, 168, roomEast, &feel.LampCorridor),
		lamp(264, 264, roomSouth, &feel.LampCorridor),
		lamp(424, 264, roomSouth, &feel.LampCorridor),
		lamp(208, 168, roomOffice, &feel.LampOffice),
		lamp(296, 168, roomVault, &feel.LampVault),
		window(88, 312, -math.Pi/2, 0, roomSouth),
		window(248, 312, -math.Pi/2, 9, roomSouth),
		window(408, 312, -math.Pi/2, 18, roomSouth),
		window(472, 56, math.Pi, 27, roomNorth),
		window(472, 184, math.Pi, 5, roomEast),
		beacon(88, 152, 0, roomHall),
		beacon(344, 64, 1.2, roomNorth),
		beacon(168, 280, 2.4, roomSouth),
		beacon(312, 184, 3.6, roomVault),
	}
}
