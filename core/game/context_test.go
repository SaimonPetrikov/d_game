package game

import "testing"

func TestConsumeHitStopFrame(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		start     int
		wantSeq   []bool
		wantFinal int
	}{
		{"3 → true, true, true, false", 3, []bool{true, true, true, false}, 0},
		{"0 → false, без ухода в минус", 0, []bool{false, false}, 0},
		{"1 → true, false", 1, []bool{true, false}, 0},
		{"отрицательное значение не потребляется", -2, []bool{false}, -2},
		{"большое значение", 1000, []bool{true}, 999},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			ctx := NewContext()
			ctx.HitStopFrames = tt.start
			for i, want := range tt.wantSeq {
				if got := ctx.ConsumeHitStopFrame(); got != want {
					t.Errorf("вызов %d: got %v, want %v", i, got, want)
				}
			}
			if ctx.HitStopFrames != tt.wantFinal {
				t.Errorf("HitStopFrames = %d, want %d", ctx.HitStopFrames, tt.wantFinal)
			}
		})
	}
}

func TestNewContext(t *testing.T) {
	t.Parallel()
	ctx := NewContext()
	if ctx == nil {
		t.Fatal("NewContext вернул nil")
	}
	if ctx.CurrentScene() != nil {
		t.Error("до ChangeScene сцены нет")
	}
	if ctx.HitStopFrames != 0 {
		t.Error("HitStopFrames по умолчанию 0")
	}
}
