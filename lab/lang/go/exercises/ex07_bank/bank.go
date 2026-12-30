// Package bank 課題7: 銀行(basic のまとめ)
//
// 読み物: basic/docs/ の全部
//
// ここから先は、struct のフィールドも自分で決める。
package bank

// Bank は口座の集まり。
type Bank struct {
	// TODO: 必要なフィールドを決める
}

// New は口座が1つもない Bank を作る。
func New() *Bank {
	// TODO: ここを書く
	return &Bank{}
}

// Open は残高 0 の口座を作る。同じ名前の口座があればエラーを返す。
func (b *Bank) Open(name string) error {
	// TODO: ここを書く
	return nil
}

// Deposit は amount を預ける。口座がない、または amount が 0 以下ならエラーを返す。
func (b *Bank) Deposit(name string, amount int) error {
	// TODO: ここを書く
	return nil
}

// Balance は残高を返す。口座がなければエラーを返す。
func (b *Bank) Balance(name string) (int, error) {
	// TODO: ここを書く
	return 0, nil
}

// Transfer は from から to へ amount を移す。
// 次のときはエラーを返し、どちらの残高も変えない。
//   - どちらかの口座がない
//   - from と to が同じ
//   - amount が 0 以下
//   - from の残高が足りない
//
// ヒント: 先に全部調べてから、最後に動かす。
func (b *Bank) Transfer(from, to string, amount int) error {
	// TODO: ここを書く
	return nil
}

// History は口座 name の入出金を古い順に返す。口座がなければエラーを返す。
// 預け入れと受け取りは正の数、送金は負の数で表す。失敗した操作は残さない。
//
// 例: 100 預けて 30 送ったら [100 -30]
//
// 返したスライスを呼び出し側が書き換えても、Bank の中身は変わらないこと。
func (b *Bank) History(name string) ([]int, error) {
	// TODO: ここを書く
	return nil, nil
}
