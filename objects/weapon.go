package objects

import (
	"d_game/config"
	"d_game/sound"

	"github.com/hajimehoshi/ebiten/v2"
)

type weaponID int

const (
	weaponPistol weaponID = iota
	weaponMachineGun
	weaponCount
)

type weapon struct {
	feel    *config.WeaponFeel
	sprites [2]*ebiten.Image // 0 — покой, 1 — кадр выстрела (вспышка в спрайте)
	shot    sound.ID
}

// canFire: выстрел возможен только при cooldown == 0.
// Автомат стреляет при зажатой кнопке, полуавтомат — по фронту нажатия.
func canFire(f config.WeaponFeel, cooldown int, pressed, justPressed bool) bool {
	if cooldown > 0 {
		return false
	}
	if f.Auto {
		return pressed
	}
	return pressed && justPressed
}

// spreadAfterShot увеличивает разброс после выстрела, не выше SpreadMax.
func spreadAfterShot(f config.WeaponFeel, spread float64) float64 {
	return min(spread+f.SpreadPerShot, f.SpreadMax)
}

// recoverSpread уменьшает разброс за кадр, не ниже SpreadMin.
func recoverSpread(f config.WeaponFeel, spread, delta float64) float64 {
	return max(spread-f.SpreadRecovery*delta, f.SpreadMin)
}

// shotAngle — угол выстрела; r равномерно в [-1, 1].
func shotAngle(aim, spread, r float64) float64 {
	return aim + r*spread
}
