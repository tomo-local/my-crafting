// Package cache 課題10: キャッシュ(sync.RWMutex)
//
// 読み物: concurrency/docs/03_rwmutex.md
//
// 必ず -race を付けてテストする。
package cache

// Cache は文字列のキャッシュ。複数の goroutine から同時に使える。
type Cache struct {
	// TODO: 必要なフィールドを決める
}

// New は空の Cache を作る。
func New() *Cache {
	// TODO: ここを書く
	return &Cache{}
}

// Set は key に value を入れる。すでにあれば上書きする。
func (c *Cache) Set(key, value string) {
	// TODO: ここを書く
}

// Get は key の値と、あったかどうかを返す。
func (c *Cache) Get(key string) (string, bool) {
	// TODO: ここを書く
	return "", false
}

// View は key の値を fn に渡す。key がなければ fn を呼ばずに false を返す。
// fn が動いている間は、ほかの goroutine が値を書き換えられないこと。
// ただし、読むだけの Get や View どうしは同時に動けること。
func (c *Cache) View(key string, fn func(value string)) bool {
	// TODO: ここを書く
	return false
}

// GetOrSet は key があればその値を返し、なければ value を入れて value を返す。
// 同じ key で同時に呼ばれても、全員が同じ値を受け取ること。
//
// ヒント: 「RLock で調べる → RUnlock → Lock で書く」の間に、何が起こりうる?
func (c *Cache) GetOrSet(key, value string) string {
	// TODO: ここを書く
	return ""
}
