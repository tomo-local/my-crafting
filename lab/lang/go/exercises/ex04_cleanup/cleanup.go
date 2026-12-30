// Package cleanup 課題4: 後始末(defer)
//
// 読み物: basic/docs/03_control_flow.md
package cleanup

import "fmt"

// Room は鍵のかかる部屋。何をしたかを Log に残す。Room の中身は変えなくてよい。
type Room struct {
	Log []string
}

// Open は name の扉を開ける。name が "broken" のときは開けられずエラーになる。
func (r *Room) Open(name string) error {
	if name == "broken" {
		return fmt.Errorf("cannot open %s", name)
	}
	r.Log = append(r.Log, "open "+name)
	return nil
}

// Close は name の扉を閉める。
func (r *Room) Close(name string) {
	r.Log = append(r.Log, "close "+name)
}

// Work は部屋の中で作業する。
func (r *Room) Work() {
	r.Log = append(r.Log, "work")
}

// Visit は doors を前から順に開け、全部開いたら Work を1回呼び、
// 開けたのと逆の順に全部閉める。
//
// 途中で開けられない扉があったら、Work は呼ばずにエラーを返す。
// そのときも、それまでに開けた扉は逆の順に閉めること。
//
// 例: doors が a, b なら Log は open a, open b, work, close b, close a
//
// 条件: defer を使って書く。
// ヒント: ループの中の defer は、いつ実行される?
func Visit(r *Room, doors []string) error {
	// TODO: ここを書く
	return nil
}
