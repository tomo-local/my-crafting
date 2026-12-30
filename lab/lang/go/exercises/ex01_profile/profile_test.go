package profile

import "testing"

func intPtr(n int) *int { return &n }

func TestIntroduce(t *testing.T) {
	tests := []struct {
		name string
		p    *Profile
		want string
	}{
		{"includes age when set", &Profile{Name: "Alice", Age: intPtr(30)}, "I am Alice, 30 years old."},
		{"omits age when nil", &Profile{Name: "Bob"}, "I am Bob."},
		{"treats zero as a real age", &Profile{Name: "Carol", Age: intPtr(0)}, "I am Carol, 0 years old."},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.p.Introduce(); got != tt.want {
				t.Errorf("Introduce() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBirthday(t *testing.T) {
	t.Run("increments age", func(t *testing.T) {
		p := &Profile{Name: "Alice", Age: intPtr(30)}
		p.Birthday()
		if p.Age == nil {
			t.Fatal("Age が nil になった")
		}
		if *p.Age != 31 {
			t.Errorf("Age = %d, want 31", *p.Age)
		}
	})
	t.Run("does nothing when age is nil", func(t *testing.T) {
		p := &Profile{Name: "Bob"}
		p.Birthday()
		if p.Age != nil {
			t.Errorf("Age = %d, want nil", *p.Age)
		}
	})
}

func TestClone(t *testing.T) {
	t.Run("copies all fields", func(t *testing.T) {
		c := (&Profile{Name: "Alice", Age: intPtr(30)}).Clone()
		if c.Name != "Alice" || c.Age == nil || *c.Age != 30 {
			t.Errorf("Clone() の中身が元と違う: %+v", *c)
		}
	})
	t.Run("does not share age with original", func(t *testing.T) {
		p := &Profile{Name: "Alice", Age: intPtr(30)}
		c := p.Clone()
		if c.Age == nil {
			t.Fatal("複製の Age が nil になっている")
		}
		*c.Age = 99
		if *p.Age != 30 {
			t.Errorf("複製を変えたら元の年齢も %d に変わった", *p.Age)
		}
	})
	t.Run("keeps nil age as nil", func(t *testing.T) {
		c := (&Profile{Name: "Bob"}).Clone()
		if c.Name != "Bob" || c.Age != nil {
			t.Errorf("Clone() = %+v, want Name=Bob Age=nil", *c)
		}
	})
}
