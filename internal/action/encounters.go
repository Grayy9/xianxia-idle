package action

import (
	"errors"
	"math"
	"slices"
	"xianxia-idle/internal/battle"
)

type Offer struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Cost        int    `json:"cost"`
}
type Landmark struct {
	ID     string  `json:"id"`
	Kind   string  `json:"kind"`
	X      float64 `json:"x"`
	Used   bool    `json:"used"`
	Offers []Offer `json:"offers,omitempty"`
}

var relics = []Offer{
	{ID: "windblade", Title: "回风佩", Description: "普攻范围扩大至150，剑锋更易触敌。", Cost: 12},
	{ID: "thunder", Title: "雷鸣印", Description: "冲刺接触敌人造成65%普攻威力伤害，每敌每次冲刺仅一次。", Cost: 16},
	{ID: "lotus", Title: "青莲灯", Description: "第三段普攻命中时回复2%上限气血，每次挥击仅一次。", Cost: 12},
	{ID: "jade", Title: "护身玉", Description: "每次受击伤害减少3点，最低仍承受1点。", Cost: 10},
	{ID: "windstep", Title: "踏风履", Description: "冲刺冷却由1.2秒缩短至0.9秒。", Cost: 10},
	{ID: "spirit", Title: "聚灵珠", Description: "每3秒自然回灵由2点增加到4点。", Cost: 6},
}

func Active(r *Run) bool {
	return r != nil && (r.Phase == "fighting" || r.Phase == "choice" || r.Phase == "encounter")
}
func owns(r *Run, id string) bool { return slices.Contains(r.Relics, id) }
func makeLandmark(r *Run) {
	r.Landmark = nil
	if r.Room >= 5 {
		return
	}
	if len(r.EncounterDeck) == 0 {
		r.EncounterDeck = []string{"shop", "spring", "cache"}
		for i := len(r.EncounterDeck) - 1; i > 0; i-- {
			j := r.random(i + 1)
			r.EncounterDeck[i], r.EncounterDeck[j] = r.EncounterDeck[j], r.EncounterDeck[i]
		}
		r.EncounterDeck = append(r.EncounterDeck, []string{"shop", "spring", "cache"}[r.random(3)])
	}
	land := &Landmark{ID: r.ID + ":" + itoa(r.Room), Kind: r.EncounterDeck[(r.Room-1)%len(r.EncounterDeck)], X: 1050}
	if land.Kind == "shop" {
		pool := []Offer{}
		for _, v := range relics {
			if !owns(r, v.ID) {
				pool = append(pool, v)
			}
		}
		for len(pool) > 0 && len(land.Offers) < 3 {
			i := r.random(len(pool))
			land.Offers = append(land.Offers, pool[i])
			pool = append(pool[:i], pool[i+1:]...)
		}
	}
	r.Landmark = land
}
func creditEchoes(r *Run) {
	for i := range r.Enemies {
		e := &r.Enemies[i]
		if e.HP > 0 || e.Rewarded {
			continue
		}
		n := e.EchoReward
		if n <= 0 {
			n = 6
			if e.Boss {
				n = 18
			}
		}
		r.Echoes += n
		e.Rewarded = true
		emit(r, e.X, 88, "灵蕴 +"+itoa(n), "echo")
	}
}
func thunder(r *Run) {
	p := &r.Player
	for i := range r.Enemies {
		e := &r.Enemies[i]
		if e.HP <= 0 || e.LastDash == p.DashSerial || math.Abs(e.X-p.X) > 70 || p.Y > 70 {
			continue
		}
		e.LastDash = p.DashSerial
		s := p.Stats
		s.Physical *= 1 + p.PowerBonus
		s.Magic *= 1 + p.PowerBonus
		a := p.Auto
		a.Power *= .65
		d := battle.Damage(a, s, e.Stats)
		e.HP = max(0, e.HP-d)
		emit(r, e.X, 65, "雷鸣 "+itoa(d), "hit")
		if e.HP == 0 && p.Vampire > 0 {
			p.HP = min(p.MaxHP, p.HP+p.Vampire)
		}
	}
}

// ResolveEncounter validates everything before applying a one-use choice.
func ResolveEncounter(r *Run, id, option string) error {
	l := r.Landmark
	if r.Phase != "encounter" || l == nil || l.ID != id || l.Used {
		return errors.New("奇遇已经变化，请重新查看当前境地")
	}
	if option == "leave" {
		l.Used = true
		r.Phase = "fighting"
		return nil
	}
	switch l.Kind {
	case "shop":
		var item *Offer
		for i := range l.Offers {
			if l.Offers[i].ID == option {
				item = &l.Offers[i]
				break
			}
		}
		if item == nil || owns(r, option) {
			return errors.New("这件法器不在本次报价中或已经持有")
		}
		if item.Cost <= 0 || r.Echoes < item.Cost {
			return errors.New("灵蕴不足，请选择其他法器或离开")
		}
		r.Echoes -= item.Cost
		r.Relics = append(r.Relics, item.ID)
		emit(r, l.X, 100, "获得"+item.Title, "echo")
	case "spring":
		if option == "heal" {
			r.Player.HP = min(r.Player.MaxHP, r.Player.HP+max(1, r.Player.MaxHP/4))
		} else if option == "mana" {
			r.Player.MP = min(r.Player.MaxMP, r.Player.MP+max(1, r.Player.MaxMP*3/10))
		} else {
			return errors.New("请选择回复气血或灵力")
		}
	case "cache":
		if option == "take" {
			r.Echoes += 8
		} else if option == "awaken" {
			if len(r.Templates) == 0 {
				return errors.New("守匣灵影尚未就绪")
			}
			e := r.Templates[0]
			e.Name = "守匣灵影 · " + e.Name
			e.ID = l.ID + ":guardian"
			e.Boss = false
			e.Ranged = false
			e.HP = int(math.Ceil(float64(e.Stats.HP) * 1.5))
			e.MaxHP = e.HP
			e.Stats.HP = e.HP
			e.Stats.Physical *= 1.2
			e.X = min(Width-100, r.Player.X+180)
			e.Facing = -1
			e.Windup = 0
			e.Cooldown = 20
			e.Rewarded = false
			e.LastDash = 0
			e.EchoReward = 18
			r.Enemies = append(r.Enemies, e)
		} else {
			return errors.New("请选择取蕴或唤醒守卫")
		}
	default:
		return errors.New("未知奇遇")
	}
	l.Used = true
	r.Phase = "fighting"
	return nil
}
