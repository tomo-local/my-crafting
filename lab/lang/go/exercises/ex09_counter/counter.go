// Package counter 課題9: 競合しないカウンター(sync.Mutex)
//
// 読み物: concurrency/docs/02_mutex.md
//
// 必ず -race を付けてテストする。
package counter

// Counter は名前ごとに数を数える。複数の goroutine から同時に使える。
type Counter struct {
	// TODO: 必要なフィールドを決める
}

// New は空の Counter を作る。
func New() *Counter {
	// TODO: ここを書く
	return &Counter{}
}

// Inc は name の数を1増やし、増やした後の数を返す。
func (c *Counter) Inc(name string) int {
	// TODO: ここを書く
	return 0
}

// Get は name の数を返す。数えたことがなければ 0 を返す。
func (c *Counter) Get(name string) int {
	// TODO: ここを書く
	return 0
}

// Snapshot は、その時点の全部の数を返す。
// 返したマップを呼び出し側が読み書きしても、Counter と競合しないこと。
//
// ヒント: マップを return すると、何が渡る?
func (c *Counter) Snapshot() map[string]int {
	// TODO: ここを書く
	return nil
}
