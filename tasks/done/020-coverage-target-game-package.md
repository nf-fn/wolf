# 020: カバレッジ改善 - `game` パッケージ目標値を決めて追う

## 現状
`go test ./game -cover` の statement coverage が約 53.9%。

## 目標（当面）
- `game` パッケージ statement coverage **60%**

## 作業
- 017〜019 のテスト追加で 60% を超えるか確認
  - `go test ./game -cover` を実行
  - 必要なら `go tool cover -func=game_coverage.out` で未カバー関数を特定

## 完了条件
- `go test ./game -cover` が 60% 以上
- 重要箇所（AdvancePhase, Night/Dayの集計）のカバーが増えている