package maps

import (
	"d_game/core/resolve_collision"
	"d_game/core/utils"
	_ "embed"
	"log"
	"math/rand"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
)

var (
	//go:embed shaders/wall_damaged.go
	wall_damaged_go []byte
)

const wallMaskCount = 3

// Шейдер стены и маски повреждений кешируются на уровне пакета:
// компиляция и чтение файлов один раз на процесс (вызывается из игрового цикла).
var (
	wallShaderCache    *ebiten.Shader
	wallShaderCompiled bool
	wallMaskCache      [wallMaskCount + 1]*ebiten.Image
)

func wallShader() *ebiten.Shader {
	if !wallShaderCompiled {
		wallShaderCompiled = true
		shader, err := ebiten.NewShader(wall_damaged_go)
		if err != nil {
			log.Printf("maps: wall shader compile failed: %v", err)
		}
		wallShaderCache = shader
	}
	return wallShaderCache
}

func wallMask(n int) *ebiten.Image {
	if wallMaskCache[n] == nil {
		wallMaskCache[n] = utils.LoadImage("assets/masks/wall/" + strconv.Itoa(n) + ".png")
	}
	return wallMaskCache[n]
}

type Wall struct {
	rootTile *RootTileMap
	Object   *resolve_collision.Object
}

func NewWall(rootTile *RootTileMap) *Wall {
	x, y, w, h := rootTile.GetPosAndSize()
	object := resolve_collision.NewObject(x, y, w, h, "solid")
	object.SetShape(resolve_collision.NewRectangle(x, y, w, h))
	object.SetSprite(1.0, rootTile.Image)
	object.SetAction(func(hp float64, damage float64) (float32, float64) {
		hp -= damage
		if hp <= 0 {
			return float32(0), float64(0)
		}

		return float32(hp / 1), hp
	})
	object.SetShader(wallShader(), wallMask(1+rand.Intn(wallMaskCount)), map[string]any{"HP": 1.0})
	return &Wall{rootTile: rootTile, Object: object}
}

func (wall *Wall) Draw(screen *ebiten.Image, x, y float64) {
	if wall.Object.Sprite.Shader == nil {
		var options ebiten.DrawImageOptions
		options.GeoM.Translate(wall.rootTile.PosX, wall.rootTile.PosY)
		options.GeoM.Translate(x, y)
		screen.DrawImage(wall.rootTile.Image, &options)
		return
	}

	var options ebiten.DrawRectShaderOptions
	options.GeoM.Translate(wall.rootTile.PosX, wall.rootTile.PosY)
	options.GeoM.Translate(x, y)
	options.Images[0] = wall.rootTile.Image              // Src0
	options.Images[1] = wall.Object.Sprite.ShaderTexture // Src1
	options.Uniforms = wall.Object.Sprite.ShaderParams
	b := wall.rootTile.Image.Bounds()
	screen.DrawRectShader(b.Dx(), b.Dy(), wall.Object.Sprite.Shader, &options)
}
func (wall *Wall) SetPos(x, y float64) {
	wall.rootTile.PosX += x
	wall.rootTile.PosY += y
}

func (wall *Wall) GetObject() *resolve_collision.Object {
	return wall.Object
}

func (wall *Wall) AddLink(from, to TileMapI) {
}

func (wall *Wall) GetTile() *RootTileMap {
	return wall.rootTile
}

func (wall *Wall) GetCost() int {
	return wall.rootTile.Cost
}

func (wall *Wall) getImageOptions() *ebiten.DrawImageOptions {
	return wall.rootTile.getImageOptions()
}

func (wall *Wall) GetPosAndSize() (float64, float64, float64, float64) {
	return wall.rootTile.GetPosAndSize()
}

func (tile *Wall) GetPosX() float64 {
	return tile.rootTile.PosX
}

func (tile *Wall) GetPosY() float64 {
	return tile.rootTile.PosY
}

func (wall *Wall) IsResolveCollision() bool {
	return true
}

func (wall *Wall) IsDisposed() bool {
	return false
}
