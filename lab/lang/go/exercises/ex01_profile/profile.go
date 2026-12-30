// Package profile 課題1: 自己紹介(struct・ポインタ・メソッド)
//
// 読み物: basic/docs/01_types.md
package profile

// Profile は人の情報。Age が nil なら「年齢は未入力」、0 なら「0歳」を表す。
type Profile struct {
	Name string
	Age  *int
}

// Introduce は自己紹介の文を返す。
//
//   - 年齢あり: "I am Alice, 30 years old."
//   - 年齢なし: "I am Alice."
//
// ヒント: ポインタをそのまま表示すると、年齢ではなくアドレスが出る。
func (p *Profile) Introduce() string {
	// TODO: ここを書く
	return ""
}

// Birthday は年齢を1つ増やす。年齢が未入力なら何もしない。
func (p *Profile) Birthday() {
	// TODO: ここを書く
}

// Clone は p の複製を返す。複製の年齢を変えても、元の年齢は変わらないこと。
//
// ヒント: struct をコピーすると、Age は何がコピーされる?
func (p *Profile) Clone() *Profile {
	// TODO: ここを書く
	return &Profile{}
}
