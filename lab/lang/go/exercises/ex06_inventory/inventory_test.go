package inventory

import "testing"

func assertCount(t *testing.T, inv *Inventory, name string, want int, wantOK bool) {
	t.Helper()
	got, ok := inv.Count(name)
	if got != want || ok != wantOK {
		t.Errorf("Count(%q) = %d, %v, want %d, %v", name, got, ok, want, wantOK)
	}
}

func mustAdd(t *testing.T, inv *Inventory, name string, n int) {
	t.Helper()
	if err := inv.Add(name, n); err != nil {
		t.Fatalf("Add(%q, %d): %v", name, n, err)
	}
}

func TestAdd(t *testing.T) {
	t.Run("accumulates stock", func(t *testing.T) {
		inv := New()
		mustAdd(t, inv, "apple", 3)
		mustAdd(t, inv, "apple", 2)
		assertCount(t, inv, "apple", 5, true)
	})
	t.Run("distinguishes zero stock from unknown item", func(t *testing.T) {
		inv := New()
		mustAdd(t, inv, "apple", 0)
		assertCount(t, inv, "apple", 0, true)
		assertCount(t, inv, "banana", 0, false)
	})
	t.Run("rejects negative amount without registering", func(t *testing.T) {
		inv := New()
		if err := inv.Add("apple", -1); err == nil {
			t.Error("負の数でエラーを返さない")
		}
		assertCount(t, inv, "apple", 0, false)
	})
}

func TestTake(t *testing.T) {
	t.Run("reduces stock", func(t *testing.T) {
		inv := New()
		mustAdd(t, inv, "apple", 5)
		if err := inv.Take("apple", 2); err != nil {
			t.Fatalf("思わぬエラー: %v", err)
		}
		assertCount(t, inv, "apple", 3, true)
	})
	t.Run("keeps item registered at zero", func(t *testing.T) {
		inv := New()
		mustAdd(t, inv, "apple", 5)
		if err := inv.Take("apple", 5); err != nil {
			t.Fatalf("思わぬエラー: %v", err)
		}
		assertCount(t, inv, "apple", 0, true)
	})

	failures := []struct {
		name string
		item string
		n    int
	}{
		{"rejects unknown item", "banana", 1},
		{"rejects taking zero of unknown item", "banana", 0},
		{"rejects insufficient stock", "apple", 6},
		{"rejects negative amount", "apple", -1},
	}
	for _, tt := range failures {
		t.Run(tt.name, func(t *testing.T) {
			inv := New()
			mustAdd(t, inv, "apple", 5)
			if err := inv.Take(tt.item, tt.n); err == nil {
				t.Errorf("Take(%q, %d) がエラーを返さない", tt.item, tt.n)
			}
			assertCount(t, inv, "apple", 5, true)
			assertCount(t, inv, "banana", 0, false)
		})
	}
}
