package content

import "fmt"

type Journey struct {
	ID                string   `json:"id"`
	Title             string   `json:"title"`
	Description       string   `json:"description"`
	Route             string   `json:"route"`
	Level             int      `json:"level"`
	Goal              int      `json:"goal"`
	ActionIDs         []string `json:"action_ids,omitempty"`
	Zone              string   `json:"zone,omitempty"`
	RewardStones      int64    `json:"reward_stones"`
	RewardCultivation int64    `json:"reward_cultivation"`
}

func journeys(c Catalog) []Journey {
	out := make([]Journey, 0, 21)
	levels := []int{1, 10, 20, 35, 50, 65, 80}
	cultivation := []int64{5, 20, 60, 160, 400, 1000, 2400}
	for routeIndex, route := range []struct {
		id, title, description string
		goal                   int
		stones                 []int64
	}{
		{"gather", "采集研习", "同档任意采集成功20轮，四种采集技艺的完成轮数可合并。", 20, []int64{10, 25, 50, 100, 200, 400, 800}},
		{"craft", "匠心制作", "同档任意制作成功10轮；购买、点化和祭炼不计入。", 10, []int64{15, 40, 80, 160, 320, 640, 1280}},
		{"boss", "山海历练", "取得对应区域首领首胜；先在该区域取得十场普通胜利。", 1, []int64{30, 75, 150, 300, 600, 1200, 2400}},
	} {
		for i, level := range levels {
			j := Journey{ID: fmt.Sprintf("%s_%d", route.id, level), Title: fmt.Sprintf("%s · %d级档", route.title, level), Description: route.description, Route: route.id, Level: level, Goal: route.goal, RewardStones: route.stones[i], RewardCultivation: cultivation[i] * int64(routeIndex+1)}
			for _, a := range c.Actions {
				if a.Level == level && a.Kind == route.id {
					j.ActionIDs = append(j.ActionIDs, a.ID)
					if route.id == "boss" {
						j.Zone = a.Zone
					}
				}
			}
			out = append(out, j)
		}
	}
	return out
}
