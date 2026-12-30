// Package slices 課題5: スライスとメモリの共有
//
// 読み物: basic/docs/04_collections.md
//
// 条件: 標準ライブラリの slices パッケージは使わず、append・copy・スライシングで書く。
package slices

// RemoveAt は i 番目を除いた新しいスライスを返す。元の nums は変えないこと。
// i が範囲の外なら nil とエラーを返す。
//
// ヒント: append(nums[:i], nums[i+1:]...) と書くと、元の nums はどうなる?
func RemoveAt(nums []int, i int) ([]int, error) {
	// TODO: ここを書く
	return nil, nil
}

// Chunk は nums を前から size 個ずつに分ける。余りは最後の組に入れる。
// size が 0 以下ならエラーを返す。nums が空なら空の結果を返す。
//
// 例: Chunk([1 2 3 4 5], 2) → [[1 2] [3 4] [5]]
//
// 返した組に append や代入をしても、元の nums や他の組が変わらないこと。
func Chunk(nums []int, size int) ([][]int, error) {
	// TODO: ここを書く
	return nil, nil
}
