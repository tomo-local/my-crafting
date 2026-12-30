package fizzbuzz

import (
	"slices"
	"testing"
)

func TestFizzBuzz(t *testing.T) {
	t.Run("converts 1 to 15", func(t *testing.T) {
		want := []string{"1", "2", "Fizz", "4", "Buzz", "Fizz", "7", "8", "Fizz", "Buzz", "11", "Fizz", "13", "14", "FizzBuzz"}
		if got := FizzBuzz(15); !slices.Equal(got, want) {
			t.Errorf("FizzBuzz(15)\n got: %v\nwant: %v", got, want)
		}
	})
	t.Run("returns empty for zero or less", func(t *testing.T) {
		for _, n := range []int{0, -3} {
			if got := FizzBuzz(n); len(got) != 0 {
				t.Errorf("FizzBuzz(%d) = %v, want 空", n, got)
			}
		}
	})
}

func TestCollatzSteps(t *testing.T) {
	tests := []struct {
		name    string
		n, want int
	}{
		{"needs no steps for one", 1, 0},
		{"counts steps for six", 6, 8},
		{"counts steps for a long sequence", 27, 111},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := CollatzSteps(tt.n)
			if err != nil || got != tt.want {
				t.Errorf("CollatzSteps(%d) = %d, %v, want %d, nil", tt.n, got, err, tt.want)
			}
		})
	}
	t.Run("returns error below one", func(t *testing.T) {
		for _, n := range []int{0, -1} {
			if _, err := CollatzSteps(n); err == nil {
				t.Errorf("CollatzSteps(%d) がエラーを返さない", n)
			}
		}
	})
}
