// Package battle implements deterministic, serializable one-second encounters.
package battle

import (
	"fmt"
	"math"
)

type Stats struct {
	HP, MP                                      int
	Physical, Magic, Defense, Accuracy, Evasion float64
	Resists                                     map[string]float64
}
type Attack struct {
	ID, Name, Element string
	Power             float64
	MP, Cooldown      int
	Effect            string
}
type Actor struct {
	Stats                Stats
	CurrentHP, CurrentMP int
	Attacks              []Attack
	Auto                 Attack
	FoodHPBonus          int
	FoodHeal             float64
	Talisman             string
	RestorePotion        bool
}
type Status struct{ Remaining, Damage int }
type State struct {
	Actor                  Actor
	Turns                  int
	Cooldowns              map[string]int
	Statuses               map[string]Status
	Shield, TalismanShield int
}
type Fight struct {
	Player, Monster    State
	Tick               int
	Done, Win, Retreat bool
}
type Result struct {
	Done, Win, Retreat bool
	Events             []string
	PlayerHP, PlayerMP int
}

func clamp(x, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, x)) }
func HitChance(accuracy, evasion float64) float64 {
	return math.Round(clamp(.8+(accuracy-evasion)/200, .05, .95)*10000) / 10000
}
func effect(a Attack) string {
	if a.Effect != "" {
		return a.Effect
	}
	switch a.Name {
	case "竹刺", "金针雨", "熔尾刺", "噬魂藤":
		return "poison"
	case "狐火", "幽火轮", "魇火", "赤焰诀":
		return "burn"
	case "野猪冲撞", "地脉震荡", "地裂", "破阵连斩":
		return "armorbreak"
	case "狐火分身", "月影粉", "照心寒光":
		return "drain"
	case "泥弹", "五行共鸣", "珊瑚林":
		return "shield"
	case "霜雾", "沧浪刃", "水牢", "逐风箭雨":
		return "evasiondebuff"
	case "回风剑诀", "沧浪诀", "厚土诀":
		return "shield20"
	case "贯云枪":
		return "pierce20"
	case "破甲重矢":
		return "pierce30"
	case "分光御器":
		return "restoremp"
	case "生生诀":
		return "heal"
	}
	return ""
}
func Damage(a Attack, attacker, defender Stats) int {
	d := defender.Defense
	switch effect(a) {
	case "pierce20":
		d = math.Floor(d * .8)
	case "pierce30":
		d = math.Floor(d * .7)
	}
	power := attacker.Magic
	factor := .25
	if a.Element == "physical" || a.Element == "" {
		power = attacker.Physical
		factor = .5
	}
	raw := math.Max(1, math.Floor(power*a.Power-d*factor))
	if a.Element != "none" {
		key := a.Element
		if key == "" {
			key = "physical"
		}
		raw = math.Max(1, math.Floor(raw*(1-clamp(defender.Resists[key], -.6, .75))))
	}
	return int(raw)
}
func New(player, monster Actor) *Fight {
	monster.CurrentHP = monster.Stats.HP
	monster.CurrentMP = monster.Stats.MP
	init := func(a Actor) State {
		return State{Actor: a, Cooldowns: map[string]int{}, Statuses: map[string]Status{}}
	}
	return &Fight{Player: init(player), Monster: init(monster)}
}
func (s *State) stats() Stats {
	v := s.Actor.Stats
	if s.Statuses["armorbreak"].Remaining > 0 {
		v.Defense = math.Floor(v.Defense * .8)
	}
	if s.Statuses["evasiondebuff"].Remaining > 0 {
		v.Evasion -= 8
	}
	return v
}
func hurt(s *State, n int) {
	v := min(n, s.Shield)
	s.Shield -= v
	n -= v
	v = min(n, s.TalismanShield)
	s.TalismanShield -= v
	n -= v
	s.Actor.CurrentHP = max(0, s.Actor.CurrentHP-n)
}
func status(s *State, key string, n, d int) {
	s.Statuses[key] = Status{n, max(d, s.Statuses[key].Damage)}
}
func act(a, b *State, monster bool, roll func(int) int, events *[]string) {
	a.Turns++
	attack := a.Actor.Auto
	if attack.Power == 0 {
		attack.Power = 1
	}
	if attack.Name == "" {
		attack.Name = "普通攻击"
	}
	key := ""
	if !monster || a.Turns%3 == 0 {
		for i, v := range a.Actor.Attacks {
			k := v.ID
			if k == "" {
				k = fmt.Sprint(i)
			}
			if a.Cooldowns[k] <= a.Turns && a.Actor.CurrentMP >= v.MP {
				attack = v
				key = k
				break
			}
		}
	}
	a.Actor.CurrentMP -= attack.MP
	if key != "" {
		a.Cooldowns[key] = a.Turns + max(1, attack.Cooldown)
	}
	as, bs := a.stats(), b.stats()
	if roll(10000) >= int(math.Round(HitChance(as.Accuracy, bs.Evasion)*10000)) {
		*events = append(*events, attack.Name+" 未命中")
	} else {
		d := Damage(attack, as, bs)
		hurt(b, d)
		*events = append(*events, fmt.Sprintf("%s 造成 %d 伤害", attack.Name, d))
		if b.Actor.CurrentHP <= 0 {
			return
		}
		e := effect(attack)
		switch e {
		case "poison":
			status(b, e, 3, max(1, int(math.Floor(float64(d)*.15))))
		case "burn":
			status(b, e, 2, max(1, int(math.Floor(float64(d)*.2))))
		case "armorbreak":
			status(b, e, 3, 0)
		case "evasiondebuff":
			status(b, e, 2, 0)
		case "drain":
			b.Actor.CurrentMP -= min(b.Actor.CurrentMP, max(5, int(math.Ceil(float64(bs.MP)*.1))))
		case "shield":
			a.Shield = max(a.Shield, int(math.Ceil(float64(as.HP)*.08)))
		case "shield20":
			a.Shield = max(a.Shield, min(int(math.Ceil(float64(d)*.2)), int(math.Floor(float64(as.HP)*.2))))
		case "restoremp":
			a.Actor.CurrentMP = min(as.MP, a.Actor.CurrentMP+int(math.Ceil(float64(d)*.1)))
		case "heal":
			a.Actor.CurrentHP = min(as.HP, a.Actor.CurrentHP+int(math.Ceil(float64(d)*.2)))
		}
		if e != "" {
			*events = append(*events, attack.Name+" "+e)
		}
	}
	for _, key := range []string{"poison", "burn", "armorbreak", "evasiondebuff"} {
		s := a.Statuses[key]
		if s.Remaining <= 0 {
			continue
		}
		if key == "poison" || key == "burn" {
			hurt(a, s.Damage)
			*events = append(*events, fmt.Sprintf("%s %d 伤害", key, s.Damage))
		}
		s.Remaining--
		if s.Remaining == 0 {
			delete(a.Statuses, key)
		} else {
			a.Statuses[key] = s
		}
		if a.Actor.CurrentHP <= 0 {
			return
		}
	}
}
func Step(f *Fight, roll func(int) int) Result {
	r := Result{}
	if !f.Done {
		if f.Player.Actor.CurrentHP <= 0 || f.Monster.Actor.CurrentHP <= 0 {
			f.Done = true
			f.Win = f.Player.Actor.CurrentHP > 0
		} else {
			f.Tick++
			f.Player.Actor.CurrentHP = min(f.Player.Actor.Stats.HP, f.Player.Actor.CurrentHP+int(math.Ceil(float64(f.Player.Actor.Stats.HP)*f.Player.Actor.FoodHeal)))
			act(&f.Player, &f.Monster, false, roll, &r.Events)
			if f.Player.Actor.CurrentHP > 0 && f.Monster.Actor.CurrentHP > 0 {
				act(&f.Monster, &f.Player, true, roll, &r.Events)
			}
			if f.Player.Actor.CurrentHP <= 0 || f.Monster.Actor.CurrentHP <= 0 {
				f.Done = true
				f.Win = f.Player.Actor.CurrentHP > 0
			} else if f.Tick >= 120 {
				f.Done = true
				f.Retreat = true
			}
		}
		if f.Done {
			f.Player.Statuses = map[string]Status{}
			f.Monster.Statuses = map[string]Status{}
			f.Player.Shield = 0
			f.Player.TalismanShield = 0
			f.Monster.Shield = 0
			f.Monster.TalismanShield = 0
		}
	}
	r.Done = f.Done
	r.Win = f.Win
	r.Retreat = f.Retreat
	r.PlayerHP = f.Player.Actor.CurrentHP
	r.PlayerMP = f.Player.Actor.CurrentMP
	return r
}
