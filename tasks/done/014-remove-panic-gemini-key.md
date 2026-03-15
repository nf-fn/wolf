# 014: `GEMINI_API_KEY` 未設定時の panic をやめる

## 背景
`NewGameScreen` が `GEMINI_API_KEY` 未設定で panic するため、TUIとして扱いづらい。

## 作業
- `panic("GEMINI_API_KEY...")` を削除し、UI上でエラーメッセージ表示に切り替える。
- 「AIプレイヤーが存在する場合のみキーが必須」など、要件を整理して実装する。

## 完了条件
- `GEMINI_API_KEY` が無くてもアプリがpanicしない。
- 必要な場合は画面に分かる形で案内される。