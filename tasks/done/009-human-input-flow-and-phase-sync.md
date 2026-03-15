# 009: 人間入力フローとフェーズ進行の整合性を取る

## 背景
方針として「UI が入力を集めてから game に渡す」を採用している。
しかし現状の実装では、
- `ProcessNightActions()` 冒頭で `WerewolfVictims` / `DoctorProtectedID` / `SeerInvestigatedID` などをリセットする
- `main.go` では `MsgHumanActionComplete` でこれらの値をセットしてから `AdvancePhase()` を呼ぶ

この組み合わせだと、人間が入力した夜アクションが `ProcessNightActions()` のリセットで消える可能性がある。

また、ゲーム開始直後の `Phase` 初期値や、Space キーで `AdvancePhase()` を呼ぶタイミング（Day->Night の順序など）も確認が必要。

## 作業
- 「いつ UI が入力を集めるか」と「いつ game が `Process*Actions` を実行するか」を仕様として整理する。
- 仕様に合わせて `AdvancePhase()` / `ProcessNightActions()` / `main.go` のメッセージフローを修正する。

## 完了条件
- 人間が入力したアクションが、正しいフェーズでゲーム状態に反映される。
- その際に panic や不整合（入力が無視されるなど）が起きない。