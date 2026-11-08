package battle

import (
	"encoding/json"
	"reflect"
	"testing"
)

func unit() Actor {
	return Actor{Stats: Stats{HP: 1000, MP: 50, Physical: 10, Magic: 11, Accuracy: 10, Evasion: 10}, CurrentHP: 1000, CurrentMP: 50, Auto: Attack{Name: "hit", Element: "physical", Power: 1}}
}
func TestFormula(t *testing.T) {
	if v := Damage(Attack{Element: "fire", Power: 1.2}, Stats{Magic: 11}, Stats{Defense: 2, Resists: map[string]float64{"fire": -.35}}); v != 16 {
		t.Fatal(v)
	}
	for _, x := range []struct{ a, e, w float64 }{{10, 10, .8}, {30, 50, .7}, {1000, 0, .95}, {0, 1000, .05}} {
		if v := HitChance(x.a, x.e); v != x.w {
			t.Fatal(v, x)
		}
	}
}
func TestMissPaysAndCooldown(t *testing.T) {
	p, m := unit(), unit()
	p.Attacks = []Attack{{ID: "fire", Element: "fire", Power: 1.2, MP: 4, Cooldown: 3}}
	f := New(p, m)
	r := Step(f, func(int) int { return 9999 })
	if r.PlayerMP != 46 || f.Monster.Actor.CurrentHP != 1000 {
		t.Fatal(r)
	}
	Step(f, func(int) int { return 9999 })
	Step(f, func(int) int { return 9999 })
	if f.Player.Actor.CurrentMP != 46 {
		t.Fatal("cooldown")
	}
	Step(f, func(int) int { return 9999 })
	if f.Player.Actor.CurrentMP != 42 {
		t.Fatal("ready")
	}
}
func TestPlayerKillStopsMonster(t *testing.T) {
	p, m := unit(), unit()
	m.Stats.HP = 1
	f := New(p, m)
	r := Step(f, func(int) int { return 0 })
	if !r.Win || r.PlayerHP != 1000 {
		t.Fatal(r)
	}
}
func TestRetreatAndResume(t *testing.T) {
	f := New(unit(), unit())
	for i := 0; i < 10; i++ {
		Step(f, func(int) int { return 9999 })
	}
	b, _ := json.Marshal(f)
	var resumed Fight
	if err := json.Unmarshal(b, &resumed); err != nil {
		t.Fatal(err)
	}
	for i := 10; i < 120; i++ {
		a := Step(f, func(int) int { return 9999 })
		b := Step(&resumed, func(int) int { return 9999 })
		if !reflect.DeepEqual(a, b) {
			t.Fatal("resume")
		}
	}
	if !f.Retreat || f.Win || f.Player.Actor.CurrentHP != 1000 {
		t.Fatal(f)
	}
}
func TestPoisonEndAndRefresh(t *testing.T) {
	p, m := unit(), unit()
	p.Attacks = []Attack{{Name: "竹刺", Element: "wood", Power: 1, MP: 0, Cooldown: 10}}
	f := New(p, m)
	Step(f, func(int) int { return 0 })
	if f.Monster.Actor.CurrentHP != 988 || f.Monster.Statuses["poison"].Remaining != 2 {
		t.Fatal(f.Monster)
	}
	Step(f, func(int) int { return 0 })
	if f.Monster.Statuses["poison"].Remaining != 1 {
		t.Fatal(f.Monster)
	}
}
func TestFoodBeforeAction(t *testing.T) {
	p := unit()
	p.CurrentHP = 900
	p.FoodHeal = .02
	f := New(p, unit())
	Step(f, func(int) int { return 9999 })
	if f.Player.Actor.CurrentHP != 920 {
		t.Fatal(f.Player.Actor.CurrentHP)
	}
}
func TestEffects(t *testing.T) {
	for _, e := range []string{"burn", "armorbreak", "evasiondebuff", "drain", "shield", "shield20", "heal", "restoremp"} {
		t.Run(e, func(t *testing.T) {
			p, m := unit(), unit()
			p.CurrentHP = 500
			p.CurrentMP = 20
			p.Attacks = []Attack{{ID: e, Element: "fire", Power: 2, Effect: e}}
			f := New(p, m)
			Step(f, func(int) int { return 0 })
			switch e {
			case "burn":
				if f.Monster.Statuses[e].Remaining != 1 {
					t.Fatal(f.Monster)
				}
			case "armorbreak":
				if f.Monster.Statuses[e].Remaining != 2 {
					t.Fatal(f.Monster)
				}
			case "evasiondebuff":
				if f.Monster.Statuses[e].Remaining != 1 {
					t.Fatal(f.Monster)
				}
			case "drain":
				if f.Monster.Actor.CurrentMP != 45 {
					t.Fatal(f.Monster)
				}
			case "shield", "shield20":
				if f.Player.Actor.CurrentHP <= 490 {
					t.Fatal(f.Player)
				}
			case "heal":
				if f.Player.Actor.CurrentHP != 495 {
					t.Fatal(f.Player)
				}
			case "restoremp":
				if f.Player.Actor.CurrentMP != 23 {
					t.Fatal(f.Player)
				}
			}
		})
	}
}
func TestStatusDeathStopsMonster(t *testing.T) {
	p := unit()
	p.CurrentHP = 1
	f := New(p, unit())
	f.Player.Statuses["poison"] = Status{Remaining: 1, Damage: 2}
	r := Step(f, func(int) int { return 9999 })
	if !r.Done || r.Win || f.Monster.Turns != 0 {
		t.Fatal(r, f.Monster.Turns)
	}
}
func TestMonsterThirdAction(t *testing.T) {
	m := unit()
	m.Attacks = []Attack{{Name: "skill", Power: 2, Element: "physical", MP: 4}}
	f := New(unit(), m)
	for i := 0; i < 2; i++ {
		Step(f, func(int) int { return 9999 })
	}
	if f.Monster.Actor.CurrentMP != 50 {
		t.Fatal("early skill")
	}
	Step(f, func(int) int { return 9999 })
	if f.Monster.Actor.CurrentMP != 46 {
		t.Fatal("missing skill")
	}
}
