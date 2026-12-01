package content

import "fmt"

type Trial struct {
	ID                string   `json:"id"`
	Title             string   `json:"title"`
	Level             int      `json:"level"`
	ActionIDs         []string `json:"action_ids"`
	RewardStones      int64    `json:"reward_stones"`
	RewardCultivation int64    `json:"reward_cultivation"`
}

type TrialVow struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	NoPotion    bool   `json:"no_potion"`
	NoTalisman  bool   `json:"no_talisman"`
}

func trialVows() []TrialVow {
	return []TrialVow{
		{ID: "", Title: "常规三阵", Description: "按原规则使用灵膳、开场符箓与低灵力药水。每档首次常规通关后可领取一次首通奖励。"},
		{ID: "no_potion", Title: "守元", Description: "禁止低灵力自动药水；开场符箓、灵膳和功法照常生效。通关留印，不发资源。", NoPotion: true},
		{ID: "no_talisman", Title: "禁符", Description: "禁止全部开场符箓；低灵力药水、灵膳和功法照常生效。通关留印，不发资源。", NoTalisman: true},
		{ID: "no_potion_talisman", Title: "双戒", Description: "同时禁止低灵力自动药水与全部开场符箓；灵膳和功法照常生效。通关留印，不发资源。", NoPotion: true, NoTalisman: true},
	}
}

func trials() []Trial {
	out := make([]Trial, 0, 7)
	for i, level := range []int{1, 10, 20, 35, 50, 65, 80} {
		out = append(out, Trial{ID: fmt.Sprintf("trial_%d", level), Title: fmt.Sprintf("问道三阵 · %d级档", level), Level: level, ActionIDs: []string{fmt.Sprintf("combat_%d_1", level), fmt.Sprintf("combat_%d_3", level), fmt.Sprintf("boss_%d", level)}, RewardStones: []int64{10, 25, 50, 100, 200, 400, 800}[i], RewardCultivation: []int64{5, 20, 60, 160, 400, 1000, 2400}[i]})
	}
	return out
}
