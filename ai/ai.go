package ai

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/nobuyuki/werewolf-ai-cli/pkg/common"
)

// AIPlayer represents an AI-controlled player.
type AIPlayer struct {
	PlayerID int
	Role     common.Role
	// runner executes the underlying LLM call. In production this is gemini CLI.
	// Tests can inject a stub to avoid external dependencies.
	runner func(prompt string) (string, error)
	// Geminiクライアントやコンテキストは、シェルコマンドを実行するためには不要
}

func (ap *AIPlayer) run(prompt string) (string, error) {
	if ap != nil && ap.runner != nil {
		return ap.runner(prompt)
	}
	return runGeminiCLI(prompt)
}

// NewAIPlayer initializes an AIPlayer.
func NewAIPlayer(playerID int, role common.Role, apiKey string) (*AIPlayer, error) {
	// APIキーはgemini-cliが環境変数から取得するため、ここでは直接使用しない
	// ただし、環境変数に設定されているかどうかの基本的なチェックは行う
	if os.Getenv("GEMINI_API_KEY") == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY 環境変数が設定されていません")
	}

	return &AIPlayer{
		PlayerID: playerID,
		Role:     role,
		runner:   runGeminiCLI,
	}, nil
}

// runGeminiCLI はgemini-cliコマンドを実行し、その出力を返します。
func runGeminiCLI(prompt string) (string, error) {
	model := os.Getenv("GEMINI_MODEL")
	if model == "" {
		model = "gemini-pro"
	}

	timeout := 120 * time.Second
	if t := os.Getenv("GEMINI_TIMEOUT"); t != "" {
		if parsed, err := time.ParseDuration(t); err == nil {
			timeout = parsed
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "gemini", "generate", "--model", model, "--prompt", prompt)
	outputBytes, err := cmd.CombinedOutput()
	output := strings.TrimSpace(string(outputBytes))

	if err != nil {
		if errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return "", fmt.Errorf("gemini-cli がタイムアウトしました（%d秒）", int(timeout.Seconds()))
		}
		exitErr, ok := err.(*exec.ExitError)
		if ok {
			return "", fmt.Errorf("gemini-cli コマンドがエラー終了しました。終了コード: %d, エラー出力: %s", exitErr.ExitCode(), output)
		}
		return "", fmt.Errorf("gemini-cli コマンドの実行に失敗しました: %w, 出力: %s", err, output)
	}

	return output, nil
}

// DecideWerewolfAttack prompts the Werewolf AI to choose a player to attack.
func (ap *AIPlayer) DecideWerewolfAttack(alivePlayers []common.PlayerInfo) (int, error) {
	if ap.Role != common.Werewolf {
		return -1, fmt.Errorf("プレイヤー %d は人狼ではありません", ap.PlayerID)
	}

	var possibleTargets []common.PlayerInfo
	for _, p := range alivePlayers {
		if p.Status == common.Alive && p.Role != common.Werewolf { // 人狼は自身や他の人狼を襲撃できません
			possibleTargets = append(possibleTargets, p)
		}
	}

	if len(possibleTargets) == 0 {
		return -1, nil // 有効なターゲットがいません
	}

	// Geminiへのプロンプトを構築
	prompt := fmt.Sprintf("あなたはプレイヤー %d で、%s です。今夜襲撃する非人狼のプレイヤーを1人選んでください。 ", ap.PlayerID, ap.Role)
	prompt += "利用可能なターゲット (ID: 名前):\n"
	for _, p := range possibleTargets {
		prompt += fmt.Sprintf("- %d: %s\n", p.ID, p.Name)
	}
	prompt += "襲撃するプレイヤーのIDのみで返答してください。例: TARGET_ID:2"

	// Gemini CLIを呼び出し
	cliOutput, err := ap.run(prompt)
	if err != nil {
		// エラーが発生した場合、ランダムにターゲットを選択するフォールバック
		// g.AddGameLog(fmt.Sprintf("Gemini CLI 呼び出し失敗、フォールバックとしてランダムなターゲットを選択します: %v", err))
		targetPlayer := possibleTargets[rand.Intn(len(possibleTargets))]
		return targetPlayer.ID, nil
	}

	// 応答をパース
	targetID, err := parseTaggedInt("TARGET_ID", cliOutput)
	if err != nil {
		// パース失敗した場合もフォールバック
		// g.AddGameLog(fmt.Sprintf("Gemini CLI の応答のパースに失敗、フォールバックとしてランダムなターゲットを選択します: %v, 応答: %s", err, cliOutput))
		targetPlayer := possibleTargets[rand.Intn(len(possibleTargets))]
		return targetPlayer.ID, nil
	}

	fmt.Printf("AI人狼 %d はプレイヤー %d を襲撃します (Gemini CLI)\n", ap.PlayerID, targetID)
	return targetID, nil
}

// DecideSeerInvestigation prompts the Seer AI to choose a player to investigate.
func (ap *AIPlayer) DecideSeerInvestigation(alivePlayers []common.PlayerInfo) (int, error) {
	if ap.Role != common.Seer {
		return -1, fmt.Errorf("プレイヤー %d は占い師ではありません", ap.PlayerID)
	}

	var possibleTargets []common.PlayerInfo
	for _, p := range alivePlayers {
		if p.Status == common.Alive && p.ID != ap.PlayerID { // 占い師は自身を調査できません
			possibleTargets = append(possibleTargets, p)
		}
	}

	if len(possibleTargets) == 0 {
		return -1, nil // 有効なターゲットがいません
	}

	// Geminiへのプロンプトを構築
	prompt := fmt.Sprintf("あなたはプレイヤー %d で、%s です。今夜、役職を知るために調査するプレイヤーを1人選んでください。 ", ap.PlayerID, ap.Role)
	prompt += "利用可能なターゲット (ID: 名前):\n"
	for _, p := range possibleTargets {
		prompt += fmt.Sprintf("- %d: %s\n", p.ID, p.Name)
	}
	prompt += "調査するプレイヤーのIDのみで返答してください。例: TARGET_ID:3"

	// Gemini CLIを呼び出し
	cliOutput, err := ap.run(prompt)
	if err != nil {
		// エラーが発生した場合、ランダムにターゲットを選択するフォールバック
		// g.AddGameLog(fmt.Sprintf("Gemini CLI 呼び出し失敗、フォールバックとしてランダムなターゲットを選択します: %v", err))
		targetPlayer := possibleTargets[rand.Intn(len(possibleTargets))]
		return targetPlayer.ID, nil
	}

	// 応答をパース
	targetID, err := parseTaggedInt("TARGET_ID", cliOutput)
	if err != nil {
		// パース失敗した場合もフォールバック
		// g.AddGameLog(fmt.Sprintf("Gemini CLI の応答のパースに失敗、フォールバックとしてランダムなターゲットを選択します: %v, 応答: %s", err, cliOutput))
		targetPlayer := possibleTargets[rand.Intn(len(possibleTargets))]
		return targetPlayer.ID, nil
	}

	fmt.Printf("AI占い師 %d はプレイヤー %d を調査します (Gemini CLI)\n", ap.PlayerID, targetID)
	return targetID, nil
}

// DecideDoctorProtection prompts the Doctor AI to choose a player to protect.
func (ap *AIPlayer) DecideDoctorProtection(alivePlayers []common.PlayerInfo, lastProtectedID int) (int, error) {
	if ap.Role != common.Doctor {
		return -1, fmt.Errorf("プレイヤー %d は医者ではありません", ap.PlayerID)
	}

	var possibleTargets []common.PlayerInfo
	for _, p := range alivePlayers {
		if p.Status == common.Alive { // 医者は誰でも護衛できます
			possibleTargets = append(possibleTargets, p)
		}
	}

	if len(possibleTargets) == 0 {
		return -1, nil // 有効なターゲットがいません
	}

	// Geminiへのプロンプトを構築
	prompt := fmt.Sprintf("あなたはプレイヤー %d で、%s です。今夜護衛するプレイヤーを1人選んでください。", ap.PlayerID, ap.Role)
	if lastProtectedID != -1 {
		prompt += fmt.Sprintf("前回護衛したのはプレイヤー %d です。今回は異なるプレイヤーを選んでください。", lastProtectedID)
	}
	prompt += "利用可能なターゲット (ID: 名前):\n"
	for _, p := range possibleTargets {
		prompt += fmt.Sprintf("- %d: %s\n", p.ID, p.Name)
	}
	prompt += "護衛するプレイヤーのIDのみで返答してください。例: TARGET_ID:1"

	// Gemini CLIを呼び出し
	cliOutput, err := ap.run(prompt)
	if err != nil {
		// エラーが発生した場合、ランダムにターゲットを選択するフォールバック
		// ... (以前のロジックと同様) ...
		targetPlayer := possibleTargets[rand.Intn(len(possibleTargets))]
		return targetPlayer.ID, nil
	}

	// 応答をパース
	targetID, err := parseTaggedInt("TARGET_ID", cliOutput)
	if err != nil {
		return -1, fmt.Errorf("Gemini CLIの応答パースに失敗しました: %w, 生の応答: '%s'", err, cliOutput)
	}

	// 医者が前回と同じプレイヤーを護衛しようとした場合の処理
	if targetID == lastProtectedID {
		// 今回は強制的に別のプレイヤーを選ぶか、エラーを返す
		// ここでは、別のプレイヤーをランダムに選ぶロジックを実装
		var alternativeTargets []common.PlayerInfo
		for _, p := range possibleTargets {
			if p.ID != lastProtectedID {
				alternativeTargets = append(alternativeTargets, p)
			}
		}
		if len(alternativeTargets) > 0 {
			newTarget := alternativeTargets[rand.Intn(len(alternativeTargets))]
			targetID = newTarget.ID
			fmt.Printf("AI医者 %d は前回と同じプレイヤーを護衛しようとしました。フォールバックとしてプレイヤー %d を護衛します。\n", ap.PlayerID, targetID)
		} else {
			// 他に護衛できるプレイヤーがいない場合（自分しか残っていない場合など）
			return -1, nil // 護衛なし
		}
	}

	fmt.Printf("AI医者 %d はプレイヤー %d を護衛します (Gemini CLI)\n", ap.PlayerID, targetID)
	return targetID, nil
}

// DecideVote prompts the AI to cast a vote for a player to be lynched.
func (ap *AIPlayer) DecideVote(alivePlayers []common.PlayerInfo) (int, error) {
	// Geminiへのプロンプトを構築
	prompt := fmt.Sprintf("あなたはプレイヤー %d で、%s です。今日、リンチするプレイヤーを1人選んで投票してください。 ", ap.PlayerID, ap.Role)
	prompt += "利用可能なプレイヤー (ID: 名前 役職):\n"
	for _, p := range alivePlayers {
		if p.ID != ap.PlayerID { // 自分自身には投票できません
			prompt += fmt.Sprintf("- %d: %s (%s)\n", p.ID, p.Name, p.Role)
		}
	}
	prompt += "投票するプレイヤーのIDのみで返答してください。例: VOTE_ID:3"

	// Gemini CLIを呼び出し
	cliOutput, err := ap.run(prompt)
	if err != nil {
		// エラーが発生した場合、ランダムにターゲットを選択するフォールバック
		// g.AddGameLog(fmt.Sprintf("Gemini CLI 呼び出し失敗、フォールバックとしてランダムなターゲットを選択します: %v", err))
		var votableTargets []common.PlayerInfo
		for _, p := range alivePlayers {
			if p.ID != ap.PlayerID {
				votableTargets = append(votableTargets, p)
			}
		}
		if len(votableTargets) > 0 {
			targetPlayer := votableTargets[rand.Intn(len(votableTargets))]
			return targetPlayer.ID, nil
		}
		return -1, nil // 投票する人がいない場合
	}

	// 応答をパース
	targetID, err := parseTaggedInt("VOTE_ID", cliOutput)
	if err != nil {
		return -1, fmt.Errorf("Gemini CLIの応答パースに失敗しました: %w, 生の応答: '%s'", err, cliOutput)
	}

	fmt.Printf("AIプレイヤー %d (%s) はプレイヤー %d に投票します (Gemini CLI)\n", ap.PlayerID, ap.Role, targetID)
	return targetID, nil
}

// GenerateDiscussion prompts the AI to generate a discussion statement.
func (ap *AIPlayer) GenerateDiscussion(currentDay int, alivePlayers []common.PlayerInfo) (string, error) {
	// Geminiへのプロンプトを構築
	prompt := fmt.Sprintf("あなたはプレイヤー %d で、%s です。現在、昼 %d 日目です。人狼だと思う人物について議論したり、告発された場合は自分を弁護したりしてください。簡潔に（1〜2文）答えてください。",
		ap.PlayerID, ap.Role, currentDay)

	prompt += "生きているプレイヤー (ID: 名前 役職):\n"
	for _, p := range alivePlayers {
		prompt += fmt.Sprintf("- %d: %s (%s)\n", p.ID, p.Name, p.Role)
	}
	prompt += "\nあなたの発言:"

	// Gemini CLIを呼び出し
	cliOutput, err := ap.run(prompt)
	if err != nil {
		// エラーが発生した場合、ダミーの発言を返すフォールバック
		// g.AddGameLog(fmt.Sprintf("Gemini CLI 呼び出し失敗、フォールバックとしてダミーの発言を生成します: %v", err))
		return fmt.Sprintf("プレイヤー %d (%s) は言います: （Gemini CLIの呼び出しに失敗しました。ダミーの発言）", ap.PlayerID, ap.Role), nil
	}

	// 応答をパース - シンプルなテキストを期待
	responseText := cliOutput

	fmt.Printf("AIプレイヤー %d (%s) は言います: %s (Gemini CLI)\n", ap.PlayerID, ap.Role, responseText)
	return fmt.Sprintf("プレイヤー %d (%s) は言います: %s", ap.PlayerID, ap.Role, responseText), nil
}

// TODO: AI応答のパースとゲームロジックへの統合のための関数を実装する。
