package content

import "fmt"

type Commission struct {
	ID          string   `json:"id"`
	Title       string   `json:"title"`
	Route       string   `json:"route"`
	Level       int      `json:"level"`
	Skill       string   `json:"skill"`
	Goal        int64    `json:"goal"`
	ItemID      string   `json:"item_id,omitempty"`
	ActionIDs   []string `json:"action_ids"`
	Cultivation int64    `json:"cultivation"`
	Reputation  int64    `json:"reputation"`
}

func commissions(c Catalog) []Commission {
	out := make([]Commission, 0, 56)
	rewards := []int64{2, 5, 10, 20, 40, 80, 160}
	byID := map[string]Action{}
	for _, a := range c.Actions {
		byID[a.ID] = a
	}
	for i, level := range []int{1, 10, 20, 35, 50, 65, 80} {
		for _, prefix := range []string{"herb", "wood", "ore", "beast", "alchemy", "talisman", "cooking"} {
			a := byID[fmt.Sprintf("%s_%d", prefix, level)]
			multiplier, goal := int64(1), int64(24)
			if a.Kind == "craft" {
				multiplier, goal = 2, 6
			}
			out = append(out, Commission{ID: "delivery_" + a.ID, Title: "交付" + c.Items[a.Output].Name, Route: a.Kind, Level: level, Skill: a.Skill, Goal: goal, ItemID: a.Output, ActionIDs: []string{a.ID}, Cultivation: rewards[i] * multiplier, Reputation: int64(i+1) * multiplier})
		}
		hunt := Commission{ID: fmt.Sprintf("hunt_%d", level), Title: fmt.Sprintf("山海讨伐 · %d级档", level), Route: "hunt", Level: level, Skill: "combat", Goal: 10, Cultivation: rewards[i] * 3, Reputation: int64(i+1) * 3}
		for _, a := range c.Actions {
			if a.Kind == "combat" && a.Level == level {
				hunt.ActionIDs = append(hunt.ActionIDs, a.ID)
			}
		}
		out = append(out, hunt)
	}
	return out
}
