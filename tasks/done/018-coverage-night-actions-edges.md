# 018: カバレッジ改善 - `ProcessNightActions()` の境界テスト

## 背景
`ProcessNightActions` のカバレッジが低め（約 38%）。

## 守るべきポイント
- UI がセットした夜アクション値を壊さない
  - `WerewolfVictims` が既に入っている場合は AI 決定で上書きしない
  - `DoctorProtectedID` が入っている場合は上書きしない
  - `SeerInvestigatedID` が入っている場合は上書きしない
- `SeerInvestigatedID != -1` なのに `SeerInvestigationResult == ""` の場合、役職から結果が埋まる

## 作業
- `game/game_test.go` に以下のテストを追加
  - `SeerInvestigatedID` を事前にセット → `ProcessNightActions()` 後に `SeerInvestigationResult` が埋まる
  - `WerewolfVictims` セット済み＋護衛なし → 死亡
  - `WerewolfVictims` セット済み＋護衛あり → 生存（既存テストの補強/ログ確認などでも可）

## 完了条件
- `go test ./game -cover` で `ProcessNightActions` のカバレッジが上がる
- gemini CLI 等の外部依存なしで再現できる