package content

import (
	"embed"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strings"
)

//go:embed catalog.json experience.csv
var files embed.FS

func Data() Catalog {
	b, _ := files.ReadFile("catalog.json")
	var c Catalog
	if err := json.Unmarshal(b, &c); err != nil {
		panic(err)
	}
	c.Journeys = journeys(c)
	c.Commissions = commissions(c)
	c.Trials = trials()
	c.TrialVows = trialVows()
	c.Facilities = homesteadFacilities(c)
	return c
}
func Thresholds() []string {
	b, _ := files.ReadFile("experience.csv")
	r, _ := csv.NewReader(strings.NewReader(string(b))).ReadAll()
	out := []string{}
	for _, row := range r[1:] {
		out = append(out, strings.ReplaceAll(row[1], ",", ""))
	}
	return out
}
func Validate(c Catalog) error {
	seen := map[string]bool{}
	manualSources := map[string]bool{}
	for _, a := range c.Actions {
		if seen[a.ID] || a.Seconds <= 0 {
			return fmt.Errorf("invalid action %s", a.ID)
		}
		seen[a.ID] = true
		if a.Output != "" && a.Max > 0 {
			manualSources[a.Output] = true
		}
		for _, id := range a.RandomOutputs {
			manualSources[id] = true
		}
		if a.BonusItem != "" && a.BonusEvery > 0 {
			manualSources[a.BonusItem] = true
		}
		for _, id := range a.RandomOutputs {
			if _, ok := c.Items[id]; !ok {
				return fmt.Errorf("invalid random output %s", id)
			}
		}
		for id, n := range a.Inputs {
			if _, ok := c.Items[id]; !ok || n <= 0 {
				return fmt.Errorf("invalid input %s", id)
			}
		}
		if a.Output != "" {
			if _, ok := c.Items[a.Output]; !ok {
				return fmt.Errorf("invalid output %s", a.Output)
			}
		}
	}
	for _, m := range c.Monsters {
		if m.HP <= 0 || m.MP < 0 || m.AutoPower <= 0 {
			return fmt.Errorf("invalid monster %s", m.ID)
		}
		for _, d := range m.Drops {
			if _, ok := c.Items[d.Item]; !ok {
				return fmt.Errorf("invalid drop %s", d.Item)
			}
			if d.Chance > 0 && d.Max > 0 {
				manualSources[d.Item] = true
			}
		}
	}
	for id := range c.Techniques {
		book := "book_" + id
		if _, ok := c.Items[book]; !ok {
			return fmt.Errorf("missing manual for technique %s", id)
		}
		if !manualSources[book] {
			return fmt.Errorf("technique manual %s has no obtainable source", book)
		}
	}

	for _, site := range c.HerbSites {
		if len(site.Herbs) < 3 || len(site.Herbs) > 5 {
			return fmt.Errorf("invalid herbs in site %s", site.ID)
		}
		for _, id := range site.Herbs {
			if _, ok := c.Items[id]; !ok {
				return fmt.Errorf("invalid site herb %s", id)
			}
			source, used := false, false
			for _, a := range c.Actions {
				if a.Skill == "herb" && a.Output == id && a.Zone == site.ID && a.Level == site.Level {
					source = true
				}
				if a.Inputs[id] > 0 {
					used = true
				}
			}
			if !source || !used {
				return fmt.Errorf("herb %s missing source/consumer", id)
			}
		}
	}
	for _, site := range c.WoodSites {
		if len(site.Woods) != 3 {
			return fmt.Errorf("invalid forest %s", site.ID)
		}
		for _, id := range site.Woods {
			source, used := false, false
			for _, a := range c.Actions {
				if a.Skill == "wood" && a.Output == id && a.Zone == site.ID && a.Level == site.Level {
					source = true
				}
				if a.Inputs[id] > 0 {
					used = true
				}
			}
			if _, ok := c.Items[id]; !ok || !source || !used {
				return fmt.Errorf("invalid forest material %s", id)
			}
		}
	}
	for _, site := range c.MineSites {
		if len(site.Ores) != 3 {
			return fmt.Errorf("invalid mine %s", site.ID)
		}
		for _, id := range site.Ores {
			source, used := false, false
			for _, a := range c.Actions {
				if a.Skill == "mining" && a.Output == id && a.Zone == site.ID && a.Level == site.Level {
					source = true
				}
				if a.Inputs[id] > 0 {
					used = true
				}
			}
			if _, ok := c.Items[id]; !ok || !source || !used {
				return fmt.Errorf("invalid mine material %s", id)
			}
		}
	}
	for _, site := range c.PastureSites {
		if len(site.Animals) != 3 {
			return fmt.Errorf("invalid pasture %s", site.ID)
		}
		for _, animal := range site.Animals {
			id := animal.Product
			if animal.Name == "" {
				return fmt.Errorf("unnamed animal in %s", site.ID)
			}
			source, used := false, false
			for _, a := range c.Actions {
				if a.Skill == "beast" && a.Output == id && a.Zone == site.ID && a.Level == site.Level {
					source = true
				}
				if a.Inputs[id] > 0 {
					used = true
				}
			}
			if _, ok := c.Items[id]; !ok || !source || !used {
				return fmt.Errorf("invalid pasture material %s", id)
			}
		}
	}

	return nil
}
