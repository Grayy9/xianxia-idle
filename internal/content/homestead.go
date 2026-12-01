package content

import "fmt"

type FacilityUpgrade struct {
	Rank      int              `json:"rank"`
	Level     int              `json:"level"`
	XPPercent int              `json:"xp_percent"`
	Stones    int64            `json:"stones"`
	Inputs    map[string]int64 `json:"inputs"`
}

type Facility struct {
	ID          string            `json:"id"`
	Title       string            `json:"title"`
	Skill       string            `json:"skill"`
	Description string            `json:"description"`
	Upgrades    []FacilityUpgrade `json:"upgrades"`
}

func homesteadFacilities(c Catalog) []Facility {
	byID := map[string]Action{}
	for _, a := range c.Actions {
		byID[a.ID] = a
	}
	out := make([]Facility, 0, 4)
	for _, entry := range []struct{ id, title, prefix, description string }{
		{"herb", "药圃研习", "herb", "整理药性与生长笔记，专研各地灵药的采集。"},
		{"wood", "灵木研习", "wood", "辨识木纹与灵息，积累伐灵木的心得。"},
		{"mining", "矿脉研习", "ore", "勘察矿纹与地气，精进各矿区的采掘技艺。"},
		{"beast", "灵兽研习", "beast", "记录灵兽习性，研究各地灵兽的饲育。"},
	} {
		f := Facility{ID: entry.id, Title: entry.title, Skill: entry.id, Description: entry.description}
		for i, level := range []int{1, 10, 20} {
			inputs := map[string]int64{}
			inputs[byID[fmt.Sprintf("%s_%d", entry.prefix, level)].Output] += []int64{24, 18, 12}[i]
			inputs[byID[fmt.Sprintf("wood_%d", level)].Output] += []int64{12, 10, 8}[i]
			inputs[byID[fmt.Sprintf("ore_%d", level)].Output] += []int64{8, 6, 4}[i]
			f.Upgrades = append(f.Upgrades, FacilityUpgrade{Rank: i + 1, Level: level, XPPercent: (i + 1) * 5, Stones: []int64{20, 100, 300}[i], Inputs: inputs})
		}
		out = append(out, f)
	}
	return out
}
