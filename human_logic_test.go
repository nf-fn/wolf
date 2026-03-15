package main

import (
	"math/rand"
	"testing"

	"github.com/nobuyuki/werewolf-ai-cli/game"
	"github.com/nobuyuki/werewolf-ai-cli/pkg/common"
)

func TestHumanActionLabel(t *testing.T) {
	if got := humanActionLabel(HumanActionAttack); got != "襲撃" {
		t.Fatalf("expected 襲撃, got %q", got)
	}
	if got := humanActionLabel("unknown"); got != "unknown" {
		t.Fatalf("expected passthrough, got %q", got)
	}
}

func TestParseHumanInput_Skip(t *testing.T) {
	id, disc, skipped, err := parseHumanInput(HumanActionVote, "  ")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if !skipped || id != -1 || disc != "" {
		t.Fatalf("unexpected result: id=%d disc=%q skipped=%v", id, disc, skipped)
	}
}

func TestParseHumanInput_TargetID(t *testing.T) {
	id, disc, skipped, err := parseHumanInput(HumanActionProtect, "2")
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if skipped || disc != "" || id != 2 {
		t.Fatalf("unexpected result: id=%d disc=%q skipped=%v", id, disc, skipped)
	}
}

func TestApplyHumanAction_VoteSetsVoteTargetID(t *testing.T) {
	g := &game.Game{
		Players: []game.Player{
			{ID: 0, Name: "P0", Role: common.Villager, Status: common.Alive, VoteTargetID: -1},
			{ID: 1, Name: "P1", Role: common.Werewolf, Status: common.Alive, VoteTargetID: -1},
		},
		Phase: game.PhaseDay,
		Day:   1,
	}

	applyHumanAction(g, MsgHumanActionComplete{PlayerID: 0, ActionType: HumanActionVote, TargetID: 1, Skipped: false})
	if g.Players[0].VoteTargetID != 1 {
		t.Fatalf("expected VoteTargetID=1, got %d", g.Players[0].VoteTargetID)
	}
	if len(g.GameLog) == 0 {
		t.Fatalf("expected log entry")
	}
}

func TestBuildNightHumanRequests_OptionsExcludeWerewolves(t *testing.T) {
	g := &game.Game{
		Players: []game.Player{
			{ID: 0, Name: "W0", Role: common.Werewolf, Status: common.Alive},
			{ID: 1, Name: "V1", Role: common.Villager, Status: common.Alive},
			{ID: 2, Name: "W2", Role: common.Werewolf, Status: common.Alive},
		},
		Phase: game.PhaseNight,
		Day:   1,
	}

	humanIDs := map[int]struct{}{0: {}, 1: {}, 2: {}}
	rng := rand.New(rand.NewSource(1))
	reqs := buildNightHumanRequests(g, humanIDs, rng)
	if len(reqs) == 0 {
		t.Fatalf("expected requests")
	}
	// Find attack request(s)
	for _, r := range reqs {
		if r.ActionType != HumanActionAttack {
			continue
		}
		for _, opt := range r.Options {
			if opt == "0: W0" || opt == "2: W2" {
				t.Fatalf("werewolf should not be a target option: %q", opt)
			}
		}
	}
}

func TestBuildDayHumanRequests_IncludesDiscussAndVoteForEachHuman(t *testing.T) {
	g := &game.Game{
		Players: []game.Player{
			{ID: 0, Name: "H0", Role: common.Villager, Status: common.Alive},
			{ID: 1, Name: "AI1", Role: common.Villager, Status: common.Alive},
			{ID: 2, Name: "H2", Role: common.Werewolf, Status: common.Alive},
		},
		Phase: game.PhaseDay,
		Day:   1,
	}

	humanIDs := map[int]struct{}{0: {}, 2: {}}
	reqs := buildDayHumanRequests(g, humanIDs)
	// two humans => 4 requests (discuss+vote each)
	if len(reqs) != 4 {
		t.Fatalf("expected 4 requests, got %d", len(reqs))
	}
	for i := 0; i < len(reqs); i += 2 {
		if reqs[i].ActionType != HumanActionDiscuss {
			t.Fatalf("expected discuss at %d, got %s", i, reqs[i].ActionType)
		}
		if reqs[i+1].ActionType != HumanActionVote {
			t.Fatalf("expected vote at %d, got %s", i+1, reqs[i+1].ActionType)
		}
	}
}
