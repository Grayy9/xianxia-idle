package realm

import (
	"errors"
	"fmt"
	"sort"
	"xianxia-idle/internal/content"
)

type Homestead struct {
	Ranks  map[string]int `json:"ranks"`
	Active string         `json:"active"`
}

type FacilityStatus struct {
	Rank          int    `json:"rank"`
	XPPercent     int    `json:"xp_percent"`
	Active        bool   `json:"active"`
	CanUpgrade    bool   `json:"can_upgrade"`
	UpgradeReason string `json:"upgrade_reason"`
	CanFocus      bool   `json:"can_focus"`
	FocusReason   string `json:"focus_reason"`
}

type HomesteadView struct {
	Active     string                    `json:"active"`
	CanClear   bool                      `json:"can_clear"`
	Facilities map[string]FacilityStatus `json:"facilities"`
}

func facilityByID(id string) (content.Facility, bool) {
	for _, f := range Catalog.Facilities {
		if f.ID == id {
			return f, true
		}
	}
	return content.Facility{}, false
}

func homesteadRank(p *State, id string) int {
	if p.Homestead == nil {
		return 0
	}
	return p.Homestead.Ranks[id]
}

func homesteadIdle(p *State) bool { return p.Current == nil && len(p.Queue) == 0 }

func facilityUpgradeCheck(p *State, f content.Facility) (content.FacilityUpgrade, string) {
	rank := homesteadRank(p, f.ID)
	if rank < 0 || rank >= len(f.Upgrades) {
		return content.FacilityUpgrade{}, "设施已满级"
	}
	u := f.Upgrades[rank]
	if !homesteadIdle(p) {
		return u, "请先结束当前行动并清空队列，再营造或切换研习"
	}
	if p.Skills[f.Skill].Level < u.Level {
		return u, fmt.Sprintf("对应采集技艺需要达到%d级", u.Level)
	}
	if p.Stones < u.Stones {
		return u, fmt.Sprintf("灵石不足，还需%d", u.Stones-p.Stones)
	}
	ids := make([]string, 0, len(u.Inputs))
	for id := range u.Inputs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if p.Inventory[id] < u.Inputs[id] {
			return u, "材料不足：" + Catalog.Items[id].Name
		}
	}
	return u, ""
}

func facilityFocusReason(p *State, id string) string {
	if !homesteadIdle(p) {
		return "请先结束当前行动并清空队列，再营造或切换研习"
	}
	if homesteadRank(p, id) < 1 {
		return "请先建造该设施"
	}
	if p.Homestead.Active == id {
		return "当前已启用该研习"
	}
	return ""
}

func HomesteadStatuses(p *State) HomesteadView {
	v := HomesteadView{Facilities: map[string]FacilityStatus{}}
	if p.Homestead != nil {
		v.Active = p.Homestead.Active
	}
	v.CanClear = v.Active != "" && homesteadIdle(p)
	for _, f := range Catalog.Facilities {
		rank := homesteadRank(p, f.ID)
		_, reason := facilityUpgradeCheck(p, f)
		focus := facilityFocusReason(p, f.ID)
		percent := 0
		if rank > 0 && rank <= len(f.Upgrades) {
			percent = f.Upgrades[rank-1].XPPercent
		}
		v.Facilities[f.ID] = FacilityStatus{Rank: rank, XPPercent: percent, Active: v.Active == f.ID, CanUpgrade: reason == "", UpgradeReason: reason, CanFocus: focus == "", FocusReason: focus}
	}
	return v
}

func commandHomestead(p *State, c Cmd) error {
	if c.Type == "homestead_focus" && c.FacilityID == "" {
		if !homesteadIdle(p) || p.Homestead == nil || p.Homestead.Active == "" {
			return errors.New("当前行动或研习状态不允许暂停")
		}
		p.Homestead.Active = ""
		log(p, "已暂停洞府研习，设施等级保留")
		return nil
	}
	f, ok := facilityByID(c.FacilityID)
	if !ok {
		return Invalid
	}
	if c.Type == "homestead_upgrade" {
		rank := homesteadRank(p, f.ID)
		if c.ExpectedRank == nil || *c.ExpectedRank != rank {
			return errors.New("设施等级已变化，请核对新费用后重试")
		}
		u, reason := facilityUpgradeCheck(p, f)
		if reason != "" {
			return errors.New(reason)
		}
		if p.Homestead == nil {
			p.Homestead = &Homestead{Ranks: map[string]int{}}
		}
		if p.Homestead.Ranks == nil {
			p.Homestead.Ranks = map[string]int{}
		}
		p.Stones -= u.Stones
		for id, n := range u.Inputs {
			p.Inventory[id] -= n
		}
		p.Homestead.Ranks[f.ID] = u.Rank
		log(p, fmt.Sprintf("%s营造至%d级 · 对应采集研习经验+%d%%，启用后生效", f.Title, u.Rank, u.XPPercent))
		return nil
	}
	if c.Type == "homestead_focus" {
		if reason := facilityFocusReason(p, f.ID); reason != "" {
			return errors.New(reason)
		}
		p.Homestead.Active = f.ID
		log(p, "启用洞府研习："+f.Title)
		return nil
	}
	return Invalid
}

func homesteadXPBonus(p *State, a content.Action) float64 {
	if p.Homestead == nil || a.Kind != "gather" {
		return 0
	}
	f, ok := facilityByID(p.Homestead.Active)
	if !ok || f.Skill != a.Skill {
		return 0
	}
	rank := homesteadRank(p, f.ID)
	if rank < 1 || rank > len(f.Upgrades) {
		return 0
	}
	return float64(f.Upgrades[rank-1].XPPercent) / 100
}
