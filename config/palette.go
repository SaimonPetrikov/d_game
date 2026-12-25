package config

import "image/color"

// Palette — палитра «Неоновая ночь». Порядок и имена полей совпадают с assets/palette/neon_night.gpl.
type Palette struct {
	Ambient, Outline, White, FloorA, FloorB, CarpetA, CarpetB, VaultFloorA, VaultFloorB,
	WallTop, WallEdge, Glass, DeskA, DeskB, Plant, Door, NeonPink, NeonCyan,
	LampHall, LampOffice, LampCorridor, LampVault, Street, Flashlight,
	Player, Guard, Skin, Blood, BloodDark, Alarm, PoliceBlue color.RGBA
}

var Pal = Palette{
	Ambient:      rgb(0x1e1038),
	Outline:      rgb(0x140a24),
	White:        rgb(0xffffff),
	FloorA:       rgb(0x6a5a9a),
	FloorB:       rgb(0x5f5090),
	CarpetA:      rgb(0x8a3a8a),
	CarpetB:      rgb(0x9a4898),
	VaultFloorA:  rgb(0x4a6080),
	VaultFloorB:  rgb(0x56708f),
	WallTop:      rgb(0xa08ad0),
	WallEdge:     rgb(0x5a4890),
	Glass:        rgb(0x2a3a80),
	DeskA:        rgb(0x8a4a70),
	DeskB:        rgb(0xb06a98),
	Plant:        rgb(0x40c090),
	Door:         rgb(0xc0c8e0),
	NeonPink:     rgb(0xff3fa4),
	NeonCyan:     rgb(0x3ff0ff),
	LampHall:     rgb(0x6fe0ff),
	LampOffice:   rgb(0xff70d8),
	LampCorridor: rgb(0xb890ff),
	LampVault:    rgb(0x80b0ff),
	Street:       rgb(0xff9a40),
	Flashlight:   rgb(0xfff0d0),
	Player:       rgb(0xff4fd8),
	Guard:        rgb(0x3f6dff),
	Skin:         rgb(0xf0c090),
	Blood:        rgb(0xc0102e),
	BloodDark:    rgb(0x600818),
	Alarm:        rgb(0xff1a26),
	PoliceBlue:   rgb(0x2a5cff),
}

// Premul возвращает полупрозрачный (premultiplied) вариант цвета c с альфой a.
func Premul(c color.RGBA, a uint8) color.RGBA {
	mul := func(v uint8) uint8 { return uint8(uint16(v) * uint16(a) / 255) }
	return color.RGBA{R: mul(c.R), G: mul(c.G), B: mul(c.B), A: a}
}

// rgb — непрозрачный цвет из 0xRRGGBB.
func rgb(hex uint32) color.RGBA {
	return color.RGBA{R: uint8(hex >> 16), G: uint8(hex >> 8), B: uint8(hex), A: 255}
}

// colorList — набор цветов для эффектов.
func colorList(c ...color.RGBA) []color.RGBA {
	return c
}
