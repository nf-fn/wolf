# 019: カバレッジ改善 - `ProcessDayActions()` の分岐テスト

## 背景
`ProcessDayActions` は一定カバーされているが、同票ランダム処刑など未カバー分岐が残りやすい。

## 守るべきポイント
- 投票が無い場合は処刑されない
- 同票の場合も必ず候補のいずれかが処刑され、死体ステータスになる

## 作業
- `game/game_test.go` に以下のテストを追加
  - 全員 human / `VoteTargetID=-1` → `LynchedPlayerID == -1` かつ誰も死なない
  - 4人以上で同票（例: 1 と 2 に2票ずつ）→ `LynchedPlayerID` が {1,2} のどちらか かつそのプレイヤーが死亡
- ランダム分岐のテストは、必要なら `math/rand.Seed(固定値)` をテスト内で設定

## 完了条件
- `go test ./game -cover` で `ProcessDayActions` の分岐カバーが増える
- テストがフレークしない