package cache

import (
	"strconv"
	"sync"
	"testing"
	"time"
)

const timeout = time.Second

func TestSetAndGet(t *testing.T) {
	t.Run("returns the latest value", func(t *testing.T) {
		c := New()
		c.Set("name", "Alice")
		c.Set("name", "Bob")
		if got, ok := c.Get("name"); got != "Bob" || !ok {
			t.Errorf("Get(name) = %q, %v, want Bob, true", got, ok)
		}
	})
	t.Run("distinguishes empty value from missing key", func(t *testing.T) {
		c := New()
		c.Set("empty", "")
		if _, ok := c.Get("empty"); !ok {
			t.Error("空文字を入れた key が、ないことになっている")
		}
		if _, ok := c.Get("missing"); ok {
			t.Error("入れていない key が、あることになっている")
		}
	})
	t.Run("is safe for concurrent use", func(t *testing.T) {
		c := New()
		var wg sync.WaitGroup
		for i := range 100 {
			wg.Add(2)
			go func() {
				defer wg.Done()
				c.Set("k", strconv.Itoa(i))
			}()
			go func() {
				defer wg.Done()
				c.Get("k")
			}()
		}
		wg.Wait()
	})
}

func TestView(t *testing.T) {
	t.Run("passes the value to fn", func(t *testing.T) {
		c := New()
		c.Set("name", "Alice")
		var got string
		if ok := c.View("name", func(v string) { got = v }); !ok || got != "Alice" {
			t.Errorf("View() = %v, 渡された値 = %q, want true, Alice", ok, got)
		}
	})
	t.Run("does not call fn for a missing key", func(t *testing.T) {
		called := false
		if ok := New().View("missing", func(string) { called = true }); ok || called {
			t.Errorf("View() = %v, fn が呼ばれた = %v, want false, false", ok, called)
		}
	})
	t.Run("lets readers in but keeps writers out", func(t *testing.T) {
		c := New()
		c.Set("k", "old")
		called := c.View("k", func(string) {
			read := make(chan struct{})
			go func() { c.Get("k"); close(read) }()
			select {
			case <-read:
			case <-time.After(timeout):
				t.Error("View の間、ほかの goroutine の Get が待たされた")
			}

			written := make(chan struct{})
			go func() { c.Set("k", "new"); close(written) }()
			select {
			case <-written:
				t.Error("View の間に、ほかの goroutine の Set が書き込めた")
			case <-time.After(50 * time.Millisecond):
			}
		})
		if !called {
			t.Error("View() = false, want true")
		}
	})
}

func TestGetOrSet(t *testing.T) {
	t.Run("keeps the existing value", func(t *testing.T) {
		c := New()
		if got := c.GetOrSet("k", "first"); got != "first" {
			t.Errorf("1回目 = %q, want first", got)
		}
		if got := c.GetOrSet("k", "second"); got != "first" {
			t.Errorf("2回目 = %q, want first", got)
		}
	})
	t.Run("gives every goroutine the same value", func(t *testing.T) {
		const rounds, workers = 500, 16
		for range rounds {
			c := New()
			got := make([]string, workers)
			start := make(chan struct{})
			var wg sync.WaitGroup
			for i := range workers {
				wg.Add(1)
				go func() {
					defer wg.Done()
					<-start
					got[i] = c.GetOrSet("k", strconv.Itoa(i))
				}()
			}
			close(start)
			wg.Wait()
			if got[0] == "" {
				t.Fatal("GetOrSet が空文字を返した")
			}
			for _, v := range got {
				if v != got[0] {
					t.Fatalf("goroutine ごとに違う値を受け取った: %v", got)
				}
			}
		}
	})
}
