package content

import (
	"reflect"
	"testing"
)

func TestHomesteadCatalogHasFourFacilitiesAndMergedBudget(t *testing.T) {
	c := Data()
	if len(c.Facilities) != 4 {
		t.Fatal("missing homestead facilities")
	}
	var stones int64
	for _, f := range c.Facilities {
		if len(f.Upgrades) != 3 || f.Skill != f.ID || f.Title == "" {
			t.Fatal("invalid facility", f)
		}
		for i, u := range f.Upgrades {
			if u.Rank != i+1 || u.Level != []int{1, 10, 20}[i] || u.XPPercent != []int{5, 10, 15}[i] {
				t.Fatal("invalid study tier", u)
			}
			for id, n := range u.Inputs {
				if _, ok := c.Items[id]; !ok || n < 1 {
					t.Fatal("unknown or zero building material", id, n)
				}
			}
			stones += u.Stones
		}
	}
	if stones != 1680 {
		t.Fatal("unexpected permanent upgrade budget", stones)
	}
	if !reflect.DeepEqual(c.Facilities[1].Upgrades[0].Inputs, map[string]int64{"wood_1": 36, "ore_1": 8}) || !reflect.DeepEqual(c.Facilities[2].Upgrades[0].Inputs, map[string]int64{"ore_1": 32, "wood_1": 12}) {
		t.Fatal("overlapping materials were not added")
	}
}
