# 004: `game/game.go` の未使用変数を解消

## 背景
コンパイル修正後に未使用変数が顕在化する可能性がある。
現状の `ProcessNightActions` では `alivePlayersFull` が宣言されているが、以降で使用されていない。

## 作業
- 未使用なら削除する。
- 使う意図があるなら、用途（例: UI表示、ログ整形）に合わせて利用する。

## 完了条件
- `go test ./...` で `declared and not used` が出ない。