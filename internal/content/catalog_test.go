package content

import (
	"fmt"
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
		if n != 8 {
			t.Fatalf("tier %d gathers %d", l, n)
		}
	}
	if len(Thresholds()) != 200 {
		t.Fatal("XP table missing")
	}
}
func TestValidateRejectsMissingInput(t *testing.T) {
	c := Data()
	c.Actions[0].Inputs = map[string]int64{"missing": 1}
	if Validate(c) == nil {
		t.Fatal("accepted invalid reference")
	}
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
