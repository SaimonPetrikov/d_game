//go:build ignore

//kage:unit pixels

package shaders

var Time float
var Size vec2

var BandY float
var BandHeight float
var BandStrength float
var BandShift float

var ScanlineStrength float
var ScanlinePeriod float

var VignetteStrength float
var VignetteRadius float
var VignetteSoftness float

func Fragment(dstPos vec4, srcPos vec2, _ vec4) vec4 {
	p := dstPos.xy - imageDstOrigin()

	// Ползущая полоса: лёгкий сдвиг строк и подсветка.
	t := 0.0
	if BandHeight > 0 {
		t = max(1.0-abs(p.y-BandY)/(BandHeight/2.0), 0.0)
	}
	pos := srcPos
	pos.x += BandShift * t * sign(sin(Time*0.7+p.y))
	c := imageSrc0At(pos)
	rgb := c.rgb + vec3(BandStrength*t)

	// Строки развёртки.
	if ScanlineStrength > 0 {
		if mod(floor(p.y), ScanlinePeriod) == ScanlinePeriod-1.0 {
			rgb *= 1.0 - ScanlineStrength
		}
	}

	// Виньетка.
	d := length((p/Size - 0.5) * vec2(Size.x/Size.y, 1.0))
	rgb *= 1.0 - VignetteStrength*smoothstep(VignetteRadius, VignetteRadius+VignetteSoftness, d)

	return vec4(rgb, c.a)
}
