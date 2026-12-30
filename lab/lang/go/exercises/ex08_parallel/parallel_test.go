package parallel

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestMap(t *testing.T) {
	t.Run("keeps the original order", func(t *testing.T) {
		const n = 1000
		nums, want := make([]int, n), make([]int, n)
		for i := range nums {
			nums[i], want[i] = i, i*2
		}
		if got := Map(nums, func(v int) int { return v * 2 }); !slices.Equal(got, want) {
			t.Errorf("結果が違う(個数 = %d, want %d)。順番と抜けを確かめる", len(got), n)
		}
	})
	t.Run("returns empty for empty input", func(t *testing.T) {
		if got := Map(nil, func(v int) int { return v }); len(got) != 0 {
			t.Errorf("Map(nil) = %v, want 空", got)
		}
	})
	t.Run("runs all calls at the same time", func(t *testing.T) {
		// 全員がそろうまで f から戻らない。1つずつ動かすと、そろわず時間切れになる。
		const n = 5
		var arrived sync.WaitGroup
		arrived.Add(n)
		all := make(chan struct{})
		go func() { arrived.Wait(); close(all) }()

		var calls, timeouts atomic.Int32
		Map(make([]int, n), func(v int) int {
			if calls.Add(1) <= n {
				arrived.Done()
			}
			select {
			case <-all:
			case <-time.After(time.Second):
				timeouts.Add(1)
			}
			return v
		})
		if got := calls.Load(); got != n {
			t.Errorf("f が呼ばれた回数 = %d, want %d", got, n)
		}
		if timeouts.Load() > 0 {
			t.Error("f が同時に動いていない")
		}
	})
}
