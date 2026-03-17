package main

import (
	"fmt"
	"math/rand"
	"os"
	"strconv"
	"strings"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/nobuyuki/werewolf-ai-cli/ai"
	"github.com/nobuyuki/werewolf-ai-cli/game"
	"github.com/nobuyuki/werewolf-ai-cli/pkg/common"
	"github.com/nobuyuki/werewolf-ai-cli/ui"
)

// App state
type Model struct {
	viewModel       tea.Model // The current view/screen model
	statusMessage   string
	errorMessage    string
	gamePhase       string // e.g., "Setup", "Day", "Night", "End"
	gameInitialized bool
	width           int
	height          int
	// Add game settings from setup
	numPlayers int
	roles      map[common.Role]int   // Use common.Role
	humanPlayerIDs map[int]struct{} // 人間プレイヤーのIDを格納するマップ
}

// SetupCompleteMsg is a message indicating that the game setup is complete.
type SetupCompleteMsg struct {
	NumPlayers int
	Roles      map[common.Role]int // Use common.Role
	HumanPlayerIDs []int // 人間プレイヤーのIDリスト
}

const (
	HumanActionAttack      = "attack"
	HumanActionProtect     = "protect"
	HumanActionInvestigate = "investigate"
	HumanActionVote        = "vote"
	HumanActionDiscuss     = "discuss"
)

// MsgHumanActionComplete は人間プレイヤーの行動が完了したことを GameScreen に通知するメッセージです。
type MsgHumanActionComplete struct {
	PlayerID        int
	ActionType      string // one of HumanAction*
	TargetID        int    // ターゲットID (投票、襲撃、護衛、調査の場合)
	DiscussionText  string // 議論の場合
	Skipped         bool   // スキップしたか（投票/発言などで利用）
}

// MsgRequestHumanInput は人間プレイヤーからの入力を GameScreen に要求するメッセージです。
type MsgRequestHumanInput struct {
	PlayerID         int
	ActionType       string   // one of HumanAction*
	Options          []string // 選択肢の表示用 (例: "0: Player1", "1: Player2")
	LastProtectedID  int      // 医者の護衛の場合、前回の護衛対象
}

// Initial state
func (m Model) Init() tea.Cmd {
	// Initialize the first view, e.g., setup screen
	ta := textarea.New()
	ta.Placeholder = "Enter game settings..."
	ta.FocusedStyle.Base = ui.InputStyle
	ta.BlurredStyle.Base = ui.InputStyle

	return tea.Batch(
		ta.Focus(), // Start with focus on setup input
		tea.SetWindowTitle("人狼CLI"),
		// Add other initial commands here if needed
	)
}

// Update handles messages and updates the model
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		// Update sub-models if they also need window size
		// For now, assume simple text rendering or that sub-models handle it.
		// If using complex layouts, you might need to re-render or adjust.

	case tea.KeyMsg:
		// Global key bindings
		if msg.Type == tea.KeyCtrlC {
			return m, tea.Quit
		}

		// Handle messages based on current viewModel
		if m.viewModel != nil {
			var newModel tea.Model
			var newCmd tea.Cmd
			newModel, newCmd = m.viewModel.Update(msg)
			m.viewModel = newModel
			cmds = append(cmds, newCmd)
		}

		// Handle game initialization based on input
		if !m.gameInitialized {
			if msg.Type == tea.KeyEnter {
				m.gameInitialized = true
				m.statusMessage = "ゲームが初期化されました！セットアップを開始します..."
				setupScreen := NewSetupScreen(m.width, m.height)
				m.viewModel = setupScreen
				cmds = append(cmds, m.viewModel.Init())
			}
		}

	case SetupCompleteMsg:
		m.gameInitialized = true
		m.gamePhase = "ゲーム"
		m.numPlayers = msg.NumPlayers
		m.roles = msg.Roles
		m.humanPlayerIDs = make(map[int]struct{})
		for _, id := range msg.HumanPlayerIDs {
			m.humanPlayerIDs[id] = struct{}{}
		}
		m.statusMessage = fmt.Sprintf("ゲームが開始されました！プレイヤー数: %d, 役職: %v", msg.NumPlayers, msg.Roles)
		gameScreen := NewGameScreen(m.numPlayers, msg.Roles, msg.HumanPlayerIDs, m.width, m.height) // Pass HumanPlayerIDs
		m.viewModel = gameScreen
		cmds = append(cmds, gameScreen.Init())
	
	case MsgRequestHumanInput, MsgHumanActionComplete:
		// GameScreen から返ってくるカスタムメッセージは GameScreen 側で処理する
		if m.viewModel != nil {
			var newModel tea.Model
			var newCmd tea.Cmd
			newModel, newCmd = m.viewModel.Update(msg)
			m.viewModel = newModel
			cmds = append(cmds, newCmd)
		}
	}

	// Update status or error messages
	if m.statusMessage != "" {
		// Clear after displaying or use a timer
		// For now, it stays until changed.
	}
	if m.errorMessage != "" {
		// Display error and potentially clear or retry
	}

	return m, tea.Batch(cmd, tea.Batch(cmds...))
}

// View renders the UI
func (m Model) View() string {
	if !m.gameInitialized {
		// Initial setup view (e.g., welcome, instructions, input for settings)
		// We need actual input widgets for this. Let's use textinput for now.
		// This requires us to pass textinput/textarea instances into the Model.
		// Let's refine the Model to hold these.

		// Placeholder for initial setup view
		return lipgloss.JoinVertical(lipgloss.Center,
			ui.TitleStyle.Render("人狼 AI CLI"),
			ui.NormalTextStyle.Render("Enterキーを押してセットアップを開始します。"),
			ui.NormalTextStyle.Render("Ctrl+C で終了します。"),
		)
	}

	// If game is initialized, render based on viewModel
	if m.viewModel != nil {
		// This assumes viewModel has a View() method.
		// A proper implementation would involve passing the viewModel's rendering output.
		// For example, if viewModel implements interface tea.Model:
		if vm, ok := m.viewModel.(tea.Model); ok {
			return vm.View()
		}
	}

	// Default view if game initialized but no viewModel set (shouldn't happen)
	return ui.NormalTextStyle.Render("ゲームが初期化されましたが、ビューモデルが設定されていません。")
}

// --- Screen Models ---

// SetupScreen represents the initial game setup state
type SetupScreen struct {
	numPlayersInput textinput.Model
	roleInput       textarea.Model // For specifying roles, e.g., "Villager:5, Werewolf:2, Seer:1"
	humanPlayersInput textinput.Model // 人間プレイヤーのIDを入力
	errorMessage    string
	width           int
	height          int
	focusedField    int // 0: numPlayers, 1: roles, 2: humanPlayers
}

func NewSetupScreen(width, height int) tea.Model {
	ti := textinput.New()
	ti.Placeholder = "プレイヤー数 (例: 8)"
	ti.Focus()
	ti.PromptStyle = ui.InputStyle
	ti.TextStyle = ui.InputStyle

	ta := textarea.New()
	ta.Placeholder = "役職 (例: Villager:5, Werewolf:2, Seer:1)"
	ta.FocusedStyle.Base = ui.InputStyle
	ta.BlurredStyle.Base = ui.InputStyle
	ta.SetHeight(3)

	hpi := textinput.New()
	hpi.Placeholder = "人間プレイヤーのID (カンマ区切り、例: 0,3)"
	hpi.PromptStyle = ui.InputStyle
	hpi.TextStyle = ui.InputStyle

	return SetupScreen{
		numPlayersInput: ti,
		roleInput:       ta,
		humanPlayersInput: hpi,
		errorMessage:    "",
		width:           width,
		height:          height,
		focusedField:    0, // 初期フォーカスはプレイヤー数
	}
}

func (ss SetupScreen) Init() tea.Cmd {
	return textinput.Blink
}

func (ss SetupScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.Type {
		case tea.KeyCtrlC:
			return ss, tea.Quit
		case tea.KeyEnter:
			if ss.focusedField == 2 { // 最後のフィールドでEnterが押されたら送信
				numPlayersStr := ss.numPlayersInput.Value()
				rolesStr := ss.roleInput.Value()
				humanPlayersStr := ss.humanPlayersInput.Value()

				if numPlayersStr == "" || rolesStr == "" {
					ss.errorMessage = "プレイヤー数と役職の両方を入力してください。"
					return ss, nil
				}

				numPlayers, err := strconv.Atoi(numPlayersStr)
				if err != nil {
					ss.errorMessage = "プレイヤー数が無効です。数値を入力してください。"
					return ss, nil
				}
				if numPlayers <= 0 {
					ss.errorMessage = "プレイヤー数は正の数でなければなりません。"
					return ss, nil
				}

				parsedRoles := make(map[common.Role]int)
				roleEntries := strings.Split(rolesStr, ",")
				totalRolesCount := 0
				for _, entry := range roleEntries {
					parts := strings.Split(strings.TrimSpace(entry), ":")
					if len(parts) != 2 {
						ss.errorMessage = "役職の形式が無効です。「役職:数」の形式で入力してください。"
						return ss, nil
					}
					roleName := common.Role(strings.TrimSpace(parts[0]))
					count, err := strconv.Atoi(strings.TrimSpace(parts[1]))
					if err != nil || count <= 0 {
						ss.errorMessage = fmt.Sprintf("役職「%s」の数が無効です。", roleName)
						return ss, nil
					}
					parsedRoles[roleName] = count
					totalRolesCount += count
				}

				if totalRolesCount != numPlayers {
					ss.errorMessage = fmt.Sprintf("役職の合計数 (%d) がプレイヤー数 (%d) と一致しません。", totalRolesCount, numPlayers)
					return ss, nil
				}

				var humanPlayerIDs []int
				if humanPlayersStr != "" {
					idStrs := strings.Split(humanPlayersStr, ",")
					for _, idStr := range idStrs {
						id, err := strconv.Atoi(strings.TrimSpace(idStr))
						if err != nil {
							ss.errorMessage = fmt.Sprintf("人間プレイヤーのIDが無効です: %s", idStr)
							return ss, nil
						}
						if id < 0 || id >= numPlayers {
							ss.errorMessage = fmt.Sprintf("人間プレイヤーのID %d は無効です。0から%dの範囲で入力してください。", id, numPlayers-1)
							return ss, nil
						}
						humanPlayerIDs = append(humanPlayerIDs, id)
					}
				}

				return ss, func() tea.Msg {
					return SetupCompleteMsg{NumPlayers: numPlayers, Roles: parsedRoles, HumanPlayerIDs: humanPlayerIDs}
				}
			} else { // Enter を押して次のフィールドに移動
				ss.focusedField++
				// if ss.focusedField > 2 { // ループさせる場合はコメントアウト
				// 	ss.focusedField = 0
				// }
				ss.updateInputs(msg) // フォーカスを更新
			}

		case tea.KeyTab, tea.KeyShiftTab:
			if msg.Type == tea.KeyTab {
				ss.focusedField++
			} else {
				ss.focusedField--
			}

			if ss.focusedField > 2 {
				ss.focusedField = 0
			} else if ss.focusedField < 0 {
				ss.focusedField = 2
			}
			ss.updateInputs(msg)
			return ss, textinput.Blink

		default:
			ss.updateInputs(msg)
		}

	default:
		ss.updateInputs(msg)
	}

	return ss, tea.Batch(cmds...)
}

// updateInputs は現在のフォーカスに基づいて入力モデルを更新します。
func (ss *SetupScreen) updateInputs(msg tea.Msg) {
	// var cmd tea.Cmd // updateInputsはcmdを返さないので不要
	switch ss.focusedField {
	case 0:
		ss.numPlayersInput.Focus()
		ss.roleInput.Blur()
		ss.humanPlayersInput.Blur()
		// ss.numPlayersInput, cmd = ss.numPlayersInput.Update(msg)
	case 1:
		ss.numPlayersInput.Blur()
		ss.roleInput.Focus()
		ss.humanPlayersInput.Blur()
		// ss.roleInput, cmd = ss.roleInput.Update(msg)
	case 2:
		ss.numPlayersInput.Blur()
		ss.roleInput.Blur()
		ss.humanPlayersInput.Focus()
		// ss.humanPlayersInput, cmd = ss.humanPlayersInput.Update(msg)
	}
	// 個々の入力フィールドのUpdateを呼び出す
	ss.numPlayersInput, _ = ss.numPlayersInput.Update(msg)
	ss.roleInput, _ = ss.roleInput.Update(msg)
	ss.humanPlayersInput, _ = ss.humanPlayersInput.Update(msg)
}

// View renders the SetupScreen UI.
func (ss SetupScreen) View() string {
	var body string
	if ss.errorMessage != "" {
		body += ui.ErrorStyle.Render(ss.errorMessage) + "\n\n" // Use ui.ErrorStyle
	}

	body += ui.TitleStyle.Render("ゲーム設定") + "\n\n"
	body += ui.NormalTextStyle.Render("プレイヤー数:") + "\n"
	body += ui.InputStyle.Render(ss.numPlayersInput.View()) + "\n\n"
	body += ui.NormalTextStyle.Render("役職 (例: Villager:5, Werewolf:2, Seer:1):") + "\n"
	body += ui.InputStyle.Render(ss.roleInput.View()) + "\n\n"
	body += ui.NormalTextStyle.Render("人間プレイヤーのID (カンマ区切り、例: 0,3):") + "\n"
	body += ui.InputStyle.Render(ss.humanPlayersInput.View()) + "\n\n"
	body += ui.HelpStyle.Render("Enter で次へ/送信, Tab/Shift+Tab でフィールド移動, Ctrl+C で終了")

	return lipgloss.NewStyle().Width(ss.width).Height(ss.height).Render(
		lipgloss.JoinVertical(lipgloss.Center,
			lipgloss.NewStyle().Align(lipgloss.Center).PaddingTop(1).Render(body),
			ui.StatusBarStyle.Render(fmt.Sprintf("フェーズ: セットアップ | 幅: %d, 高さ: %d", ss.width, ss.height)),
		),
	)
}

// GameScreen represents the main game state
type GameScreen struct {
	game   *game.Game // The main game state (nil if initialization failed)
	width  int
	height int

	initError string // initialization error to show in UI (if any)

	// AI/Human player tracking (orchestration layer)
	aiPlayers      map[int]*ai.AIPlayer // playerID -> AIPlayer
	humanPlayerIDs map[int]struct{}     // set of human player IDs

	// 人間プレイヤーの入力処理用
	humanPlayerActive          bool
	humanPlayerInput           textinput.Model
	humanPlayerCurrentAction   string   // one of HumanAction*
	humanPlayerID              int      // 現在入力中の人間プレイヤーのID
	humanPlayerOptions         []string // 選択肢の表示用 (例: "0: Player1", "1: Player2")
	humanPlayerLastProtectedID int      // 医者が人間プレイヤーの場合、前回の護衛対象

	pendingHumanRequests []MsgRequestHumanInput // 夜に必要な人間入力のキュー
	queuedNightDay       int                   // どの日のNight入力キューか（-1 で未作成）

	pendingDayRequests []MsgRequestHumanInput // 昼に任意で行う人間入力（発言/投票）のキュー
	queuedDay          int                   // どの日のDay入力キューか（-1 で未作成）
}

func NewGameScreen(numPlayers int, roles map[common.Role]int, humanPlayerIDs []int, width, height int) tea.Model {
	hpi := textinput.New()
	hpi.PromptStyle = ui.InputStyle
	hpi.TextStyle = ui.InputStyle

	makeErrorScreen := func(msg string) GameScreen {
		return GameScreen{
			game:                       nil,
			width:                      width,
			height:                     height,
			initError:                  msg,
			humanPlayerInput:           hpi,
			humanPlayerLastProtectedID: -1,
			queuedNightDay:             -1,
			queuedDay:                  -1,
		}
	}

	// Build human player ID set
	humanSet := make(map[int]struct{})
	for _, id := range humanPlayerIDs {
		humanSet[id] = struct{}{}
	}

	// API key is required only when AI players exist.
	aiPlayersExist := len(humanPlayerIDs) < numPlayers
	if aiPlayersExist && os.Getenv("GEMINI_API_KEY") == "" {
		return makeErrorScreen("AIプレイヤーを含める場合は GEMINI_API_KEY 環境変数を設定してください。")
	}

	g, err := game.NewGame(numPlayers, roles)
	if err != nil {
		return makeErrorScreen(fmt.Sprintf("ゲームの初期化に失敗しました: %v", err))
	}

	// Create AI players for non-human players
	aiPlayers := make(map[int]*ai.AIPlayer)
	for _, p := range g.Players {
		if _, isHuman := humanSet[p.ID]; !isHuman {
			ap, err := ai.NewAIPlayer(p.ID, p.Role, os.Getenv("GEMINI_API_KEY"))
			if err != nil {
				return makeErrorScreen(fmt.Sprintf("AIプレイヤーの作成に失敗しました: %v", err))
			}
			aiPlayers[p.ID] = ap
		}
	}

	return GameScreen{
		game:                       g,
		width:                      width,
		height:                     height,
		aiPlayers:                  aiPlayers,
		humanPlayerIDs:             humanSet,
		humanPlayerInput:           hpi,
		humanPlayerLastProtectedID: -1,
		queuedNightDay:             -1,
		queuedDay:                  -1,
	}
}

func (gs GameScreen) Init() tea.Cmd {
	return nil
}

// runAINightActions collects AI decisions for night actions and sets them on game state.
func (gs *GameScreen) runAINightActions() {
	if gs.game == nil {
		return
	}
	aliveInfo := gs.game.AlivePlayersInfo()

	// Werewolf AI votes
	werewolfVotes := make(map[int]int)
	for id, ap := range gs.aiPlayers {
		p := gs.game.Players[id]
		if p.Status != common.Alive || p.Role != common.Werewolf {
			continue
		}
		victimID, err := ap.DecideWerewolfAttack(aliveInfo)
		if err != nil {
			gs.game.AddGameLog(fmt.Sprintf("人狼AI %s の襲撃決定でエラー: %v", p.Name, err))
			continue
		}
		if victimID != -1 {
			werewolfVotes[victimID]++
		}
	}
	// Resolve werewolf consensus (if no human werewolf already set victims)
	if len(gs.game.WerewolfVictims) == 0 && len(werewolfVotes) > 0 {
		maxVotes := -1
		var candidates []int
		for playerID, votes := range werewolfVotes {
			if votes > maxVotes {
				maxVotes = votes
				candidates = []int{playerID}
			} else if votes == maxVotes {
				candidates = append(candidates, playerID)
			}
		}
		if len(candidates) > 0 {
			gs.game.WerewolfVictims = []int{candidates[rand.Intn(len(candidates))]}
		}
	}

	// Doctor AI
	for id, ap := range gs.aiPlayers {
		p := gs.game.Players[id]
		if p.Status != common.Alive || p.Role != common.Doctor {
			continue
		}
		if gs.game.DoctorProtectedID != -1 {
			break // already set by human
		}
		protectedID, err := ap.DecideDoctorProtection(aliveInfo, gs.game.LastDoctorProtectedID)
		if err != nil {
			gs.game.AddGameLog(fmt.Sprintf("医者AI %s の護衛決定でエラー: %v", p.Name, err))
		} else if protectedID != -1 {
			gs.game.DoctorProtectedID = protectedID
			gs.game.LastDoctorProtectedID = protectedID
		}
	}

	// Seer AI
	for id, ap := range gs.aiPlayers {
		p := gs.game.Players[id]
		if p.Status != common.Alive || p.Role != common.Seer {
			continue
		}
		if gs.game.SeerInvestigatedID != -1 {
			break // already set by human
		}
		investigatedID, err := ap.DecideSeerInvestigation(aliveInfo)
		if err != nil {
			gs.game.AddGameLog(fmt.Sprintf("占い師AI %s の調査決定でエラー: %v", p.Name, err))
		} else if investigatedID != -1 {
			gs.game.SeerInvestigatedID = investigatedID
		}
	}
}

// runAIDayActions collects AI discussions and votes, sets them on game state.
func (gs *GameScreen) runAIDayActions() {
	if gs.game == nil {
		return
	}
	aliveInfo := gs.game.AlivePlayersInfo()

	// AI Discussions
	for id, ap := range gs.aiPlayers {
		p := gs.game.Players[id]
		if p.Status != common.Alive {
			continue
		}
		discussion, err := ap.GenerateDiscussion(gs.game.Day, aliveInfo)
		if err != nil {
			gs.game.AddGameLog(fmt.Sprintf("%s AIエラー（議論中）: %v", p.Name, err))
		} else {
			gs.game.AddGameLog(discussion)
		}
	}

	// AI Votes
	for id, ap := range gs.aiPlayers {
		p := gs.game.Players[id]
		if p.Status != common.Alive {
			continue
		}
		targetID, err := ap.DecideVote(aliveInfo)
		if err != nil {
			gs.game.AddGameLog(fmt.Sprintf("%s AIエラー（投票中）: %v", p.Name, err))
			continue
		}
		if targetID != -1 {
			gs.game.Players[id].VoteTargetID = targetID
		}
	}
}

func (gs GameScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	// If game failed to initialize, only allow quitting.
	if gs.game == nil {
		if key, ok := msg.(tea.KeyMsg); ok {
			switch key.Type {
			case tea.KeyCtrlC:
				return gs, tea.Quit
			}
		}
		return gs, nil
	}

	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case MsgRequestHumanInput:
		gs.humanPlayerID = msg.PlayerID
		gs.humanPlayerCurrentAction = msg.ActionType
		gs.humanPlayerOptions = msg.Options
		gs.humanPlayerLastProtectedID = msg.LastProtectedID

		gs.humanPlayerActive = true
		gs.humanPlayerInput.Focus()
		return gs, textinput.Blink

	case MsgHumanActionComplete:
		applyHumanAction(gs.game, msg)

		// 次の入力要求
		if gs.game.Phase == game.PhaseNight {
			if len(gs.pendingHumanRequests) > 0 {
				next := gs.pendingHumanRequests[0]
				gs.pendingHumanRequests = gs.pendingHumanRequests[1:]
				return gs, func() tea.Msg { return next }
			}
			// 人間入力完了 → AI夜行動 → フェーズ進行
			gs.runAINightActions()
			gs.game.AdvancePhase()
			return gs, nil
		}

		if gs.game.Phase == game.PhaseDay {
			if len(gs.pendingDayRequests) > 0 {
				next := gs.pendingDayRequests[0]
				gs.pendingDayRequests = gs.pendingDayRequests[1:]
				return gs, func() tea.Msg { return next }
			}
			// 人間入力完了 → AI昼行動 → フェーズ進行
			gs.runAIDayActions()
			gs.game.AdvancePhase()
			return gs, nil
		}

		return gs, nil
	}

	if gs.humanPlayerActive {
		// 人間プレイヤーの入力処理
		var inputCmd tea.Cmd
		gs.humanPlayerInput, inputCmd = gs.humanPlayerInput.Update(msg)
		cmds = append(cmds, inputCmd)

		if key, ok := msg.(tea.KeyMsg); ok {
			switch key.Type {
			case tea.KeyEnter:
				inputValue := gs.humanPlayerInput.Value()
				gs.humanPlayerInput.SetValue("")

				targetID, discussionText, skipped, err := parseHumanInput(gs.humanPlayerCurrentAction, inputValue)
				if err != nil {
					gs.game.AddGameLog(fmt.Sprintf("プレイヤー %d (人間) の入力が無効です: %v", gs.humanPlayerID, err))
					return gs, nil
				}

				gs.humanPlayerInput.Blur()
				gs.humanPlayerActive = false

				return gs, func() tea.Msg {
					return MsgHumanActionComplete{
						PlayerID:       gs.humanPlayerID,
						ActionType:     gs.humanPlayerCurrentAction,
						TargetID:       targetID,
						DiscussionText: discussionText,
						Skipped:        skipped,
					}
				}

			case tea.KeyCtrlC:
				return gs, tea.Quit
			}
		}
		return gs, tea.Batch(cmds...)
	}

	// 人間プレイヤーがアクティブでない場合の通常の処理
	if key, ok := msg.(tea.KeyMsg); ok {
		switch key.Type {
		case tea.KeyCtrlC:
			return gs, tea.Quit
		case tea.KeySpace: // Advance phase on Spacebar press
			// Night フェーズでは、人間入力が必要なら先に入力を要求する
			if gs.game.Phase == game.PhaseNight {
				if gs.queuedNightDay != gs.game.Day {
					gs.pendingHumanRequests = buildNightHumanRequests(gs.game, gs.humanPlayerIDs, nil)
					gs.queuedNightDay = gs.game.Day
				}
				if len(gs.pendingHumanRequests) > 0 {
					next := gs.pendingHumanRequests[0]
					gs.pendingHumanRequests = gs.pendingHumanRequests[1:]
					return gs, func() tea.Msg { return next }
				}
			}

			// Day フェーズでは、任意の「発言/投票」を先に（スキップ可）
			if gs.game.Phase == game.PhaseDay {
				if gs.queuedDay != gs.game.Day {
					gs.pendingDayRequests = buildDayHumanRequests(gs.game, gs.humanPlayerIDs)
					gs.queuedDay = gs.game.Day
				}
				if len(gs.pendingDayRequests) > 0 {
					next := gs.pendingDayRequests[0]
					gs.pendingDayRequests = gs.pendingDayRequests[1:]
					return gs, func() tea.Msg { return next }
				}
			}

			// 人間入力がない or 完了 → AI行動 → フェーズ進行
			if gs.game.Phase == game.PhaseNight {
				gs.runAINightActions()
			} else if gs.game.Phase == game.PhaseDay {
				gs.runAIDayActions()
			}
			gs.game.AdvancePhase()

			// Night に入った直後は、必要なら人間入力を開始する
			if gs.game.Phase == game.PhaseNight {
				gs.pendingHumanRequests = buildNightHumanRequests(gs.game, gs.humanPlayerIDs, nil)
				gs.queuedNightDay = gs.game.Day
				if len(gs.pendingHumanRequests) > 0 {
					next := gs.pendingHumanRequests[0]
					gs.pendingHumanRequests = gs.pendingHumanRequests[1:]
					return gs, func() tea.Msg { return next }
				}
			}

			return gs, nil
		}
	}
	return gs, nil
}

func (gs GameScreen) View() string {
	if gs.game == nil {
		err := gs.initError
		if err == "" {
			err = "ゲームの初期化に失敗しました。"
		}
		return lipgloss.JoinVertical(lipgloss.Center,
			ui.TitleStyle.Render("初期化エラー"),
			ui.ErrorStyle.Render(err),
			"",
			ui.NormalTextStyle.Render("Ctrl+C で終了します。"),
		)
	}

	if gs.game.Phase == game.PhaseEnd {
		var gameOverDetails []string
		gameOverDetails = append(gameOverDetails, ui.TitleStyle.Render("ゲーム終了！"))
		gameOverDetails = append(gameOverDetails, ui.NormalTextStyle.Render(fmt.Sprintf("%s の勝利！", gs.game.WinningFaction)))
		gameOverDetails = append(gameOverDetails, "") // 空行

		gameOverDetails = append(gameOverDetails, ui.NormalTextStyle.Render("--- 最終結果 ---"))
		for _, p := range gs.game.Players {
			status := "生存"
			if p.Status == common.Dead {
				status = "死亡"
			}
			gameOverDetails = append(gameOverDetails, ui.NormalTextStyle.Render(fmt.Sprintf("%s (役職: %s, 状態: %s)", p.Name, p.Role, status)))
		}
		gameOverDetails = append(gameOverDetails, "") // 空行
		gameOverDetails = append(gameOverDetails, ui.NormalTextStyle.Render("Ctrl+C で終了します。"))

		return lipgloss.JoinVertical(lipgloss.Center, gameOverDetails...)
	}

	// 人間プレイヤーの入力がアクティブな場合
	if gs.humanPlayerActive {
		actionLabel := humanActionLabel(gs.humanPlayerCurrentAction)

		promptText := fmt.Sprintf("プレイヤー %d (%s) として、%s の対象IDを入力してください（空Enterでスキップ可）:", gs.humanPlayerID, gs.game.Players[gs.humanPlayerID].Role, actionLabel)
		if gs.humanPlayerCurrentAction == HumanActionDiscuss {
			promptText = fmt.Sprintf("プレイヤー %d (%s) として発言を入力してください（空Enterでスキップ可）:", gs.humanPlayerID, gs.game.Players[gs.humanPlayerID].Role)
		}

		choices := strings.Join(gs.humanPlayerOptions, "\n")
		
		return lipgloss.JoinVertical(lipgloss.Center,
			ui.TitleStyle.Render("人間プレイヤーのアクション"),
			ui.NormalTextStyle.Render(promptText),
			ui.NormalTextStyle.Render(choices),
			gs.humanPlayerInput.View(),
			ui.HelpStyle.Render("Enter で確定, Ctrl+C で終了"),
		)
	}

	// Build a string for alive players
	var alivePlayers []string
	for _, p := range gs.game.Players {
		if p.Status == common.Alive { // Use common.Alive
			alivePlayers = append(alivePlayers, fmt.Sprintf("%s (%s)", p.Name, p.Role))
		}
	}
	playersList := "生存プレイヤー: " + strings.Join(alivePlayers, ", ")

	// Display game log, showing up to last 10 entries for example
	logDisplay := ""
	logLength := len(gs.game.GameLog)
	start := 0
	if logLength > 10 { // Show only last 10 entries
		start = logLength - 10
	}
	for i := start; i < logLength; i++ {
		logDisplay += ui.NormalTextStyle.Render(gs.game.GameLog[i]) + "\n" // Use ui.NormalTextStyle
	}
	if logDisplay != "" {
		logDisplay = lipgloss.NewStyle().Border(lipgloss.NormalBorder()).Padding(1, 1).Render(logDisplay)
	}

	return lipgloss.JoinVertical(lipgloss.Center,
		ui.TitleStyle.Render("人狼ゲーム - "+string(gs.game.Phase)),               // Use ui.TitleStyle
		ui.NormalTextStyle.Render(fmt.Sprintf("日目: %d", gs.game.Day)),               // Use ui.NormalTextStyle
		ui.NormalTextStyle.Render(playersList),                                       // Use ui.NormalTextStyle
		lipgloss.NewStyle().Width(gs.width-2).Height(gs.height/2).Render(logDisplay), // Adjust height for log
		ui.NormalTextStyle.Render("スペースキーでフェーズを進める, Ctrl+C で終了。"),   // Use ui.NormalTextStyle
	)
}

// --- Main function ---

func main() {
	m := Model{
		gamePhase:       "Setup",
		gameInitialized: false,
	}

	p := tea.NewProgram(m, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "エラーが発生しました: %v\n", err)
		os.Exit(1)
	}
}
