// Package inventory 課題6: 在庫(マップ・存在確認)
//
// 読み物: basic/docs/04_collections.md
package inventory

// Inventory は商品名ごとの在庫数。
// 「在庫が 0 の商品」と「登録のない商品」は区別する。
type Inventory struct {
	items map[string]int
}

// New は空の Inventory を作る。
//
// ヒント: 初期化していないマップに書き込むと panic になる。
func New() *Inventory {
	// TODO: ここを書く
	return &Inventory{}
}

// Add は商品 name の在庫を n 増やす。登録がなければ登録する(n = 0 でもよい)。
// n が負ならエラーを返し、何も変えない。
func (inv *Inventory) Add(name string, n int) error {
	// TODO: ここを書く
	return nil
}

// Count は在庫数と、登録があるかどうかを返す。
func (inv *Inventory) Count(name string) (int, bool) {
	// TODO: ここを書く
	return 0, false
}

// Take は商品 name の在庫を n 減らす。0 になっても登録は残す。
// 次のときはエラーを返し、何も変えない。
//   - 登録がない
//   - 在庫が足りない
//   - n が負
func (inv *Inventory) Take(name string, n int) error {
	// TODO: ここを書く
	return nil
}
