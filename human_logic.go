package main

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"

	"github.com/nobuyuki/werewolf-ai-cli/game"
	"github.com/nobuyuki/werewolf-ai-cli/pkg/common"
)

func humanActionLabel(action string) string {
	switch action {
	case HumanActionAttack:
		return "襲撃"
	case HumanActionProtect:
		return "護衛"
	case HumanActionInvestigate:
		return "調査"
	case HumanActionVote:
		return "投票"
	case HumanActionDiscuss:
		return "発言"
	default:
		return action
	}
}

func parseHumanInput(action string, raw string) (targetID int, discussion string, skipped bool, err error) {
	input := strings.TrimSpace(raw)
	if input == "" {
		return -1, "", true, nil
	}

	switch action {
	case HumanActionAttack, HumanActionProtect, HumanActionInvestigate, HumanActionVote:
		id, convErr := strconv.Atoi(input)
		if convErr != nil {
			return -1, "", false, fmt.Errorf("invalid numeric input: %q", input)
		}
		return id, "", false, nil
	case HumanActionDiscuss:
		return -1, input, false, nil
	default:
		return -1, "", false, fmt.Errorf("unknown human action: %q", action)
	}
}

func applyHumanAction(g *game.Game, msg MsgHumanActionComplete) {
	player := &g.Players[msg.PlayerID]

	switch msg.ActionType {
	case HumanActionAttack:
		if !msg.Skipped && msg.TargetID >= 0 {
			g.WerewolfVictims = []int{msg.TargetID}
			g.AddGameLog(fmt.Sprintf("%s (人間) はプレイヤー %d を襲撃対象に選びました。", player.Name, msg.TargetID))
		} else {
			g.AddGameLog(fmt.Sprintf("%s (人間) は襲撃をスキップしました。", player.Name))
		}
	case HumanActionProtect:
		if !msg.Skipped && msg.TargetID >= 0 {
			g.DoctorProtectedID = msg.TargetID
			g.LastDoctorProtectedID = msg.TargetID
			g.AddGameLog(fmt.Sprintf("%s (人間) はプレイヤー %d を護衛しました。", player.Name, msg.TargetID))
		} else {
			g.AddGameLog(fmt.Sprintf("%s (人間) は護衛をスキップしました。", player.Name))
		}
	case HumanActionInvestigate:
		if !msg.Skipped && msg.TargetID >= 0 {
			g.SeerInvestigatedID = msg.TargetID
			g.AddGameLog(fmt.Sprintf("%s (人間) はプレイヤー %d を調査しました。", player.Name, msg.TargetID))
		} else {
			g.AddGameLog(fmt.Sprintf("%s (人間) は調査をスキップしました。", player.Name))
		}
	case HumanActionVote:
		if !msg.Skipped && msg.TargetID >= 0 {
			player.VoteTargetID = msg.TargetID
			g.AddGameLog(fmt.Sprintf("%s (人間) はプレイヤー %d に投票しました。", player.Name, msg.TargetID))
		} else {
			g.AddGameLog(fmt.Sprintf("%s (人間) は投票をスキップしました。", player.Name))
		}
	case HumanActionDiscuss:
		if !msg.Skipped && strings.TrimSpace(msg.DiscussionText) != "" {
			g.AddGameLog(fmt.Sprintf("%s (人間) の発言: %s", player.Name, msg.DiscussionText))
		} else {
			g.AddGameLog(fmt.Sprintf("%s (人間) は発言をスキップしました。", player.Name))
		}
	default:
		g.AddGameLog(fmt.Sprintf("未知の人間プレイヤーアクション: %s", msg.ActionType))
	}
}

func buildNightHumanRequests(g *game.Game, humanPlayerIDs map[int]struct{}, rng *rand.Rand) []MsgRequestHumanInput {
	reqs := []MsgRequestHumanInput{}

	aliveIDs := make([]int, 0, len(g.Players))
	for _, p := range g.Players {
		if p.Status == common.Alive {
			aliveIDs = append(aliveIDs, p.ID)
		}
	}

	for _, p := range g.Players {
		if p.Status != common.Alive {
			continue
		}
		if _, isHuman := humanPlayerIDs[p.ID]; !isHuman {
			continue
		}
		switch p.Role {
		case common.Werewolf:
			options := []string{}
			for _, id := range aliveIDs {
				if g.Players[id].Role != common.Werewolf {
					options = append(options, fmt.Sprintf("%d: %s", id, g.Players[id].Name))
				}
			}
			reqs = append(reqs, MsgRequestHumanInput{PlayerID: p.ID, ActionType: HumanActionAttack, Options: options, LastProtectedID: -1})
		case common.Doctor:
			options := []string{}
			for _, id := range aliveIDs {
				options = append(options, fmt.Sprintf("%d: %s", id, g.Players[id].Name))
			}
			reqs = append(reqs, MsgRequestHumanInput{PlayerID: p.ID, ActionType: HumanActionProtect, Options: options, LastProtectedID: g.LastDoctorProtectedID})
		case common.Seer:
			options := []string{}
			for _, id := range aliveIDs {
				if id == p.ID {
					continue
				}
				options = append(options, fmt.Sprintf("%d: %s", id, g.Players[id].Name))
			}
			reqs = append(reqs, MsgRequestHumanInput{PlayerID: p.ID, ActionType: HumanActionInvestigate, Options: options, LastProtectedID: -1})
		}
	}

	if len(reqs) > 1 {
		if rng != nil {
			rng.Shuffle(len(reqs), func(i, j int) { reqs[i], reqs[j] = reqs[j], reqs[i] })
		} else {
			rand.Shuffle(len(reqs), func(i, j int) { reqs[i], reqs[j] = reqs[j], reqs[i] })
		}
	}
	return reqs
}

func buildDayHumanRequests(g *game.Game, humanPlayerIDs map[int]struct{}) []MsgRequestHumanInput {
	reqs := []MsgRequestHumanInput{}

	aliveIDs := make([]int, 0, len(g.Players))
	for _, p := range g.Players {
		if p.Status == common.Alive {
			aliveIDs = append(aliveIDs, p.ID)
		}
	}

	for _, p := range g.Players {
		if p.Status != common.Alive {
			continue
		}
		if _, isHuman := humanPlayerIDs[p.ID]; !isHuman {
			continue
		}
		reqs = append(reqs, MsgRequestHumanInput{PlayerID: p.ID, ActionType: HumanActionDiscuss, Options: nil, LastProtectedID: -1})

		options := []string{}
		for _, id := range aliveIDs {
			if id == p.ID {
				continue
			}
			options = append(options, fmt.Sprintf("%d: %s", id, g.Players[id].Name))
		}
		reqs = append(reqs, MsgRequestHumanInput{PlayerID: p.ID, ActionType: HumanActionVote, Options: options, LastProtectedID: -1})
	}
	return reqs
}
