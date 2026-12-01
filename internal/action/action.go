// Package action implements serializable fixed-step side-scrolling combat.
// Only server-accepted input advances a run. One Step is exactly 50ms.
package action

import (
	"errors"
	"math"
	"xianxia-idle/internal/battle"
)

const StepMS = 50
const Width = 2000

type Input struct {
	RunID    string `json:"run_id"`
	Seq      int64  `json:"seq"`
	Steps    int    `json:"steps"`
	Move     int    `json:"move"`
	Jump     bool   `json:"jump"`
	Attack   bool   `json:"attack"`
	Dash     bool   `json:"dash"`
	Skill    bool   `json:"skill"`
	Interact bool   `json:"interact,omitempty"`
}
type Player struct {
	X            float64       `json:"x"`
	Y            float64       `json:"y"`
	VY           float64       `json:"vy"`
	Facing       int           `json:"facing"`
	HP           int           `json:"hp"`
	MP           int           `json:"mp"`
	MaxHP        int           `json:"max_hp"`
	MaxMP        int           `json:"max_mp"`
	Attack       float64       `json:"attack"`
	Defense      float64       `json:"defense"`
	AttackCD     int           `json:"attack_cd"`
	SkillCD      int           `json:"skill_cd"`
	DashCD       int           `json:"dash_cd"`
	Dashing      int           `json:"dashing"`
	Invulnerable int           `json:"invulnerable"`
	Swing        int           `json:"swing"`
	SwingKind    string        `json:"swing_kind,omitempty"`
	Combo        int           `json:"combo"`
	Stats        battle.Stats  `json:"stats"`
	Auto         battle.Attack `json:"auto"`
	Technique    battle.Attack `json:"technique"`
	PowerBonus   float64       `json:"power_bonus"`
	GuardBonus   float64       `json:"guard_bonus"`
	Vampire      int           `json:"vampire"`
	DashSerial   int           `json:"dash_serial,omitempty"`
}
type Enemy struct {
	Name        string       `json:"name"`
	ID          string       `json:"id"`
	X           float64      `json:"x"`
	HP          int          `json:"hp"`
	MaxHP       int          `json:"max_hp"`
	Stats       battle.Stats `json:"stats"`
	Boss        bool         `json:"boss"`
	Ranged      bool         `json:"ranged"`
	Windup      int          `json:"windup"`
	Cooldown    int          `json:"cooldown"`
	Facing      int          `json:"facing"`
	Rewarded    bool         `json:"rewarded,omitempty"`
	EchoReward  int          `json:"echo_reward,omitempty"`
	LastDash    int          `json:"last_dash,omitempty"`
	BossAttacks int          `json:"boss_attacks,omitempty"`
	BossSweep   bool         `json:"boss_sweep,omitempty"`
}
type Projectile struct {
	X      float64 `json:"x"`
	Y      float64 `json:"y"`
	VX     float64 `json:"vx"`
	Damage int     `json:"damage"`
	Life   int     `json:"life"`
}
type Platform struct {
	X float64 `json:"x"`
	W float64 `json:"w"`
	Y float64 `json:"y"`
}
type Event struct {
	ID   int     `json:"id"`
	X    float64 `json:"x"`
	Y    float64 `json:"y"`
	Text string  `json:"text"`
	Kind string  `json:"kind"`
}
type Run struct {
	Landmark          *Landmark    `json:"landmark,omitempty"`
	EncounterDeck     []string     `json:"encounter_deck,omitempty"`
	Echoes            int          `json:"echoes,omitempty"`
	Relics            []string     `json:"relics,omitempty"`
	ID                string       `json:"id"`
	Level             int          `json:"level"`
	Room              int          `json:"room"`
	Phase             string       `json:"phase"`
	Paused            bool         `json:"paused"`
	Tick              int          `json:"tick"`
	Seq               int64        `json:"seq"`
	Seed              uint64       `json:"seed"`
	Player            Player       `json:"player"`
	Enemies           []Enemy      `json:"enemies"`
	Templates         []Enemy      `json:"templates"`
	Platforms         []Platform   `json:"platforms"`
	Projectiles       []Projectile `json:"projectiles"`
	Offers            []string     `json:"offers"`
	Blessings         []string     `json:"blessings"`
	Events            []Event      `json:"events"`
	EventSerial       int          `json:"event_serial"`
	Risks             int          `json:"risks"`
	Settled           bool         `json:"settled"`
	RewardStones      int64        `json:"reward_stones"`
	RewardCultivation int64        `json:"reward_cultivation"`
}
type Config struct {
	ID       string
	Level    int
	Seed     uint64
	Player   battle.Actor
	Monsters []Enemy
}

var Blessings = []string{"edge", "vitality", "guard", "spring", "leech", "focus"}

func New(c Config) *Run {
	a := c.Player
	if a.Auto.Power <= 0 {
		a.Auto = battle.Attack{Name: "普通攻击", Power: 1, Element: "physical"}
	}
	t := battle.Attack{Name: "破风剑气", Power: 1.7, MP: 8, Cooldown: 3, Element: "physical"}
	if len(a.Attacks) > 0 {
		t = a.Attacks[0]
	}
	r := &Run{ID: c.ID, Level: c.Level, Room: 1, Phase: "fighting", Seed: max(1, c.Seed), Templates: c.Monsters, Blessings: []string{}, Player: Player{X: 120, Facing: 1, HP: a.CurrentHP, MP: a.CurrentMP, MaxHP: a.Stats.HP, MaxMP: a.Stats.MP, Attack: a.Stats.Physical, Defense: a.Stats.Defense, Stats: a.Stats, Auto: a.Auto, Technique: t}}
	room(r, "steady")
	return r
}
func (r *Run) random(n int) int {
	r.Seed ^= r.Seed << 13
	r.Seed ^= r.Seed >> 7
	r.Seed ^= r.Seed << 17
	return int(r.Seed % uint64(n))
}
func room(r *Run, route string) {
	r.Player.X, r.Player.Y, r.Player.VY = 120, 0, 0
	r.Player.AttackCD, r.Player.SkillCD, r.Player.DashCD, r.Player.Dashing = 0, 0, 0, 0
	r.Player.Invulnerable = 0
	r.Player.Swing = 0
	r.Player.SwingKind = ""
	r.Projectiles = []Projectile{}
	r.Enemies = []Enemy{}
	r.Offers = nil
	r.Platforms = []Platform{{X: 350, W: 230, Y: 100}, {X: 900, W: 190, Y: 140}, {X: 1450, W: 220, Y: 100}}
	if r.Room%2 == 0 {
		r.Platforms = []Platform{{X: 470, W: 200, Y: 120}, {X: 1080, W: 260, Y: 100}}
	}
	if len(r.Templates) == 0 {
		return
	}
	count := 2
	if r.Room == 5 {
		count = 1
	}
	for i := 0; i < count; i++ {
		idx := r.random(max(1, len(r.Templates)-1))
		if r.Room == 5 {
			idx = len(r.Templates) - 1
		}
		e := r.Templates[idx]
		e.X = float64(680 + i*530 + r.random(100))
		e.Facing = -1
		e.Cooldown = 20 + i*10
		e.HP = e.Stats.HP
		if route == "risk" {
			e.HP = int(math.Ceil(float64(e.HP) * 1.3))
		}
		e.MaxHP = e.HP
		r.Enemies = append(r.Enemies, e)
	}
	makeLandmark(r)
}
func emit(r *Run, x, y float64, text, kind string) {
	r.EventSerial++
	r.Events = append(r.Events, Event{ID: r.EventSerial, X: x, Y: y, Text: text, Kind: kind})
	if len(r.Events) > 12 {
		r.Events = r.Events[len(r.Events)-12:]
	}
}
func hurt(r *Run, n int) {
	p := &r.Player
	if p.Invulnerable > 0 || p.HP <= 0 {
		return
	}
	if owns(r, "jade") {
		n = max(1, n-3)
	}
	p.HP = max(0, p.HP-n)
	p.Invulnerable = 12
	emit(r, p.X, p.Y+70, "受击", "hurt")
	if p.HP == 0 {
		r.Phase = "defeated"
	}
}
func strike(r *Run, skill bool) {
	p := &r.Player
	a := p.Auto
	reach := float64(105)
	height := float64(85)
	if owns(r, "windblade") {
		reach = 150
	}
	if skill {
		a = p.Technique
		reach = 330
		height = 170
	}
	s := p.Stats
	s.Physical *= 1 + p.PowerBonus
	s.Magic *= 1 + p.PowerBonus
	hit := false
	for i := range r.Enemies {
		e := &r.Enemies[i]
		dx := e.X - p.X
		if e.HP <= 0 || math.Abs(dx) > reach || dx*float64(p.Facing) < -22 || p.Y > height {
			continue
		}
		d := battle.Damage(a, s, e.Stats)
		if !skill && p.Combo == 3 {
			d = int(math.Ceil(float64(d) * 1.3))
		}
		e.HP = max(0, e.HP-d)
		hit = true
		emit(r, e.X, 65, itoa(d), "hit")
		if e.HP == 0 && p.Vampire > 0 {
			p.HP = min(p.MaxHP, p.HP+p.Vampire)
		}
	}
	if hit && !skill && p.Combo == 3 && owns(r, "lotus") {
		p.HP = min(p.MaxHP, p.HP+max(1, p.MaxHP/50))
	}
	// Preserve the restorative role of equipped techniques in the action engine.
	if skill {
		switch a.Effect {
		case "heal":
			p.HP = min(p.MaxHP, p.HP+max(1, p.MaxHP/10))
		case "restoremp":
			p.MP = min(p.MaxMP, p.MP+max(1, p.MaxMP/10))
		case "shield", "shield20":
			p.Invulnerable = max(p.Invulnerable, 8)
		}
	}
}
func itoa(n int) string { // Small integer formatting without per-frame fmt overhead.
	if n == 0 {
		return "0"
	}
	b := [24]byte{}
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}
func Step(r *Run, in Input) {
	if r.Phase != "fighting" || r.Paused {
		return
	}
	r.Tick++
	p := &r.Player
	p.AttackCD = max(0, p.AttackCD-1)
	p.SkillCD = max(0, p.SkillCD-1)
	p.DashCD = max(0, p.DashCD-1)
	p.Invulnerable = max(0, p.Invulnerable-1)
	p.Swing = max(0, p.Swing-1)
	if p.Swing == 0 {
		p.SwingKind = ""
	}
	if in.Move != 0 && p.Dashing == 0 {
		p.Facing = in.Move
	}
	grounded := p.Y == 0
	for _, v := range r.Platforms {
		if p.Y == v.Y && p.X >= v.X && p.X <= v.X+v.W {
			grounded = true
		}
	}
	if in.Jump && grounded {
		p.VY = 660
	}
	if in.Dash && p.DashCD == 0 {
		p.Dashing = 5
		p.DashCD = 24
		p.DashSerial++
		if owns(r, "windstep") {
			p.DashCD = 18
		}
		p.Invulnerable = max(p.Invulnerable, 5)
	}
	speed := float64(in.Move) * 13
	dashing := p.Dashing > 0
	if dashing {
		speed = float64(p.Facing) * 36
		p.Dashing--
	}
	p.X = math.Max(24, math.Min(Width-24, p.X+speed))
	beforeY := p.Y
	p.VY -= 60
	p.Y += p.VY * .05
	if p.VY <= 0 {
		for _, v := range r.Platforms {
			if p.X >= v.X && p.X <= v.X+v.W && beforeY >= v.Y && p.Y <= v.Y {
				p.Y = v.Y
				p.VY = 0
				break
			}
		}
	}
	if p.Y <= 0 {
		p.Y = 0
		p.VY = 0
	}
	if dashing && owns(r, "thunder") {
		thunder(r)
	}
	if in.Attack && p.AttackCD == 0 {
		p.Combo = p.Combo%3 + 1
		p.AttackCD = 9
		p.Swing = 6
		p.SwingKind = "attack"
		strike(r, false)
	}
	if in.Skill && p.SkillCD == 0 && p.MP >= p.Technique.MP {
		p.MP -= p.Technique.MP
		p.SkillCD = max(12, p.Technique.Cooldown*20)
		p.Swing = 9
		p.SwingKind = "skill"
		strike(r, true)
	}
	// A little active regeneration keeps long runs from becoming MP dead ends.
	if r.Tick%60 == 0 {
		n := 2
		if owns(r, "spirit") {
			n = 4
		}
		p.MP = min(p.MaxMP, p.MP+n)
	}
	for i := range r.Enemies {
		e := &r.Enemies[i]
		if e.HP <= 0 {
			continue
		}
		dx := p.X - e.X
		if e.Windup > 0 {
			e.Windup--
			if e.Windup == 0 {
				def := p.Stats
				def.Defense *= 1 + p.GuardBonus
				d := battle.Damage(battle.Attack{Power: 1, Element: "physical"}, e.Stats, def)
				if e.Ranged {
					r.Projectiles = append(r.Projectiles, Projectile{X: e.X, Y: 28, VX: float64(e.Facing) * 330, Damage: d, Life: 90})
				} else {
					reach := float64(110)
					if e.BossSweep {
						reach = 260
					}
					if math.Abs(dx) < reach && dx*float64(e.Facing) >= -24 && p.Y < 55 {
						hurt(r, d)
					}
				}
				e.Cooldown = 26
				e.BossSweep = false
			}
			continue
		}
		e.Cooldown = max(0, e.Cooldown-1)
		e.Facing = 1
		if dx < 0 {
			e.Facing = -1
		}
		reach := float64(85)
		if e.Ranged {
			reach = 420
		}
		if math.Abs(dx) > reach {
			e.X += float64(e.Facing) * float64(4+r.Room/2)
		}
		if math.Abs(dx) < reach+20 && e.Cooldown == 0 {
			if e.Boss {
				e.BossAttacks = (e.BossAttacks + 1) % 3
				e.BossSweep = e.BossAttacks == 0
			}
			e.Windup = 14
			if e.BossSweep {
				e.Windup = 26
			} else if e.Boss {
				e.Windup = 18
			}
		}
	}
	shots := r.Projectiles[:0]
	for _, b := range r.Projectiles {
		b.X += b.VX * .05
		b.Life--
		if math.Abs(b.X-p.X) < 28 && b.Y > p.Y && b.Y < p.Y+62 {
			hurt(r, b.Damage)
			continue
		}
		if b.Life > 0 && b.X > 0 && b.X < Width {
			shots = append(shots, b)
		}
	}
	r.Projectiles = shots
	if r.Phase != "fighting" {
		return
	}
	creditEchoes(r)
	if in.Interact && r.Landmark != nil && !r.Landmark.Used && math.Abs(p.X-r.Landmark.X) <= 96 && p.Y <= 60 {
		r.Phase = "encounter"
		return
	}
	alive := false
	for _, e := range r.Enemies {
		alive = alive || e.HP > 0
	}
	if !alive && p.X >= 1800 {
		if r.Room == 5 {
			r.Phase = "cleared"
			return
		}
		r.Phase = "choice"
		pool := append([]string{}, Blessings...)
		for range 3 {
			idx := r.random(len(pool))
			r.Offers = append(r.Offers, pool[idx])
			pool = append(pool[:idx], pool[idx+1:]...)
		}
	}
}

func Choose(r *Run, blessing, route string) error {
	if r.Phase != "choice" {
		return errors.New("尚未到达岔路")
	}
	found := false
	for _, v := range r.Offers {
		found = found || v == blessing
	}
	if !found || (route != "steady" && route != "risk" && route != "rest") {
		return errors.New("请选择本次提供的祝福与路线")
	}
	p := &r.Player
	switch blessing {
	case "edge":
		p.PowerBonus += .18
	case "vitality":
		n := max(1, p.Stats.HP/5)
		p.MaxHP += n
		p.HP = min(p.MaxHP, p.HP+n)
	case "guard":
		p.GuardBonus += .3
	case "spring":
		p.HP = min(p.MaxHP, p.HP+max(1, p.MaxHP/3))
	case "leech":
		p.Vampire += max(1, p.MaxHP/25)
	case "focus":
		n := max(4, p.Stats.MP/4)
		p.MaxMP += n
		p.MP = min(p.MaxMP, p.MP+n)
	}
	p.Attack = p.Stats.Physical * (1 + p.PowerBonus)
	p.Defense = p.Stats.Defense * (1 + p.GuardBonus)
	if route == "rest" {
		p.HP = min(p.MaxHP, p.HP+max(1, p.MaxHP/5))
	}
	if route == "risk" {
		r.Risks++
	}
	r.Blessings = append(r.Blessings, blessing)
	r.Room++
	r.Phase = "fighting"
	room(r, route)
	return nil
}
