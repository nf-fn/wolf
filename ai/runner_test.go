package ai

import (
	"testing"

	"github.com/nobuyuki/werewolf-ai-cli/pkg/common"
)

func TestDecideWerewolfAttack_UsesInjectedRunner(t *testing.T) {
	ap := &AIPlayer{
		PlayerID: 0,
		Role:     common.Werewolf,
		runner: func(prompt string) (string, error) {
			return "TARGET_ID:1", nil
		},
	}

	alive := []common.PlayerInfo{
		{ID: 0, Name: "W", Role: common.Werewolf, Status: common.Alive},
		{ID: 1, Name: "V", Role: common.Villager, Status: common.Alive},
		{ID: 2, Name: "S", Role: common.Seer, Status: common.Alive},
	}

	id, err := ap.DecideWerewolfAttack(alive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != 1 {
		t.Fatalf("expected 1, got %d", id)
	}
}

func TestDecideSeerInvestigation_UsesInjectedRunner(t *testing.T) {
	ap := &AIPlayer{
		PlayerID: 0,
		Role:     common.Seer,
		runner: func(prompt string) (string, error) {
			return "TARGET_ID:2", nil
		},
	}

	alive := []common.PlayerInfo{
		{ID: 0, Name: "S", Role: common.Seer, Status: common.Alive},
		{ID: 1, Name: "V", Role: common.Villager, Status: common.Alive},
		{ID: 2, Name: "W", Role: common.Werewolf, Status: common.Alive},
	}

	id, err := ap.DecideSeerInvestigation(alive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != 2 {
		t.Fatalf("expected 2, got %d", id)
	}
}

func TestDecideVote_UsesInjectedRunner(t *testing.T) {
	ap := &AIPlayer{
		PlayerID: 0,
		Role:     common.Villager,
		runner: func(prompt string) (string, error) {
			return "VOTE_ID:2", nil
		},
	}

	alive := []common.PlayerInfo{
		{ID: 0, Name: "P0", Role: common.Villager, Status: common.Alive},
		{ID: 1, Name: "P1", Role: common.Villager, Status: common.Alive},
		{ID: 2, Name: "P2", Role: common.Werewolf, Status: common.Alive},
	}

	id, err := ap.DecideVote(alive)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if id != 2 {
		t.Fatalf("expected 2, got %d", id)
	}
}
