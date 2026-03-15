# 012: 夜の人間入力（役職アクション）をランダム順で処理する

## 背景
夜に人間役職が複数いる場合の入力順序が未定/未実装。

## 仕様
- その夜に入力が必要な人間役職（人間Werewolf/Doctor/Seer）を抽出し、ランダム順に入力要求する。

## 作業
- Night開始時に「その夜に必要な人間入力キュー」を生成する（例: slice of (playerID, actionType, options...)）。
- 1件ずつ `MsgRequestHumanInput` で要求し、`MsgHumanActionComplete` を受け取ったら次の要求へ。
- 全て終わったら `game.ProcessNightActions()` を実行して結果反映 → Dayへ進める。

## 完了条件
- 人間役職が複数いる夜でも、順番に入力できる。
- 入力済みの値が `game.ProcessNightActions()` によって消えない。