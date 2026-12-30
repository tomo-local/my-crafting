// Package parallel 課題8: 並行に処理する(goroutine・WaitGroup)
//
// 読み物: concurrency/docs/01_goroutine.md
package parallel

// Map は nums の各要素に f を適用した結果を、元と同じ順番で返す。
// f は要素ごとに別の goroutine で同時に動かし、全部終わってから返すこと。
//
// 例: Map([1 2 3], 2倍する関数) → [2 4 6]
//
// 条件: time.Sleep で待たない。
// ヒント: goroutine ごとに別の場所へ書くなら、ロックがなくても競合しない。
// append はどうだろう?
func Map(nums []int, f func(int) int) []int {
	// TODO: ここを書く
	return nil
}
