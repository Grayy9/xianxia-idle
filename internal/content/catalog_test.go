package content

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func TestCatalogIntegrity(t *testing.T) {
	c := Data()
	if err := Validate(c); err != nil {
		t.Fatal(err)
	}
	if len(c.Monsters) != 35 || len(c.Techniques) != 52 {
		t.Fatalf("incomplete combat catalog: %d %d", len(c.Monsters), len(c.Techniques))
	}
	for _, l := range []int{1, 10, 20, 35, 50, 65, 80} {
		n := 0
		for _, a := range c.Actions {
			if a.Kind == "gather" && a.Level == l {
				n++
				if l == 80 && (a.Min != 1 || a.Max != 1) {
					t.Fatal("high tier inflation")
				}
			}
		}
		if n != 14 {
			t.Fatalf("tier %d gathers %d", l, n)
		}
	}
	if len(Thresholds()) != 200 {
		t.Fatal("XP table missing")
	}
}

func TestCatalogDescriptionsComplete(t *testing.T) {
	c := Data()
	if len(c.Items) != 469 || len(c.Monsters) != 35 || len(c.Techniques) != 52 {
		t.Fatalf("catalog changed while adding descriptions: items=%d monsters=%d techniques=%d", len(c.Items), len(c.Monsters), len(c.Techniques))
	}
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var descriptions struct {
		Items    map[string]Item `json:"items"`
		Monsters map[string]struct {
			Description string `json:"description"`
		} `json:"monsters"`
		Techniques map[string]struct {
			Description string `json:"description"`
		} `json:"techniques"`
	}
	if err := json.Unmarshal(raw, &descriptions); err != nil {
		t.Fatal(err)
	}
	for id, item := range descriptions.Items {
		if n := len([]rune(strings.TrimSpace(item.Description))); n < 12 || n > 220 {
			t.Errorf("item %s has unusable description length %d: %q", id, n, item.Description)
		}
	}
	for id, monster := range descriptions.Monsters {
		if n := len([]rune(strings.TrimSpace(monster.Description))); n < 12 || n > 220 {
			t.Errorf("monster %s has unusable description length %d: %q", id, n, monster.Description)
		}
	}
	for id, technique := range descriptions.Techniques {
		if n := len([]rune(strings.TrimSpace(technique.Description))); n < 12 || n > 220 {
			t.Errorf("technique %s has unusable description length %d: %q", id, n, technique.Description)
		}
	}
}

func TestGeneratedDescriptionsExplainSuppliesInChinese(t *testing.T) {
	c := Data()
	for _, id := range []string{"herbal_potion_1", "herbal_pill_1", "herbal_food_1", "talisman_80"} {
		d := c.Items[id].Description
		for _, token := range []string{"potion", "pill", "food", "talisman", "恢复/增加"} {
			if strings.Contains(d, token) {
				t.Errorf("%s contains unexplained supply text %q", id, token)
			}
		}
	}
	if !strings.Contains(c.Techniques["passive_focus"].Description, "神识") {
		t.Error("passive requirement must name the actual character dimension")
	}
	if d := c.Techniques["technique_artifact_20"].Description; strings.Contains(d, "开始时") || !strings.Contains(d, "命中") {
		t.Error("artifact technique restores MP on hit, not at encounter start", d)
	}
}

func TestAllProductionInputsHaveRealSourcesAndMaterialsHaveConsumers(t *testing.T) {
	c := Data()
	sources, consumers := map[string]bool{}, map[string]bool{}
	for _, a := range c.Actions {
		if a.Output != "" {
			sources[a.Output] = true
		}
		for _, id := range a.RandomOutputs {
			sources[id] = true
		}
		if a.BonusItem != "" && a.BonusEvery > 0 {
			sources[a.BonusItem] = true
		}
		for id := range a.Inputs {
			consumers[id] = true
		}
	}
	for _, m := range c.Monsters {
		for _, d := range m.Drops {
			if d.Chance > 0 {
				sources[d.Item] = true
			}
		}
	}
	for id := range consumers {
		if !sources[id] {
			t.Errorf("input %s has no actual source", id)
		}
	}
	for id, it := range c.Items {
		if (it.Kind == "material" || it.Kind == "herb" || it.Kind == "essence") && !consumers[id] {
			t.Errorf("material %s has no recipe consumer", id)
		}
	}
	var legacy Catalog
	if err := json.Unmarshal([]byte(`{"monsters":{"old":{"id":"old"}},"techniques":{"old":{"id":"old"}}}`), &legacy); err != nil {
		t.Fatal("optional prose broke legacy JSON", err)
	}
}
func TestValidateRejectsMissingInput(t *testing.T) {
	c := Data()
	c.Actions[0].Inputs = map[string]int64{"missing": 1}
	if Validate(c) == nil {
		t.Fatal("accepted invalid reference")
	}
}

func TestValidateRejectsTechniqueWithoutManualSource(t *testing.T) {
	t.Run("craftable manual", func(t *testing.T) {
		c := Data()
		book := "book_technique_sword_1"
		actions := c.Actions[:0]
		for _, action := range c.Actions {
			if action.Output != book {
				actions = append(actions, action)
			}
		}
		c.Actions = actions
		if err := Validate(c); err == nil {
			t.Fatal("accepted a technique manual with no recipe or drop source")
		}
	})

	t.Run("dropped manual", func(t *testing.T) {
		c := Data()
		book := "book_technique_sword_20"
		for id, monster := range c.Monsters {
			drops := monster.Drops[:0]
			for _, drop := range monster.Drops {
				if drop.Item != book {
					drops = append(drops, drop)
				}
			}
			monster.Drops = drops
			c.Monsters[id] = monster
		}
		if err := Validate(c); err == nil {
			t.Fatal("accepted a technique manual with no recipe or drop source")
		}
	})
}

func TestLearnableCatalog(t *testing.T) {
	c := Data()
	for id := range c.Techniques {
		if _, ok := c.Items["book_"+id]; !ok {
			t.Fatalf("unobtainable technique %s", id)
		}
	}
}
func TestPlayerShieldTechniquesUseDamageBasedShield(t *testing.T) {
	for _, tech := range Data().Techniques {
		if tech.Name == "回风剑诀" || tech.Name == "沧浪诀" || tech.Name == "厚土诀" {
			if tech.Effect != "shield20" {
				t.Fatalf("%s uses %s", tech.Name, tech.Effect)
			}
		}
	}
}
func TestSevenHerbSitesAndConsumption(t *testing.T) {
	c := Data()
	if len(c.HerbSites) != 7 {
		t.Fatalf("sites: %d", len(c.HerbSites))
	}
	seen := map[string]bool{}
	for _, s := range c.HerbSites {
		if len(s.Herbs) < 3 || len(s.Herbs) > 5 {
			t.Fatal(s.ID, "needs 3-5 herbs")
		}
		for _, id := range s.Herbs {
			if seen[id] {
				t.Fatal("duplicate herb", id)
			}
			seen[id] = true
			if _, ok := c.Items[id]; !ok {
				t.Fatal("missing herb", id)
			}
			gather, used := false, false
			for _, a := range c.Actions {
				if a.Skill == "herb" && a.Output == id && a.Zone == s.ID && a.Level == s.Level {
					gather = true
				}
				if a.Inputs[id] > 0 {
					used = true
				}
			}
			if !gather || !used {
				t.Fatal("unobtainable or orphan herb", id, gather, used)
			}
		}
	}
	if len(seen) != 28 {
		t.Fatal(len(seen))
	}
	if err := Validate(c); err != nil {
		t.Fatal(err)
	}
}
func TestHerbalProductsHaveWorkingConsumption(t *testing.T) {
	c := Data()
	for _, l := range []int{1, 10, 20, 35, 50, 65, 80} {
		for _, kind := range []string{"food", "potion", "pill", "tea_speed", "tea_xp", "tea_yield"} {
			id := fmt.Sprintf("herbal_%s_%d", kind, l)
			it, ok := c.Items[id]
			if !ok {
				t.Fatal("missing product", id)
			}
			if it.Kind == "pill" && it.Cultivation <= 0 {
				t.Fatal("unusable pill", id)
			}
			if it.Kind == "potion" && it.Power <= 0 {
				t.Fatal("unusable potion", id)
			}
			if it.Kind == "food" && (it.HP <= 0 || it.Charges <= 0) {
				t.Fatal("unusable food", id)
			}
			if it.Kind == "tea" && (it.Charges != 100 || it.Power <= 0) {
				t.Fatal("unusable tea", id)
			}
		}
	}
}
func TestWoodSitesHaveThreeWoodsAndRealConsumers(t *testing.T) {
	c := Data()
	if len(c.WoodSites) != 7 {
		t.Fatal("missing seven forests")
	}
	for _, s := range c.WoodSites {
		if len(s.Woods) != 3 {
			t.Fatal(s.ID)
		}
		for _, id := range s.Woods {
			source, used := false, false
			for _, a := range c.Actions {
				if a.Skill == "wood" && a.Output == id && a.Zone == s.ID {
					source = true
				}
				if a.Inputs[id] > 0 {
					used = true
				}
			}
			if !source || !used {
				t.Fatal("orphan wood", id)
			}
		}
	}
}

func TestSevenMineSitesAndConsumption(t *testing.T) {
	c := Data()
	raw, _ := json.Marshal(c)
	var sites struct {
		Mines []struct {
			ID    string   `json:"id"`
			Level int      `json:"level"`
			Ores  []string `json:"ores"`
		} `json:"mine_sites"`
	}
	json.Unmarshal(raw, &sites)
	if len(sites.Mines) != 7 {
		t.Fatalf("expected seven mines, got %d", len(sites.Mines))
	}
	seen := map[string]bool{}
	for _, site := range sites.Mines {
		if len(site.Ores) != 3 {
			t.Fatal(site.ID, "needs three ores")
		}
		for _, id := range site.Ores {
			if seen[id] {
				t.Fatal("duplicate ore", id)
			}
			seen[id] = true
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
				t.Fatal("orphan ore", id)
			}
		}
	}
}

func TestProcessedEquipmentRoutesTradeMaterialsForFasterAssembly(t *testing.T) {
	c := Data()
	for _, a := range c.Actions {
		if a.Kind != "craft" || !(len(a.ID) > 5 && a.ID[:5] == "mine_" || len(a.ID) > 7 && a.ID[:7] == "forest_") {
			continue
		}
		it := c.Items[a.Output]
		if it.Kind != "weapon" && it.Kind != "tool" && it.Kind != "armor" && it.Kind != "charm" {
			continue
		}
		found := false
		for _, original := range c.Actions {
			if original.ID == "craft_"+a.Output {
				found = true
				if a.Seconds >= original.Seconds || a.Cost >= original.Cost || a.XP != original.XP || a.Min != 1 || a.Max != 1 {
					t.Fatalf("processed assembly has no time/stone advantage: %s", a.ID)
				}
			}
		}
		if !found {
			t.Fatal("original recipe missing", a.ID)
		}
	}
}

func TestSevenPasturesAndProductionConsumers(t *testing.T) {
	c := Data()
	raw, _ := json.Marshal(c)
	var decoded struct {
		Sites []struct {
			ID      string `json:"id"`
			Level   int    `json:"level"`
			Animals []struct {
				Name    string `json:"name"`
				Product string `json:"product"`
			} `json:"animals"`
		} `json:"pasture_sites"`
	}
	json.Unmarshal(raw, &decoded)
	if len(decoded.Sites) != 7 {
		t.Fatalf("expected seven pastures, got %d", len(decoded.Sites))
	}
	seen := map[string]bool{}
	for _, s := range decoded.Sites {
		if len(s.Animals) != 3 {
			t.Fatal("expected three animals", s.ID)
		}
		for _, animal := range s.Animals {
			if animal.Name == "" || seen[animal.Product] {
				t.Fatal("unnamed or duplicate animal product", animal.Product)
			}
			seen[animal.Product] = true
			source, consumer := false, false
			for _, a := range c.Actions {
				if a.Skill == "beast" && a.Zone == s.ID && a.Level == s.Level && a.Output == animal.Product {
					source = true
				}
				if a.Inputs[animal.Product] > 0 {
					consumer = true
				}
			}
			if !source || !consumer {
				t.Fatal("orphan animal product", animal.Product)
			}
		}
	}
}
