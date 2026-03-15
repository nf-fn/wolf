package game

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/nobuyuki/werewolf-ai-cli/ai"
	"github.com/nobuyuki/werewolf-ai-cli/pkg/common" // Import common package
)

// Player represents a participant in the game.
type Player struct {
	ID           int
	Name         string
	Role         common.Role         // Use common.Role
	Status       common.PlayerStatus // Use common.PlayerStatus
	IsAI         bool                // true if controlled by AI
	AI           *ai.AIPlayer        // Reference to AIPlayer for AI-controlled players
	VoteTargetID int                 // For voting phase
	// Add other role-specific fields as needed
}

// GamePhase represents the current phase of the game.
type GamePhase string

const (
	PhaseSetup GamePhase = "Setup"
	PhaseDay   GamePhase = "Day"
	PhaseNight GamePhase = "Night"
	PhaseEnd   GamePhase = "End"
)

// Game represents the overall state of the Werewolf game.
type Game struct {
	Players                 []Player
	Phase                   GamePhase
	Day                     int
	WerewolfVictims         []int       // Player IDs of those attacked by werewolves
	LynchedPlayerID         int         // Player ID of the player lynched by villagers
	SeerInvestigatedID      int         // Player ID investigated by Seer
	SeerInvestigationResult common.Role // Result of Seer's investigation - Use common.Role
	DoctorProtectedID       int         // Player ID protected by Doctor
	LastDoctorProtectedID   int         // 医者が前回護衛したプレイヤーのID (-1で初期化)
	WinningFaction          string      // "Villagers" or "Werewolves"
	GameLog                 []string    // Log of game events for display
}

// NewGame initializes a new game with players and roles.
func NewGame(numPlayers int, roleCounts map[common.Role]int, humanPlayerIDs []int, apiKey string) (*Game, error) { // Use common.Role
	if numPlayers <= 0 {
		return nil, fmt.Errorf("プレイヤーの人数は正の数でなければなりません")
	}

	totalRoles := 0
	for _, count := range roleCounts {
		totalRoles += count
	}

	if totalRoles != numPlayers {
		return nil, fmt.Errorf("役職の総数 (%d) がプレイヤーの人数 (%d) と一致しません", totalRoles, numPlayers)
	}

	players := make([]Player, numPlayers)
	availableRoles := make([]common.Role, 0, numPlayers) // Use common.Role
	for role, count := range roleCounts {
		for i := 0; i < count; i++ {
			availableRoles = append(availableRoles, role)
		}
	}

	// Shuffle roles to assign randomly
	rand.Seed(time.Now().UnixNano()) // Initialize random seed
	rand.Shuffle(len(availableRoles), func(i, j int) {
		availableRoles[i], availableRoles[j] = availableRoles[j], availableRoles[i]
	})

	// humanPlayerIDsをマップに変換して効率的に参照できるようにする
	isHuman := make(map[int]bool)
	for _, id := range humanPlayerIDs {
		isHuman[id] = true
	}

	for i := 0; i < numPlayers; i++ {
		playerIsAI := !isHuman[i]
		var aiPlayer *ai.AIPlayer
		var err error

		if playerIsAI {
			aiPlayer, err = ai.NewAIPlayer(i, availableRoles[i], apiKey)
			if err != nil {
				return nil, fmt.Errorf("AIプレイヤーの作成に失敗しました: %w", err)
			}
		}

		players[i] = Player{
			ID:           i,
			Name:         fmt.Sprintf("Player%d", i+1), // Player1, Player2, etc.
			Role:         availableRoles[i],
			Status:       common.Alive, // Use common.Alive
			IsAI:         playerIsAI,
			AI:           aiPlayer,
			VoteTargetID: -1,
		}
	}

	game := &Game{
		Players:         players,
		Phase:           PhaseDay, // Start after setup // Keep as GamePhase
		Day:             1,
		WerewolfVictims: []int{},
		LynchedPlayerID: -1,
		WinningFaction:  "",
	}
	return game, nil
}

// AddGameLog appends a message to the game log.
func (g *Game) AddGameLog(message string) {
	g.GameLog = append(g.GameLog, message)
}

// ProcessNightActions processes all night actions for the current phase.
//
// Note: This package is UI-independent; any human-player input should be collected by the UI layer
// and applied to the game state before/after calling phase-advancement methods.
func (g *Game) ProcessNightActions() {
	var werewolves []Player
	var seers []Player
	var doctors []Player
	var alivePlayersInfo []common.PlayerInfo // Simplified info for AI

	for _, p := range g.Players {
		if p.Status == common.Alive {
			alivePlayersInfo = append(alivePlayersInfo, common.PlayerInfo{
				ID: p.ID, Name: p.Name, Role: p.Role, Status: p.Status,
			})
			switch p.Role {
			case common.Werewolf:
				werewolves = append(werewolves, p)
			case common.Seer:
				seers = append(seers, p)
			case common.Doctor:
				doctors = append(doctors, p)
			}
		}
	}

	// Werewolves choose a victim
	// If the UI layer already provided a victim selection (e.g. human werewolf), don't overwrite it here.
	if len(g.WerewolfVictims) == 0 && len(werewolves) > 0 {
		werewolfVotes := make(map[int]int) // PlayerID -> VoteCount
		for _, w := range werewolves {
			if w.IsAI && w.AI != nil {
				victimID, err := w.AI.DecideWerewolfAttack(alivePlayersInfo)
				if err != nil {
					g.AddGameLog(fmt.Sprintf("人狼AI %s の襲撃決定でエラー: %v。この人狼は今回は襲撃に参加しません。", w.Name, err))
					continue
				}
				if victimID != -1 {
					werewolfVotes[victimID]++
				}
			}
		}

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
			// 同点の場合はランダムに1人選ぶ
			victimID := candidates[rand.Intn(len(candidates))]
			g.WerewolfVictims = []int{victimID}
		}
	}

	// Doctor chooses someone to protect
	// If the UI layer already provided protection (e.g. human doctor), don't overwrite it here.
	if g.DoctorProtectedID == -1 && len(doctors) > 0 {
		d := doctors[0]
		if d.IsAI && d.AI != nil {
			protectedID, err := d.AI.DecideDoctorProtection(alivePlayersInfo, g.LastDoctorProtectedID) // Pass PlayerInfo and LastDoctorProtectedID
			if err != nil {
				g.AddGameLog(fmt.Sprintf("医者AI %d の護衛決定でエラー: %v。この医者は今回は護衛に参加しません。", d.AI.PlayerID, err))
			} else if protectedID != -1 {
				g.DoctorProtectedID = protectedID
				g.LastDoctorProtectedID = protectedID // Update last protected ID
			}
		}
		// Human Doctor: UI layer should collect input and set DoctorProtectedID.
	}

	// Seer chooses someone to investigate
	// If the UI layer already provided investigation (e.g. human seer), don't overwrite it here.
	if g.SeerInvestigatedID == -1 && len(seers) > 0 {
		s := seers[0]
		if s.IsAI && s.AI != nil {
			investigatedID, err := s.AI.DecideSeerInvestigation(alivePlayersInfo)
			if err != nil {
				g.AddGameLog(fmt.Sprintf("占い師AI %d の調査決定でエラー: %v。この占い師は今回は調査に参加しません。", s.AI.PlayerID, err))
			} else if investigatedID != -1 {
				g.SeerInvestigatedID = investigatedID
				for _, p := range g.Players {
					if p.ID == investigatedID {
						g.SeerInvestigationResult = p.Role
						g.AddGameLog(fmt.Sprintf("占い師はプレイヤー %d を調査し、その役職が %s であることを発見しました。", investigatedID, p.Role))
						break
					}
				}
			}
		}
		// Human Seer: UI layer should collect input and set SeerInvestigatedID / result.
	}

	// If investigation target is present but result isn't, compute result from current player roles.
	if g.SeerInvestigatedID != -1 && g.SeerInvestigationResult == "" {
		for _, p := range g.Players {
			if p.ID == g.SeerInvestigatedID {
				g.SeerInvestigationResult = p.Role
				break
			}
		}
	}

	// Determine the actual night death
	if len(g.WerewolfVictims) > 0 {
		victimID := g.WerewolfVictims[0] // Assuming one victim for now
		if victimID != g.DoctorProtectedID {
			for i := range g.Players {
				if g.Players[i].ID == victimID {
					g.Players[i].Status = common.Dead
					g.AddGameLog(fmt.Sprintf("夜 %d: %s は殺されました。", g.Day, g.Players[i].Name)) // Added log
					break
				}
			}
		}
	}
}

// CheckWinConditions checks if the game has ended and determines the winner.
func (g *Game) CheckWinConditions() bool {
	if g.Phase == PhaseEnd {
		return true // Already ended
	}

	numWerewolves := 0
	numVillagers := 0 // Includes roles like Seer, Doctor, etc.
	numAlivePlayers := 0

	for _, p := range g.Players {
		if p.Status == common.Alive { // Use common.Alive
			numAlivePlayers++
			switch p.Role {
			case common.Werewolf: // Use common.Werewolf
				numWerewolves++
			default: // common.Villager, common.Seer, common.Doctor, etc.
				numVillagers++
			}
		}
	}

	// Win condition 1: Werewolves eliminate all villagers
	if numWerewolves > 0 && numVillagers == 0 {
		g.WinningFaction = "Werewolves"
		g.Phase = PhaseEnd
		return true
	}

	// Win condition 2: Villagers eliminate all werewolves
	if numWerewolves == 0 && numAlivePlayers > 0 {
		g.WinningFaction = "Villagers"
		g.Phase = PhaseEnd
		return true
	}

	// Game continues if neither condition is met
	return false
}

// ProcessDayActions processes all day actions, including discussions and voting.
func (g *Game) ProcessDayActions() {
	// Announce night's victim
	var nightVictimName string
	if len(g.WerewolfVictims) > 0 {
		victimID := g.WerewolfVictims[0]
		if victimID != g.DoctorProtectedID {
			for _, p := range g.Players {
				if p.ID == victimID {
					nightVictimName = p.Name
					break
				}
			}
		}
	}

	g.LynchedPlayerID = -1 // Reset lynched player

	g.AddGameLog("昼 " + fmt.Sprintf("%d", g.Day) + " が始まります。")
	if nightVictimName != "" {
		g.AddGameLog(nightVictimName + " は昨夜殺されました。")
	} else {
		g.AddGameLog("昨夜誰も死にませんでした。")
	}
	g.AddGameLog("プレイヤーは誰が人狼であるかについて議論します。")

	// AI Discussion
	var alivePlayers []Player
	var alivePlayersInfo []common.PlayerInfo
	for _, p := range g.Players {
		if p.Status == common.Alive {
			alivePlayers = append(alivePlayers, p)
			alivePlayersInfo = append(alivePlayersInfo, common.PlayerInfo{
				ID: p.ID, Name: p.Name, Role: p.Role, Status: p.Status,
			})
		}
	}

	for _, p := range alivePlayers {
		if p.IsAI && p.AI != nil { // AIプレイヤーのみ議論を生成
			discussion, err := p.AI.GenerateDiscussion(g.Day, alivePlayersInfo)
			if err != nil {
				g.AddGameLog(fmt.Sprintf("%s AIエラー（議論中）: %v。ダミーの発言を生成します。", p.Name, err))
			} else {
				g.AddGameLog(discussion)
			}
		}
		// 人間プレイヤーの発言は UI 層が GameLog に追記する（スキップ可）。
	}

	// Voting Mechanism (using AI for voting)
	voteCounts := make(map[int]int) // PlayerID -> VoteCount
	if len(alivePlayers) > 0 {
		g.AddGameLog("プレイヤーは投票を開始します...")
		for _, voter := range alivePlayers {
			if voter.IsAI && voter.AI != nil { // AIプレイヤーのみ投票
				targetID, err := voter.AI.DecideVote(alivePlayersInfo)
				if err != nil {
					g.AddGameLog(fmt.Sprintf("%s AIエラー（投票中）: %v。フォールバックとしてランダムなターゲットを選択します。", voter.Name, err))
					continue
				}
				if targetID != -1 {
					voteCounts[targetID]++
					targetName := fmt.Sprintf("Player%d", targetID+1) // Default if target not found
					for _, p := range g.Players {                     // Find target name
						if p.ID == targetID {
							targetName = p.Name
							break
						}
					}
					g.AddGameLog(fmt.Sprintf("%s は %s に投票しました。", voter.Name, targetName))
				}
				continue
			}

			// 人間プレイヤーの投票は UI 層が voter.VoteTargetID に反映する（スキップ可）。
			if voter.VoteTargetID >= 0 {
				targetID := voter.VoteTargetID
				voteCounts[targetID]++

				targetName := fmt.Sprintf("Player%d", targetID+1)
				for _, p := range g.Players {
					if p.ID == targetID {
						targetName = p.Name
						break
					}
				}
				g.AddGameLog(fmt.Sprintf("%s は %s に投票しました。", voter.Name, targetName))
			}
		}

		// Determine lynched player

		// Clear per-day vote state
		for i := range g.Players {
			g.Players[i].VoteTargetID = -1
		}
		maxVotes := -1
		var candidates []int
		for playerID, votes := range voteCounts {
			if votes > maxVotes {
				maxVotes = votes
				candidates = []int{playerID}
			} else if votes == maxVotes {
				candidates = append(candidates, playerID)
			}
		}

		if len(candidates) > 1 {
			// 同点の場合、候補者の中からランダムに一人を選ぶ
			lynchedPlayerID := candidates[rand.Intn(len(candidates))]
			g.LynchedPlayerID = lynchedPlayerID
			for i := range g.Players {
				if g.Players[i].ID == lynchedPlayerID {
					g.Players[i].Status = common.Dead
					g.AddGameLog(fmt.Sprintf("投票が同数でしたが、%s がランダムに選ばれてリンチされました。", g.Players[i].Name))
					break
				}
			}
		} else if len(candidates) == 1 {
			lynchedPlayerID := candidates[0]
			g.LynchedPlayerID = lynchedPlayerID
			for i := range g.Players {
				if g.Players[i].ID == lynchedPlayerID {
					g.Players[i].Status = common.Dead
					g.AddGameLog(fmt.Sprintf("%s はリンチされました。", g.Players[i].Name))
					break
				}
			}
		} else {
			g.AddGameLog("投票がありませんでした。今日は誰もリンチされません。")
		}
	}
}

// AdvancePhase advances the game to the next phase.
func (g *Game) AdvancePhase() {
	if g.CheckWinConditions() {
		g.Phase = PhaseEnd
		return
	}

	switch g.Phase {
	case PhaseSetup:
		g.Phase = PhaseNight // After setup, it's always Night 1
		g.Day = 1
		return
	case PhaseNight:
		g.ProcessNightActions() // Process night actions
		g.Phase = PhaseDay
		return
	case PhaseDay:
		g.ProcessDayActions() // Process day actions
		g.Day++               // Increment day count for the next day phase
		g.Phase = PhaseNight

		// Reset per-night action inputs/outputs when entering the Night phase.
		g.WerewolfVictims = []int{}
		g.DoctorProtectedID = -1
		g.SeerInvestigatedID = -1
		g.SeerInvestigationResult = ""

		return
	case PhaseEnd:
		// Game is already over
		return
	}

	// Re-check win conditions after phase advance
	g.CheckWinConditions()
}
