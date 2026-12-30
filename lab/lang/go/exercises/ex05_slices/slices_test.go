package slices

import (
	"reflect"
	"testing"
)

func TestRemoveAt(t *testing.T) {
	tests := []struct {
		name string
		i    int
		want []int
	}{
		{"removes the first element", 0, []int{2, 3, 4}},
		{"removes a middle element", 1, []int{1, 3, 4}},
		{"removes the last element", 3, []int{1, 2, 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nums := []int{1, 2, 3, 4}
			got, err := RemoveAt(nums, tt.i)
			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("RemoveAt(%d) = %v, %v, want %v, nil", tt.i, got, err, tt.want)
			}
			if !reflect.DeepEqual(nums, []int{1, 2, 3, 4}) {
				t.Errorf("元のスライスが変わった: %v", nums)
			}
		})
	}
	t.Run("does not share memory with the original", func(t *testing.T) {
		nums := []int{1, 2, 3, 4}
		got, _ := RemoveAt(nums, 3)
		if len(got) != 3 {
			t.Fatalf("len = %d, want 3", len(got))
		}
		got[0] = 99
		if nums[0] != 1 {
			t.Errorf("結果に代入したら元も変わった: %v", nums)
		}
	})
	t.Run("returns error when out of range", func(t *testing.T) {
		for _, i := range []int{-1, 4} {
			if got, err := RemoveAt([]int{1, 2, 3, 4}, i); err == nil || got != nil {
				t.Errorf("RemoveAt(%d) = %v, %v, want nil とエラー", i, got, err)
			}
		}
	})
}

func TestChunk(t *testing.T) {
	tests := []struct {
		name string
		nums []int
		size int
		want [][]int
	}{
		{"splits evenly", []int{1, 2, 3, 4}, 2, [][]int{{1, 2}, {3, 4}}},
		{"puts the remainder in the last chunk", []int{1, 2, 3, 4, 5}, 2, [][]int{{1, 2}, {3, 4}, {5}}},
		{"makes one chunk when size exceeds length", []int{1, 2}, 5, [][]int{{1, 2}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Chunk(tt.nums, tt.size)
			if err != nil || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Chunk() = %v, %v, want %v, nil", got, err, tt.want)
			}
		})
	}
	t.Run("returns empty for empty input", func(t *testing.T) {
		if got, err := Chunk(nil, 2); err != nil || len(got) != 0 {
			t.Errorf("Chunk(nil, 2) = %v, %v, want 空, nil", got, err)
		}
	})
	t.Run("returns error when size is not positive", func(t *testing.T) {
		for _, size := range []int{0, -1} {
			if _, err := Chunk([]int{1}, size); err == nil {
				t.Errorf("size = %d でエラーを返さない", size)
			}
		}
	})
	t.Run("returns independent chunks", func(t *testing.T) {
		nums := []int{1, 2, 3, 4}
		got, _ := Chunk(nums, 2)
		if len(got) != 2 || len(got[0]) != 2 {
			t.Fatalf("Chunk() = %v, want [[1 2] [3 4]]", got)
		}
		_ = append(got[0], 99)
		got[0][0] = 77
		if !reflect.DeepEqual(nums, []int{1, 2, 3, 4}) || got[1][0] != 3 {
			t.Errorf("1組目を変えたら他も変わった: nums=%v, 2組目=%v", nums, got[1])
		}
	})
}
