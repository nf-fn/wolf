# 011: 人間入力の ActionType を統一する

## 背景
- `MsgRequestHumanInput` のコメントは英語（"attack", "protect", ...）
- 実際の `MsgHumanActionComplete` / UI の分岐では日本語（"襲撃", "護衛", ...）

混在していると実装が壊れやすい。

## 作業
- UI内で使う ActionType を enum 的な定数（例: `const HumanActionAttack = "attack"`）に統一する。
- 表示ラベル（ユーザに見せる文言）だけ日本語にする。
- `MsgHumanActionComplete` の `ActionType` 分岐も新しい定数に置換する。

## 完了条件
- ActionType の値がコードベース全体で一貫している。
- 既存の分岐が壊れずに `go test ./...` が通る。