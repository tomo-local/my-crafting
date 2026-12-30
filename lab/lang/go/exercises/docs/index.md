# Go 練習課題

## 目的

[basic](../../basic/docs/index.md) と [concurrency](../../concurrency/docs/index.md) で読んだことを、写経ではなく自分で書いて身につける。  
仕様を読んで実装し、テストを全部通せるようになることがゴール。

## 課題一覧

| # | 課題 | トピック | 難しさ |
|---|---|---|---|
| 1 | [自己紹介](../ex01_profile/profile.go) | struct / ポインタ / メソッド | ★ |
| 2 | [電卓](../ex02_calc/calc.go) | 複数の戻り値 / error | ★ |
| 3 | [FizzBuzz とコラッツ](../ex03_fizzbuzz/fizzbuzz.go) | for / switch | ★ |
| 4 | [後始末](../ex04_cleanup/cleanup.go) | defer | ★★ |
| 5 | [スライスの操作](../ex05_slices/slices.go) | append / copy / メモリの共有 | ★★ |
| 6 | [在庫](../ex06_inventory/inventory.go) | マップ / 存在確認 | ★★ |
| 7 | [銀行](../ex07_bank/bank.go) | basic のまとめ | ★★★ |
| 8 | [並行に処理する](../ex08_parallel/parallel.go) | goroutine / WaitGroup | ★★ |
| 9 | [競合しないカウンター](../ex09_counter/counter.go) | sync.Mutex | ★★ |
| 10 | [キャッシュ](../ex10_cache/cache.go) | sync.RWMutex | ★★★ |

## 進め方

1. 課題の `.go` を開き、コメントの仕様を読む
2. `TODO` を実装する(`_test.go` は変えない)
3. テストを動かし、全部通るまで直す

```bash
cd exercises

# 1問だけ
mise exec -- go test -race ./ex01_profile

# 全部
mise exec -- go test -race ./...
```

- 始める前は全部の課題が失敗する。1問ずつ通していく
- 課題8〜10は、`-race` がないと間違いを見つけられないことがある
- テストのコードには、まだ習っていない書き方(channel など)も出てくる。読めなくても課題は解ける
