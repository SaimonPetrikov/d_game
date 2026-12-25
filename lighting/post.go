package lighting

import (
	_ "embed"
	"log"
	"math"

	"d_game/config"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed shaders/post.go
var postShaderSrc []byte

// Шейдер компилируется один раз на процесс (вызывается из игрового цикла).
var (
	postShaderCache    *ebiten.Shader
	postShaderCompiled bool
)

func postShader() *ebiten.Shader {
	if !postShaderCompiled {
		postShaderCompiled = true
		shader, err := ebiten.NewShader(postShaderSrc)
		if err != nil {
			log.Printf("lighting: post shader compile failed: %v", err)
		}
		postShaderCache = shader
	}
	return postShaderCache
}

// DrawPost выводит src на dst через пост-эффект (виньетка, VHS-полосы).
// Если эффект выключен или шейдер не собрался — простой вывод.
func DrawPost(dst, src *ebiten.Image, frame int) {
	f := config.Visual.Post
	var shader *ebiten.Shader
	if f.Enabled {
		shader = postShader()
	}
	if shader == nil {
		dst.DrawImage(src, nil)
		return
	}
	b := src.Bounds()
	op := &ebiten.DrawRectShaderOptions{}
	op.Images[0] = src
	op.Uniforms = postUniforms(f, frame, b.Dx(), b.Dy())
	dst.DrawRectShader(b.Dx(), b.Dy(), shader, op)
}

// postUniforms считает uniform-ы пост-шейдера для кадра frame и экрана w×h.
func postUniforms(f config.PostFeel, frame, w, h int) map[string]any {
	var bandY float64
	if travel := float64(h) + f.BandHeight; travel > 0 {
		bandY = math.Mod(float64(frame)*f.BandSpeed, travel) - f.BandHeight/2
	}
	scanline := f.ScanlineStrength
	if f.ScanlinePeriod <= 1 {
		scanline = 0
	}
	return map[string]any{
		"Time":             float32(frame),
		"Size":             []float32{float32(w), float32(h)},
		"BandY":            float32(bandY),
		"BandHeight":       float32(f.BandHeight),
		"BandStrength":     float32(f.BandStrength),
		"BandShift":        float32(f.BandShift),
		"ScanlineStrength": float32(scanline),
		"ScanlinePeriod":   float32(f.ScanlinePeriod),
		"VignetteStrength": float32(f.VignetteStrength),
		"VignetteRadius":   float32(f.VignetteRadius),
		"VignetteSoftness": float32(f.VignetteSoftness),
	}
}
