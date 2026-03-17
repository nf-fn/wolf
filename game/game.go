package game

import (
	"fmt"
	"math/rand"

	"github.com/nobuyuki/werewolf-ai-cli/pkg/common"
)

// Player represents a participant in the game.
type Player struct {
	ID           int
	Name         string
	Role         common.Role
	Status       common.PlayerStatus
	VoteTargetID int // For voting phase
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
func NewGame(numPlayers int, roleCounts map[common.Role]int) (*Game, error) {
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
	availableRoles := make([]common.Role, 0, numPlayers)
	for role, count := range roleCounts {
		for i := 0; i < count; i++ {
			availableRoles = append(availableRoles, role)
		}
	}

	rand.Shuffle(len(availableRoles), func(i, j int) {
		availableRoles[i], availableRoles[j] = availableRoles[j], availableRoles[i]
	})

	for i := 0; i < numPlayers; i++ {
		players[i] = Player{
			ID:           i,
			Name:         fmt.Sprintf("Player%d", i+1),
			Role:         availableRoles[i],
			Status:       common.Alive,
			VoteTargetID: -1,
		}
	}

	game := &Game{
		Players:         players,
		Phase:           PhaseDay,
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

// AlivePlayersInfo returns simplified info for all alive players.
func (g *Game) AlivePlayersInfo() []common.PlayerInfo {
	var info []common.PlayerInfo
	for _, p := range g.Players {
		if p.Status == common.Alive {
			info = append(info, common.PlayerInfo{
				ID: p.ID, Name: p.Name, Role: p.Role, Status: p.Status,
			})
		}
	}
	return info
}

// ProcessNightActions applies night actions that have been set on the game state.
//
// The orchestration layer (UI) is responsible for collecting all decisions
// (from AI and human players) and setting WerewolfVictims, DoctorProtectedID,
// and SeerInvestigatedID before calling this method.
func (g *Game) ProcessNightActions() {
	// If investigation target is present but result isn't, compute result from current player roles.
	if g.SeerInvestigatedID != -1 && g.SeerInvestigationResult == "" {
		for _, p := range g.Players {
			if p.ID == g.SeerInvestigatedID {
				g.SeerInvestigationResult = p.Role
				g.AddGameLog(fmt.Sprintf("占い師はプレイヤー %d を調査し、その役職が %s であることを発見しました。", g.SeerInvestigatedID, p.Role))
				break
			}
		}
	}

	// Determine the actual night death
	if len(g.WerewolfVictims) > 0 {
		victimID := g.WerewolfVictims[0]
		if victimID != g.DoctorProtectedID {
			for i := range g.Players {
				if g.Players[i].ID == victimID {
					g.Players[i].Status = common.Dead
					g.AddGameLog(fmt.Sprintf("夜 %d: %s は殺されました。", g.Day, g.Players[i].Name))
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

// ProcessDayActions processes day actions based on pre-set state.
//
// The orchestration layer (UI) is responsible for collecting all discussions
// and votes (VoteTargetID on each Player) before calling this method.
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

	g.LynchedPlayerID = -1

	g.AddGameLog("昼 " + fmt.Sprintf("%d", g.Day) + " が始まります。")
	if nightVictimName != "" {
		g.AddGameLog(nightVictimName + " は昨夜殺されました。")
	} else {
		g.AddGameLog("昨夜誰も死にませんでした。")
	}
	g.AddGameLog("プレイヤーは誰が人狼であるかについて議論します。")

	// Count votes from VoteTargetID (set by orchestration layer for both AI and human)
	voteCounts := make(map[int]int)
	var alivePlayers []Player
	for _, p := range g.Players {
		if p.Status == common.Alive {
			alivePlayers = append(alivePlayers, p)
		}
	}

	if len(alivePlayers) > 0 {
		g.AddGameLog("プレイヤーは投票を開始します...")
		for _, voter := range alivePlayers {
			if voter.VoteTargetID >= 0 {
				voteCounts[voter.VoteTargetID]++
				targetName := fmt.Sprintf("Player%d", voter.VoteTargetID+1)
				for _, p := range g.Players {
					if p.ID == voter.VoteTargetID {
						targetName = p.Name
						break
					}
				}
				g.AddGameLog(fmt.Sprintf("%s は %s に投票しました。", voter.Name, targetName))
			}
		}

		// Clear per-day vote state
		for i := range g.Players {
			g.Players[i].VoteTargetID = -1
		}

		// Determine lynched player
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
