package cleanup

import (
	"slices"
	"testing"
)

func TestVisit(t *testing.T) {
	tests := []struct {
		name    string
		doors   []string
		want    []string
		wantErr bool
	}{
		{"closes doors in reverse order", []string{"a", "b", "c"},
			[]string{"open a", "open b", "open c", "work", "close c", "close b", "close a"}, false},
		{"works even without doors", nil, []string{"work"}, false},
		{"closes opened doors when one fails", []string{"a", "b", "broken", "c"},
			[]string{"open a", "open b", "close b", "close a"}, true},
		{"closes nothing when the first door fails", []string{"broken", "a"}, nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &Room{}
			err := Visit(r, tt.doors)
			if (err != nil) != tt.wantErr {
				t.Errorf("err = %v, エラーになるべきか = %v", err, tt.wantErr)
			}
			if !slices.Equal(r.Log, tt.want) {
				t.Errorf("Log\n got: %q\nwant: %q", r.Log, tt.want)
			}
		})
	}
}
