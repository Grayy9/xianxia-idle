package realm

import (
	"errors"
	"fmt"
	"math"
	"xianxia-idle/internal/content"
)

type JourneyStatus struct {
	Progress int  `json:"progress"`
	Ready    bool `json:"ready"`
	Claimed  bool `json:"claimed"`
}

func JourneyStatuses(p *State) map[string]JourneyStatus {
	statuses := make(map[string]JourneyStatus, len(Catalog.Journeys))
	for _, j := range Catalog.Journeys {
		statuses[j.ID] = journeyStatus(p, j)
	}
	return statuses
}

func journeyStatus(p *State, j content.Journey) JourneyStatus {
	status := JourneyStatus{Claimed: p.JourneyClaims[j.ID]}
	if j.Route == "boss" {
		if p.BossWins[j.Zone] {
			status.Progress = 1
		}
	} else {
		for _, id := range j.ActionIDs {
			status.Progress += min(j.Goal-status.Progress, max(0, p.Completed[id]))
		}
	}
	status.Ready = status.Progress >= j.Goal && !status.Claimed
	return status
}

func claimJourney(p *State, id string) error {
	for _, j := range Catalog.Journeys {
		if j.ID != id {
			continue
		}
		status := journeyStatus(p, j)
		if status.Claimed {
			return errors.New("该历程奖励已领取")
		}
		if !status.Ready {
			return errors.New("历程目标尚未达成")
		}
		if p.Stones > math.MaxInt64-j.RewardStones || p.Cultivation > math.MaxInt64-j.RewardCultivation {
			return errors.New("资源已达上限，暂不能领取")
		}
		if p.JourneyClaims == nil {
			p.JourneyClaims = map[string]bool{}
		}
		p.JourneyClaims[j.ID] = true
		p.Stones += j.RewardStones
		p.Cultivation += j.RewardCultivation
		log(p, fmt.Sprintf("历程达成：%s · 灵石 +%d · 修为 +%d", j.Title, j.RewardStones, j.RewardCultivation))
		return nil
	}
	return Invalid
}
