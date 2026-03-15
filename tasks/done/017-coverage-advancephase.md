# 017: カバレッジ改善 - `AdvancePhase()` のテスト追加

## 背景
`game` パッケージの関数別カバレッジで `AdvancePhase` が 0%（未テスト）。

## 守るべきポイント
- Phase 遷移が正しいこと（Day -> Night -> Day -> ...）
- Day -> Night に入るタイミングで、夜アクション関連のフィールドがリセットされること
  - `WerewolfVictims` が空になる
  - `DoctorProtectedID == -1`
  - `SeerInvestigatedID == -1`
  - `SeerInvestigationResult == ""`

## 作業
- `game/game_test.go` に以下のテストを追加
  - `PhaseDay` から `AdvancePhase()` → `PhaseNight` になる
  - 上記リセットが効く
  - voteなし（全員 human / `VoteTargetID=-1`）でも落ちずに進む

## 完了条件
- `go test ./game -cover` で `AdvancePhase` のカバレッジが 0% ではなくなる
- テストがフレークしない