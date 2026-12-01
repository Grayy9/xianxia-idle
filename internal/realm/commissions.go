package realm

import (
	"errors"
	"fmt"
	"math"
	"time"
	"xianxia-idle/internal/content"
)

const commissionInterval = 8 * time.Hour

type CommissionSlot struct {
	ID       string           `json:"id"`
	OfferID  string           `json:"offer_id,omitempty"`
	Baseline map[string]int64 `json:"baseline,omitempty"`
}

type CommissionBoard struct {
	Slots      [3]CommissionSlot `json:"slots"`
	NextAt     time.Time         `json:"next_at,omitzero"`
	Serial     uint64            `json:"serial"`
	Reputation int64             `json:"reputation"`
}

type CommissionSlotStatus struct {
	ID       string `json:"id"`
	OfferID  string `json:"offer_id,omitempty"`
	Progress int64  `json:"progress"`
	Ready    bool   `json:"ready"`
}

type CommissionView struct {
	Slots      []CommissionSlotStatus `json:"slots"`
	NextAt     time.Time              `json:"next_at,omitzero"`
	Reputation int64                  `json:"reputation"`
	Title      string                 `json:"title"`
	NextTitle  string                 `json:"next_title,omitempty"`
	NextGoal   int64                  `json:"next_goal,omitempty"`
}

func newCommissionSlot(b *CommissionBoard) CommissionSlot {
	b.Serial++
	return CommissionSlot{ID: fmt.Sprintf("commission-%d", b.Serial)}
}

func refreshCommissions(p *State, now time.Time) {
	if now.Before(p.Last) {
		now = p.Last
	}
	if p.CommissionBoard == nil {
		p.CommissionBoard = &CommissionBoard{}
		for i := range p.CommissionBoard.Slots {
			p.CommissionBoard.Slots[i] = newCommissionSlot(p.CommissionBoard)
		}
		return
	}
	b := p.CommissionBoard
	for !b.NextAt.IsZero() && !now.Before(b.NextAt) {
		for i, s := range b.Slots {
			if s.ID == "" {
				b.Slots[i] = newCommissionSlot(b)
				break
			}
		}
		b.NextAt = b.NextAt.Add(commissionInterval)
		full := true
		for _, s := range b.Slots {
			if s.ID == "" {
				full = false
			}
		}
		if full {
			b.NextAt = time.Time{}
		}
	}
}

func commissionOffer(id string) (content.Commission, bool) {
	for _, o := range Catalog.Commissions {
		if o.ID == id {
			return o, true
		}
	}
	return content.Commission{}, false
}

func commissionProgress(p *State, s CommissionSlot, o content.Commission) int64 {
	if o.Route != "hunt" {
		return min(o.Goal, max(int64(0), p.Inventory[o.ItemID]))
	}
	var progress int64
	for _, id := range o.ActionIDs {
		current, baseline := p.CombatWins[id], s.Baseline[id]
		if current > baseline {
			progress += min(o.Goal-progress, current-max(int64(0), baseline))
		}
	}
	return progress
}

func CommissionStatuses(p *State) CommissionView {
	v := CommissionView{Slots: []CommissionSlotStatus{}, Title: "初入山门"}
	if p.CommissionBoard == nil {
		return v
	}
	b := p.CommissionBoard
	v.NextAt = b.NextAt
	v.Reputation = b.Reputation
	for _, t := range []struct {
		goal  int64
		title string
	}{{10, "宗门新秀"}, {50, "山门执事"}, {150, "云游护法"}, {500, "仙门砥柱"}} {
		if b.Reputation >= t.goal {
			v.Title = t.title
		} else {
			v.NextTitle = t.title
			v.NextGoal = t.goal
			break
		}
	}
	for _, s := range b.Slots {
		status := CommissionSlotStatus{ID: s.ID, OfferID: s.OfferID}
		if o, ok := commissionOffer(s.OfferID); ok {
			status.Progress = commissionProgress(p, s, o)
			status.Ready = status.Progress >= o.Goal
		}
		v.Slots = append(v.Slots, status)
	}
	return v
}

func commandCommission(p *State, c Cmd, now time.Time) error {
	b := p.CommissionBoard
	if b == nil || c.CommissionID == "" {
		return Invalid
	}
	index := -1
	for i, s := range b.Slots {
		if s.ID == c.CommissionID {
			index = i
			break
		}
	}
	if index < 0 {
		return errors.New("委托槽已变化，请重新选择")
	}
	s := &b.Slots[index]
	if c.Type == "commission_accept" {
		if s.OfferID != "" {
			return errors.New("该槽已有委托")
		}
		o, ok := commissionOffer(c.OfferID)
		if !ok {
			return Invalid
		}
		if o.Route != "hunt" && p.Skills[o.Skill].Level < o.Level {
			return errors.New("对应技艺尚未达到委托档位")
		}
		for _, other := range b.Slots {
			if other.OfferID == o.ID {
				return errors.New("同一委托已在进行中")
			}
		}
		s.OfferID = o.ID
		if o.Route == "hunt" {
			s.Baseline = map[string]int64{}
			for _, id := range o.ActionIDs {
				s.Baseline[id] = max(int64(0), p.CombatWins[id])
			}
		}
		log(p, "接取宗门委托："+o.Title)
		return nil
	}
	o, ok := commissionOffer(s.OfferID)
	if !ok {
		return errors.New("该槽尚未接取委托")
	}
	if c.Type == "commission_claim" {
		if commissionProgress(p, *s, o) < o.Goal {
			return errors.New("委托尚未达成，交付物或胜场不足")
		}
		if p.Cultivation > math.MaxInt64-o.Cultivation || b.Reputation > math.MaxInt64-o.Reputation {
			return errors.New("资源已达上限，暂不能完成委托")
		}
		if o.ItemID != "" {
			p.Inventory[o.ItemID] -= o.Goal
		}
		p.Cultivation += o.Cultivation
		b.Reputation += o.Reputation
		log(p, fmt.Sprintf("完成委托：%s · 声望 +%d · 修为 +%d", o.Title, o.Reputation, o.Cultivation))
	} else if c.Type == "commission_abandon" {
		log(p, "放弃宗门委托："+o.Title)
	} else {
		return Invalid
	}
	*s = CommissionSlot{}
	if b.NextAt.IsZero() {
		b.NextAt = now.Add(commissionInterval)
	}
	return nil
}
