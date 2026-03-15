package game

import (
	"math/rand"
	"testing"

	"github.com/nobuyuki/werewolf-ai-cli/pkg/common"
)

func TestNewGame_RejectsZeroPlayers(t *testing.T) {
	_, err := NewGame(0, map[common.Role]int{common.Villager: 0}, []int{}, "")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func TestNewGame_RejectsRoleCountMismatch(t *testing.T) {
	_, err := NewGame(3, map[common.Role]int{common.Villager: 2}, []int{0, 1, 2}, "")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
}

func TestNewGame_AllHuman_NoAIRequired(t *testing.T) {
	g, err := NewGame(
		3,
		map[common.Role]int{common.Villager: 2, common.Werewolf: 1},
		[]int{0, 1, 2},
		"",
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(g.Players) != 3 {
		t.Fatalf("expected 3 players, got %d", len(g.Players))
	}
	for _, p := range g.Players {
		if p.Status != common.Alive {
			t.Fatalf("expected Alive, got %s", p.Status)
		}
		if p.IsAI {
			t.Fatalf("expected human player (IsAI=false), got IsAI=true for player %d", p.ID)
		}
		if p.AI != nil {
			t.Fatalf("expected nil AI for human player %d", p.ID)
		}
	}
}

func TestCheckWinConditions_WerewolvesWinWhenNoVillagersAlive(t *testing.T) {
	g := &Game{
		Players: []Player{
			{ID: 0, Role: common.Werewolf, Status: common.Alive},
			{ID: 1, Role: common.Werewolf, Status: common.Alive},
		},
		Phase: PhaseDay,
		Day:   1,
	}

	ended := g.CheckWinConditions()
	if !ended {
		t.Fatalf("expected game to end")
	}
	if g.Phase != PhaseEnd {
		t.Fatalf("expected PhaseEnd, got %s", g.Phase)
	}
	if g.WinningFaction != "Werewolves" {
		t.Fatalf("expected Werewolves to win, got %q", g.WinningFaction)
	}
}

func TestCheckWinConditions_VillagersWinWhenNoWerewolvesAlive(t *testing.T) {
	g := &Game{
		Players: []Player{
			{ID: 0, Role: common.Villager, Status: common.Alive},
			{ID: 1, Role: common.Werewolf, Status: common.Dead},
		},
		Phase: PhaseDay,
		Day:   1,
	}

	ended := g.CheckWinConditions()
	if !ended {
		t.Fatalf("expected game to end")
	}
	if g.Phase != PhaseEnd {
		t.Fatalf("expected PhaseEnd, got %s", g.Phase)
	}
	if g.WinningFaction != "Villagers" {
		t.Fatalf("expected Villagers to win, got %q", g.WinningFaction)
	}
}

func TestProcessDayActions_ConsumesHumanVotes(t *testing.T) {
	g := &Game{
		Players: []Player{
			{ID: 0, Name: "P0", Role: common.Villager, Status: common.Alive, IsAI: false, VoteTargetID: 1},
			{ID: 1, Name: "P1", Role: common.Werewolf, Status: common.Alive, IsAI: false, VoteTargetID: 1},
			{ID: 2, Name: "P2", Role: common.Villager, Status: common.Alive, IsAI: false, VoteTargetID: -1},
		},
		Phase: PhaseDay,
		Day:   1,
	}

	g.ProcessDayActions()
	if g.LynchedPlayerID != 1 {
		t.Fatalf("expected player 1 to be lynched, got %d", g.LynchedPlayerID)
	}
	if g.Players[1].Status != common.Dead {
		t.Fatalf("expected player 1 to be dead, got %s", g.Players[1].Status)
	}
	// votes cleared
	for i, p := range g.Players {
		if p.VoteTargetID != -1 {
			t.Fatalf("expected VoteTargetID reset to -1 for player %d, got %d", i, p.VoteTargetID)
		}
	}
}

func TestProcessNightActions_DoctorProtectionPreventsDeath(t *testing.T) {
	g := &Game{
		Players: []Player{
			{ID: 0, Name: "W", Role: common.Werewolf, Status: common.Alive, IsAI: false},
			{ID: 1, Name: "D", Role: common.Doctor, Status: common.Alive, IsAI: false},
			{ID: 2, Name: "V", Role: common.Villager, Status: common.Alive, IsAI: false},
		},
		Phase:             PhaseNight,
		Day:               1,
		WerewolfVictims:   []int{2},
		DoctorProtectedID: 2,
	}

	g.ProcessNightActions()
	if g.Players[2].Status != common.Alive {
		t.Fatalf("expected protected victim to remain alive, got %s", g.Players[2].Status)
	}
}

func TestProcessNightActions_UnprotectedVictimDies(t *testing.T) {
	g := &Game{
		Players: []Player{
			{ID: 0, Name: "W", Role: common.Werewolf, Status: common.Alive, IsAI: false},
			{ID: 1, Name: "V", Role: common.Villager, Status: common.Alive, IsAI: false},
		},
		Phase:           PhaseNight,
		Day:             1,
		WerewolfVictims: []int{1},
		// DoctorProtectedID default 0 (not protected); set explicitly to avoid accidental match
		DoctorProtectedID: -1,
	}

	g.ProcessNightActions()
	if g.Players[1].Status != common.Dead {
		t.Fatalf("expected victim to die, got %s", g.Players[1].Status)
	}
}

func TestProcessNightActions_FillsSeerInvestigationResultIfMissing(t *testing.T) {
	g := &Game{
		Players: []Player{
			{ID: 0, Name: "S", Role: common.Seer, Status: common.Alive, IsAI: false},
			{ID: 1, Name: "W", Role: common.Werewolf, Status: common.Alive, IsAI: false},
			{ID: 2, Name: "V", Role: common.Villager, Status: common.Alive, IsAI: false},
		},
		Phase:                 PhaseNight,
		Day:                   1,
		SeerInvestigatedID:     1,
		SeerInvestigationResult: "", // missing
		DoctorProtectedID:      -1,
	}

	g.ProcessNightActions()
	if g.SeerInvestigationResult != common.Werewolf {
		t.Fatalf("expected SeerInvestigationResult=%s, got %s", common.Werewolf, g.SeerInvestigationResult)
	}
}

func TestProcessDayActions_NoVotesNoLynch(t *testing.T) {
	g := &Game{
		Players: []Player{
			{ID: 0, Name: "P0", Role: common.Villager, Status: common.Alive, IsAI: false, VoteTargetID: -1},
			{ID: 1, Name: "P1", Role: common.Werewolf, Status: common.Alive, IsAI: false, VoteTargetID: -1},
			{ID: 2, Name: "P2", Role: common.Villager, Status: common.Alive, IsAI: false, VoteTargetID: -1},
		},
		Phase: PhaseDay,
		Day:   1,
	}

	g.ProcessDayActions()
	if g.LynchedPlayerID != -1 {
		t.Fatalf("expected no lynch (LynchedPlayerID=-1), got %d", g.LynchedPlayerID)
	}
	for _, p := range g.Players {
		if p.Status != common.Alive {
			t.Fatalf("expected all alive, but player %d is %s", p.ID, p.Status)
		}
	}
}

func TestProcessDayActions_TieLynchPicksCandidate(t *testing.T) {
	rand.Seed(1)
	g := &Game{
		Players: []Player{
			{ID: 0, Name: "P0", Role: common.Villager, Status: common.Alive, IsAI: false, VoteTargetID: 1},
			{ID: 1, Name: "P1", Role: common.Villager, Status: common.Alive, IsAI: false, VoteTargetID: 2},
			{ID: 2, Name: "P2", Role: common.Villager, Status: common.Alive, IsAI: false, VoteTargetID: 1},
			{ID: 3, Name: "P3", Role: common.Werewolf, Status: common.Alive, IsAI: false, VoteTargetID: 2},
		},
		Phase: PhaseDay,
		Day:   1,
	}

	g.ProcessDayActions()
	if g.LynchedPlayerID != 1 && g.LynchedPlayerID != 2 {
		t.Fatalf("expected lynch to pick candidate 1 or 2, got %d", g.LynchedPlayerID)
	}
	if g.Players[g.LynchedPlayerID].Status != common.Dead {
		t.Fatalf("expected lynched player to be dead")
	}
}

func TestAdvancePhase_DayToNightResetsNightFields(t *testing.T) {
	g := &Game{
		Players: []Player{
			{ID: 0, Name: "P0", Role: common.Villager, Status: common.Alive, IsAI: false, VoteTargetID: -1},
			{ID: 1, Name: "P1", Role: common.Werewolf, Status: common.Alive, IsAI: false, VoteTargetID: -1},
		},
		Phase:               PhaseDay,
		Day:                 1,
		WerewolfVictims:     []int{0},
		DoctorProtectedID:   0,
		SeerInvestigatedID:  1,
		SeerInvestigationResult: common.Werewolf,
	}

	g.AdvancePhase()
	if g.Phase != PhaseNight {
		t.Fatalf("expected PhaseNight, got %s", g.Phase)
	}
	if len(g.WerewolfVictims) != 0 {
		t.Fatalf("expected WerewolfVictims reset, got %v", g.WerewolfVictims)
	}
	if g.DoctorProtectedID != -1 {
		t.Fatalf("expected DoctorProtectedID=-1, got %d", g.DoctorProtectedID)
	}
	if g.SeerInvestigatedID != -1 {
		t.Fatalf("expected SeerInvestigatedID=-1, got %d", g.SeerInvestigatedID)
	}
	if g.SeerInvestigationResult != "" {
		t.Fatalf("expected SeerInvestigationResult reset, got %s", g.SeerInvestigationResult)
	}
}

func TestAdvancePhase_NightToDayRunsWithoutAI(t *testing.T) {
	g := &Game{
		Players: []Player{
			{ID: 0, Name: "W", Role: common.Werewolf, Status: common.Alive, IsAI: false},
			{ID: 1, Name: "V", Role: common.Villager, Status: common.Alive, IsAI: false},
		},
		Phase:             PhaseNight,
		Day:               1,
		DoctorProtectedID: -1,
	}

	g.AdvancePhase()
	if g.Phase != PhaseDay {
		t.Fatalf("expected PhaseDay, got %s", g.Phase)
	}
}
