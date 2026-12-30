package calc

import (
	"strings"
	"testing"
)

func TestCalc(t *testing.T) {
	tests := []struct {
		name string
		a    float64
		op   string
		b    float64
		want float64
	}{
		{"adds", 1, "+", 2, 3},
		{"subtracts", 1, "-", 2, -1},
		{"multiplies", 3, "*", 4, 12},
		{"divides", 10, "/", 4, 2.5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Calc(tt.a, tt.op, tt.b)
			if err != nil {
				t.Fatalf("思わぬエラー: %v", err)
			}
			if got != tt.want {
				t.Errorf("Calc(%v %s %v) = %v, want %v", tt.a, tt.op, tt.b, got, tt.want)
			}
		})
	}

	t.Run("returns zero and error on division by zero", func(t *testing.T) {
		got, err := Calc(1, "/", 0)
		if err == nil || got != 0 {
			t.Errorf("Calc(1 / 0) = %v, %v, want 0 とエラー", got, err)
		}
	})
	t.Run("returns error naming the unknown operator", func(t *testing.T) {
		got, err := Calc(1, "%", 2)
		if err == nil || got != 0 {
			t.Fatalf("Calc(1 %% 2) = %v, %v, want 0 とエラー", got, err)
		}
		if !strings.Contains(err.Error(), "%") || strings.Contains(err.Error(), "%!") {
			t.Errorf("エラー文に op が正しく入っていない: %q", err)
		}
	})
}

func TestCalcAll(t *testing.T) {
	t.Run("applies steps in order", func(t *testing.T) {
		got, err := CalcAll(10, []Step{{"+", 5}, {"*", 2}})
		if err != nil || got != 30 {
			t.Errorf("CalcAll() = %v, %v, want 30, nil", got, err)
		}
	})
	t.Run("returns start when there are no steps", func(t *testing.T) {
		got, err := CalcAll(7, nil)
		if err != nil || got != 7 {
			t.Errorf("CalcAll() = %v, %v, want 7, nil", got, err)
		}
	})
	t.Run("stops at the first failing step", func(t *testing.T) {
		got, err := CalcAll(10, []Step{{"+", 5}, {"/", 0}, {"?", 2}})
		if err == nil || got != 0 {
			t.Fatalf("CalcAll() = %v, %v, want 0 とエラー", got, err)
		}
		if !strings.Contains(err.Error(), "step 2") {
			t.Errorf("エラー文に %q がない: %q", "step 2", err)
		}
	})
}
