package bank

import (
	"slices"
	"testing"
)

// setup は alice(残高100)と bob(残高0)の口座がある Bank を作る。
func setup(t *testing.T) *Bank {
	t.Helper()
	b := New()
	for _, name := range []string{"alice", "bob"} {
		if err := b.Open(name); err != nil {
			t.Fatalf("Open(%q): %v", name, err)
		}
	}
	if err := b.Deposit("alice", 100); err != nil {
		t.Fatalf("Deposit: %v", err)
	}
	return b
}

func assertBalance(t *testing.T, b *Bank, name string, want int) {
	t.Helper()
	if got, err := b.Balance(name); err != nil || got != want {
		t.Errorf("Balance(%q) = %d, %v, want %d, nil", name, got, err, want)
	}
}

func assertHistory(t *testing.T, b *Bank, name string, want []int) {
	t.Helper()
	if got, err := b.History(name); err != nil || !slices.Equal(got, want) {
		t.Errorf("History(%q) = %v, %v, want %v, nil", name, got, err, want)
	}
}

func TestOpen(t *testing.T) {
	b := setup(t)
	if err := b.Open("alice"); err == nil {
		t.Error("同じ名前の口座を作ってもエラーにならない")
	}
	assertBalance(t, b, "alice", 100)
	assertBalance(t, b, "bob", 0)
}

func TestDeposit(t *testing.T) {
	tests := []struct {
		name    string
		account string
		amount  int
	}{
		{"rejects unknown account", "carol", 10},
		{"rejects zero amount", "alice", 0},
		{"rejects negative amount", "alice", -10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b := setup(t)
			if err := b.Deposit(tt.account, tt.amount); err == nil {
				t.Error("エラーを返さない")
			}
			assertBalance(t, b, "alice", 100)
		})
	}
}

func TestBalance(t *testing.T) {
	if _, err := setup(t).Balance("carol"); err == nil {
		t.Error("ない口座の残高でエラーを返さない")
	}
}

func TestTransfer(t *testing.T) {
	t.Run("moves money between accounts", func(t *testing.T) {
		b := setup(t)
		if err := b.Transfer("alice", "bob", 30); err != nil {
			t.Fatalf("思わぬエラー: %v", err)
		}
		assertBalance(t, b, "alice", 70)
		assertBalance(t, b, "bob", 30)
	})
	t.Run("allows transferring the full balance", func(t *testing.T) {
		b := setup(t)
		if err := b.Transfer("alice", "bob", 100); err != nil {
			t.Fatalf("思わぬエラー: %v", err)
		}
		assertBalance(t, b, "alice", 0)
		assertBalance(t, b, "bob", 100)
	})

	failures := []struct {
		name     string
		from, to string
		amount   int
	}{
		{"rejects unknown sender", "carol", "bob", 10},
		{"rejects unknown receiver", "alice", "carol", 10},
		{"rejects transfer to the same account", "alice", "alice", 10},
		{"rejects zero amount", "alice", "bob", 0},
		{"rejects negative amount", "alice", "bob", -10},
		{"rejects insufficient balance", "alice", "bob", 101},
	}
	for _, tt := range failures {
		t.Run(tt.name, func(t *testing.T) {
			b := setup(t)
			if err := b.Transfer(tt.from, tt.to, tt.amount); err == nil {
				t.Error("エラーを返さない")
			}
			assertBalance(t, b, "alice", 100)
			assertBalance(t, b, "bob", 0)
			assertHistory(t, b, "alice", []int{100})
			assertHistory(t, b, "bob", nil)
		})
	}
}

func TestHistory(t *testing.T) {
	t.Run("records deposits and transfers in order", func(t *testing.T) {
		b := setup(t)
		if err := b.Transfer("alice", "bob", 30); err != nil {
			t.Fatalf("思わぬエラー: %v", err)
		}
		assertHistory(t, b, "alice", []int{100, -30})
		assertHistory(t, b, "bob", []int{30})
	})
	t.Run("returns error for unknown account", func(t *testing.T) {
		if _, err := setup(t).History("carol"); err == nil {
			t.Error("エラーを返さない")
		}
	})
	t.Run("returns a copy", func(t *testing.T) {
		b := setup(t)
		got, _ := b.History("alice")
		if len(got) != 1 {
			t.Fatalf("History() = %v, want [100]", got)
		}
		got[0] = 999
		assertHistory(t, b, "alice", []int{100})
	})
}
