# 022: gemini 呼び出しを注入可能にして AI をテストしやすくする

## 背景
`ai` は `exec.Command("gemini", ...)` で外部プロセスを呼ぶため、ユニットテストが難しい。

## 作業案
- `runGeminiCLI` を `var geminiRunner = runGeminiCLI` のように差し替え可能にする、または `AIPlayer` に runner を持たせる。
- テストでは runner をモックして決定ロジック（フォールバック含む）を検証できるようにする。

## 完了条件
- 外部 `gemini` コマンド無しで `ai` の意思決定ロジックの一部をテストできる