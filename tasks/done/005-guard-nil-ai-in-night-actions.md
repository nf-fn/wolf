# 005: 夜行動で `AI == nil` のケースを安全に扱う

## 背景
`ProcessNightActions` は doctor/seer を `players[role]` から抽出し、`doctors[0].AI` / `seers[0].AI` を前提に呼び出している。
人間プレイヤーがその役職になった場合 `AI` が `nil` になりうる。

## 作業
- `doctors[0].IsAI && doctors[0].AI != nil` のようなガードを入れる。
- 人間プレイヤーの入力待ちをどう表現するかはタスク001の方針に合わせる。

## 完了条件
- 人間プレイヤーが Doctor/Seer/Werewolf を引いても panic しない。