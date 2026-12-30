// Package calc 課題2: 電卓(複数の戻り値・エラー)
//
// 読み物: basic/docs/02_functions.md、basic/docs/03_control_flow.md
package calc

// Calc は a と b を op で計算する。op は "+", "-", "*", "/" のどれか。
//
// 次のときは 0 とエラーを返す。
//   - 0 で割ろうとした
//   - 知らない op が来た(エラー文にその op を含める)
func Calc(a float64, op string, b float64) (float64, error) {
	// TODO: ここを書く
	return 0, nil
}

// Step は計算の1手。
type Step struct {
	Op    string
	Value float64
}

// CalcAll は start から始めて、steps を前から順に計算した結果を返す。
// 途中でエラーが出たら、そこで止めて 0 とエラーを返す。
// エラー文には何手目か(1始まり)を "step 2" の形で含める。
//
// 例: CalcAll(10, []Step{{"+", 5}, {"*", 2}}) → 30, nil
func CalcAll(start float64, steps []Step) (float64, error) {
	// TODO: ここを書く
	return 0, nil
}
