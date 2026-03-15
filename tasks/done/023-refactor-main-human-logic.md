# 023: `main.go` の人間入力ロジックを小関数に切り出してテスト可能にする

## 背景
`main.go` の `GameScreen.Update` が巨大で、
- 人間入力のパース
- game 状態への反映
- 夜/昼の入力要求生成
が密結合になっている。

## 目的
- 純粋関数（副作用が少ない関数）へ切り出してユニットテストを追加
- UI（Bubble Tea）依存部分を薄くする

## 作業
- `human_logic.go`（package main）を追加し、以下を切り出す
  - `humanActionLabel(action string) string`
  - `parseHumanInput(action, raw string) (targetID int, discussion string, skipped bool, err error)`
  - `applyHumanAction(g *game.Game, msg MsgHumanActionComplete)`
  - `buildNightHumanRequests(g *game.Game, rng *rand.Rand) []MsgRequestHumanInput`
  - `buildDayHumanRequests(g *game.Game) []MsgRequestHumanInput`
- `main.go` から対応する重複ロジックを除去/置換
- `human_logic_test.go` を追加して主要ケースをカバー

## 完了条件
- `go test ./...` が通る
- `go test` で `main` パッケージにユニットテストが追加される