// Package fizzbuzz 課題3: ループと分岐(for・switch)
//
// 読み物: basic/docs/03_control_flow.md
package fizzbuzz

// FizzBuzz は 1 から n までを順に文字列にして返す。
//
//   - 3 と 5 の両方で割り切れる: "FizzBuzz"
//   - 3 で割り切れる: "Fizz"
//   - 5 で割り切れる: "Buzz"
//   - それ以外: 数字そのもの
//
// n が 0 以下なら空のスライスを返す。
//
// ヒント: switch は条件式なし(switch { case 条件: })でも書ける。
func FizzBuzz(n int) []string {
	// TODO: ここを書く
	return nil
}

// CollatzSteps は、n が 1 になるまでの回数を返す。
//
//   - 偶数なら 2 で割る
//   - 奇数なら 3 倍して 1 を足す
//
// 例: 6 → 3 → 10 → 5 → 16 → 8 → 4 → 2 → 1 なので 8
//
// n が 1 より小さいときはエラーを返す(調べずに回すと無限ループになる)。
func CollatzSteps(n int) (int, error) {
	// TODO: ここを書く
	return 0, nil
}
