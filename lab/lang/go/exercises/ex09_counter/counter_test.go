package counter

import (
	"sync"
	"testing"
)

func TestInc(t *testing.T) {
	t.Run("counts each name separately", func(t *testing.T) {
		c := New()
		c.Inc("a")
		if got := c.Inc("a"); got != 2 {
			t.Errorf("2回目の Inc(a) = %d, want 2", got)
		}
		c.Inc("b")
		if a, b, z := c.Get("a"), c.Get("b"), c.Get("z"); a != 2 || b != 1 || z != 0 {
			t.Errorf("a, b, z = %d, %d, %d, want 2, 1, 0", a, b, z)
		}
	})
	t.Run("returns a unique number to every goroutine", func(t *testing.T) {
		const n = 1000
		c := New()
		got := make([]int, n)
		var wg sync.WaitGroup
		for i := range n {
			wg.Add(1)
			go func() {
				defer wg.Done()
				got[i] = c.Inc("a")
				c.Get("a")
			}()
		}
		wg.Wait()
		if v := c.Get("a"); v != n {
			t.Errorf("Get(a) = %d, want %d", v, n)
		}
		seen := make(map[int]bool)
		for _, v := range got {
			seen[v] = true
		}
		if len(seen) != n {
			t.Errorf("Inc の戻り値が重なっている: %d 種類, want %d 種類", len(seen), n)
		}
	})
}

func TestSnapshot(t *testing.T) {
	t.Run("returns all counts as a copy", func(t *testing.T) {
		c := New()
		c.Inc("a")
		c.Inc("b")
		s := c.Snapshot()
		if len(s) != 2 || s["a"] != 1 || s["b"] != 1 {
			t.Fatalf("Snapshot() = %v, want map[a:1 b:1]", s)
		}
		s["a"] = 99
		if got := c.Get("a"); got != 1 {
			t.Errorf("Snapshot を書き換えたら Get(a) が %d になった", got)
		}
	})
	t.Run("is safe to read while counting", func(t *testing.T) {
		c := New()
		var wg sync.WaitGroup
		for range 50 {
			wg.Add(2)
			go func() {
				defer wg.Done()
				c.Inc("a")
			}()
			go func() {
				defer wg.Done()
				for range c.Snapshot() {
				}
			}()
		}
		wg.Wait()
	})
}
