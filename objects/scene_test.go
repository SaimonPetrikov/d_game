package objects

import (
	"testing"

	"d_game/camera"
	"d_game/core/resolve_collision"
	"d_game/particles"
)

type testCtrl struct{}

// AC-5.2
func TestRequestHitStop(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		start int
		reqs  []int
		want  int
	}{
		{"3 затем 2 — остаётся 3", 0, []int{3, 2}, 3},
		{"2 затем 3 — берётся максимум", 0, []int{2, 3}, 3},
		{"одинаковые значения", 0, []int{3, 3}, 3},
		{"не суммируется", 0, []int{3, 3, 3}, 3},
		{"ноль не снижает", 4, []int{0}, 4},
		{"отрицательное не снижает", 4, []int{-5}, 4},
		{"выше текущего", 1, []int{5}, 5},
		{"нет запросов", 2, nil, 2},
		{"большое значение", 0, []int{1 << 20}, 1 << 20},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			hs := tt.start
			s := &State[testCtrl]{HitStop: &hs}
			for _, r := range tt.reqs {
				s.RequestHitStop(r)
			}
			if hs != tt.want {
				t.Errorf("*HitStop = %d, want %d", hs, tt.want)
			}
		})
	}
}

func TestRequestHitStop_NilNoPanic(t *testing.T) {
	t.Parallel()
	s := &State[testCtrl]{}
	s.RequestHitStop(3)
	if s.HitStop != nil {
		t.Error("HitStop должен остаться nil")
	}
}

func TestStateEffects(t *testing.T) {
	t.Parallel()
	cam := camera.NewCamera(0, 0)
	sp := resolve_collision.NewSpace(64, 64, 16, 16)

	t.Run("без слоя крови Stamp — nil-интерфейс", func(t *testing.T) {
		t.Parallel()
		env := (&State[testCtrl]{Cam: cam, Space: sp}).Effects()
		if env.Stamp != nil {
			t.Error("Stamp должен быть nil-интерфейсом, а не интерфейсом с nil-указателем")
		}
		if env.Cam != cam || env.Space != sp {
			t.Error("Cam и Space должны пробрасываться")
		}
	})
	t.Run("со слоем крови Stamp задан", func(t *testing.T) {
		t.Parallel()
		blood := &particles.BloodLayer{}
		env := (&State[testCtrl]{Cam: cam, Space: sp, Blood: blood}).Effects()
		if env.Stamp == nil {
			t.Fatal("Stamp должен быть задан")
		}
		if env.Stamp != particles.Stamper(blood) {
			t.Error("Stamp должен быть слоем крови")
		}
	})
}

func TestStateAddToSpace(t *testing.T) {
	t.Parallel()
	sp := resolve_collision.NewSpace(64, 64, 16, 16)
	s := &State[testCtrl]{Space: sp}
	o := resolve_collision.NewObject(1, 1, 8, 8, "x")
	s.AddToSpace(o)
	if o.Space != sp {
		t.Error("объект должен быть добавлен в Space")
	}
}
