# Go

Go の各トピックを手を動かして学ぶ。

## Topics

| Directory | 内容 |
|-----------|------|
| [basic](./basic) | 変数・型・関数・制御フロー・スライス・マップ |
| [concurrency](./concurrency) | goroutine / sync.Mutex / sync.RWMutex |
| [exercises](./exercises/docs/index.md) | basic・concurrency の練習課題(テスト付き) |

## Setup

各トピックディレクトリに `mise.toml` がある。

```bash
cd concurrency
mise exec -- go run main.go
```
