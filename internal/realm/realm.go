package realm

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/big"
	"slices"
	"strings"
	"time"
	"xianxia-idle/internal/action"
	"xianxia-idle/internal/battle"
	"xianxia-idle/internal/content"
)

var Catalog = content.Data()
var actions = func() map[string]content.Action {
	m := map[string]content.Action{}
	for _, a := range Catalog.Actions {
		m[a.ID] = a
	}
	return m
}()
var thresholds = content.Thresholds()
var skillIDs = []string{"herb", "wood", "mining", "beast", "alchemy", "talisman", "cooking", "smithing", "tailoring", "point", "enhance", "meditate", "combat"}
var branchIDs = []string{"sword", "saber", "spear", "bow", "crossbow", "artifact", "arcane", "metal", "wood", "water", "fire", "earth"}
var dimensions = []string{"physique", "mind", "attack", "guard"}
var Invalid = errors.New("操作无效")

type Track struct {
	Level    int    `json:"level"`
	XP       string `json:"xp"`
	NextXP   string `json:"next_xp"`
	Progress string `json:"progress"`
}

func number(s string) *big.Int {
	n, ok := new(big.Int).SetString(s, 10)
	if !ok || n.Sign() < 0 {
		return new(big.Int)
	}
	return n
}
func Progress(x string) Track {
	xp := number(x)
	last := new(big.Int)
	next := new(big.Int)
	level := 1
	delta := new(big.Int)
	for i := 1; i < len(thresholds); i++ {
		next = number(thresholds[i])
		if xp.Cmp(next) < 0 {
			return Track{level, xp.String(), new(big.Int).Sub(next, last).String(), new(big.Int).Sub(xp, last).String()}
		}
		delta.Sub(next, last)
		last.Set(next)
		level++
	}
	for {
		delta.Add(new(big.Int).Mul(delta, big.NewInt(108)), big.NewInt(99)).Div(delta, big.NewInt(100))
		next.Add(last, delta)
		if xp.Cmp(next) < 0 {
			return Track{level, xp.String(), delta.String(), new(big.Int).Sub(xp, last).String()}
		}
		last.Set(next)
		level++
	}
}

type Equipment struct {
	ID      string `json:"id"`
	ItemID  string `json:"item_id"`
	Enhance int    `json:"enhance"`
	Element string `json:"element"`
}
type Job struct {
	ActionID    string `json:"action_id"`
	Count       int    `json:"count"`
	SkipMissing bool   `json:"skip_missing"`
	TargetID    string `json:"target_id"`
	Element     string `json:"element"`
}
type Current struct {
	Trial         *TrialRun `json:"trial,omitempty"`
	BlockedReason string    `json:"blocked_reason,omitempty"`
	Job
	Phase        string           `json:"phase"`
	BattleEvents []string         `json:"battle_events,omitempty"`
	RemainingMS  int64            `json:"remaining_ms"`
	DurationMS   int64            `json:"duration_ms"`
	Reserved     map[string]int64 `json:"reserved,omitempty"`
	Cost         int64            `json:"cost,omitempty"`
	Fight        *battle.Fight    `json:"fight,omitempty"`
	PotionUsed   bool             `json:"potion_used,omitempty"`
}
type Preset struct {
	Equipped    map[string]string `json:"equipped"`
	Loadout     []string          `json:"loadout"`
	Passives    []string          `json:"passives"`
	Branch      string            `json:"branch"`
	Consumables map[string]string `json:"consumables"`
}
type State struct {
	Expedition          *Expedition            `json:"expedition,omitempty"`
	ExpeditionClears    int64                  `json:"expedition_clears,omitempty"`
	Homestead           *Homestead             `json:"homestead,omitempty"`
	Trials              map[string]TrialRecord `json:"trials,omitempty"`
	CommissionBoard     *CommissionBoard       `json:"commission_board,omitempty"`
	CombatWins          map[string]int64       `json:"combat_wins,omitempty"`
	JourneyClaims       map[string]bool        `json:"journey_claims,omitempty"`
	FavoriteRecipes     []string               `json:"favorite_recipes,omitempty"`
	ProductionPlans     map[string]int         `json:"production_plans,omitempty"`
	RoundResults        []RoundResult          `json:"round_results"`
	Name                string                 `json:"name"`
	Stones              int64                  `json:"stones"`
	Cultivation         int64                  `json:"cultivation"`
	Skills              map[string]Track       `json:"skills"`
	Dimensions          map[string]Track       `json:"dimensions"`
	Branches            map[string]Track       `json:"branches"`
	Inventory           map[string]int64       `json:"inventory"`
	Equipment           []Equipment            `json:"equipment"`
	Equipped            map[string]string      `json:"equipped"`
	KnownTechniques     []string               `json:"known_techniques"`
	Loadout             []string               `json:"loadout"`
	Passives            []string               `json:"passives"`
	Presets             map[string]Preset      `json:"presets"`
	Consumables         map[string]string      `json:"consumables"`
	BossWins            map[string]bool        `json:"boss_wins"`
	WinProgress         map[string]int         `json:"win_progress"`
	Mastery             map[string]int64       `json:"mastery"`
	Completed           map[string]int         `json:"completed"`
	HP                  int                    `json:"hp"`
	MP                  int                    `json:"mp"`
	Deaths              int                    `json:"deaths"`
	MaxHP               int                    `json:"max_hp"`
	MaxMP               int                    `json:"max_mp"`
	Queue               []Job                  `json:"queue"`
	Current             *Current               `json:"current"`
	Branch              string                 `json:"branch"`
	MeditationDimension string                 `json:"meditation_dimension"`
	Events              []string               `json:"events"`
	Last                time.Time              `json:"last"`
	Seed                string                 `json:"seed,omitempty"`
	Rolls               uint64                 `json:"rolls,omitempty"`
	Serial              uint64                 `json:"serial"`
	TeaCharges          map[string]int         `json:"tea_charges"`
	Remainders          map[string]float64     `json:"remainders"`
	Food                string                 `json:"food"`
	FoodCharges         int                    `json:"food_charges"`
}
type Cmd struct {
	EncounterID   string        `json:"encounter_id,omitempty"`
	OptionID      string        `json:"option_id,omitempty"`
	ActionInput   *action.Input `json:"action_input,omitempty"`
	RunID         string        `json:"run_id,omitempty"`
	Level         int           `json:"level,omitempty"`
	Room          int           `json:"room,omitempty"`
	Blessing      string        `json:"blessing,omitempty"`
	Route         string        `json:"route,omitempty"`
	FacilityID    string        `json:"facility_id,omitempty"`
	ExpectedRank  *int          `json:"expected_rank,omitempty"`
	TrialVow      string        `json:"trial_vow,omitempty"`
	TrialID       string        `json:"trial_id,omitempty"`
	CommissionID  string        `json:"commission_id,omitempty"`
	OfferID       string        `json:"offer_id,omitempty"`
	JourneyID     string        `json:"journey_id,omitempty"`
	ExpectedQueue []Job         `json:"expected_queue,omitempty"`
	ExpectedJob   *Job          `json:"expected_job,omitempty"`
	Type          string        `json:"type"`
	ActionID      string        `json:"action_id"`
	Count         int           `json:"count"`
	TargetID      string        `json:"target_id"`
	Element       string        `json:"element"`
	SkipMissing   bool          `json:"skip_missing"`
	ItemID        string        `json:"item_id"`
	Quantity      int64         `json:"quantity"`
	Price         int64         `json:"price"`
	ListingID     string        `json:"listing_id"`
	Slot          string        `json:"slot"`
	IDs           []string      `json:"ids"`
	Name          string        `json:"name"`
	Index         int           `json:"index"`
	To            int           `json:"to"`
	Dimension     string        `json:"dimension"`
	Branch        string        `json:"branch"`
}

func New(name, seed string, now time.Time) *State {
	p := &State{Name: name, Stones: 20, Skills: map[string]Track{}, Dimensions: map[string]Track{}, Branches: map[string]Track{}, Inventory: map[string]int64{}, Equipped: map[string]string{}, Equipment: []Equipment{}, KnownTechniques: []string{}, Loadout: []string{}, Passives: []string{}, Presets: map[string]Preset{}, Consumables: map[string]string{}, BossWins: map[string]bool{}, WinProgress: map[string]int{}, Mastery: map[string]int64{}, Completed: map[string]int{}, Queue: []Job{}, Branch: "sword", MeditationDimension: "physique", Last: now, Seed: seed, TeaCharges: map[string]int{}, Remainders: map[string]float64{}, Events: []string{"踏入仙途，百艺皆可修行"}}
	for _, id := range skillIDs {
		p.Skills[id] = Progress("0")
	}
	for _, id := range dimensions {
		p.Dimensions[id] = Progress("0")
	}
	for _, id := range branchIDs {
		p.Branches[id] = Progress("0")
	}
	Refresh(p)
	p.HP = p.MaxHP
	p.MP = p.MaxMP
	refreshCommissions(p, now)
	return p
}
func Clone(p *State) *State {
	if p == nil {
		return nil
	}
	b, _ := json.Marshal(p)
	var q State
	json.Unmarshal(b, &q)
	return &q
}
func Public(p *State) *State {
	q := Clone(p)
	q.Seed = ""
	q.Rolls = 0
	if q.Current != nil {
		q.Current.Reserved = nil
		q.Current.Cost = 0
	}
	return q
}
func add(m map[string]Track, id string, xp int64) {
	v := m[id]
	n := number(v.XP)
	n.Add(n, big.NewInt(xp))
	m[id] = Progress(n.String())
}
func log(p *State, s string) {
	p.Events = append(p.Events, s)
	if len(p.Events) > 80 {
		p.Events = p.Events[len(p.Events)-80:]
	}
}
func (p *State) roll(n int) int {
	if n <= 1 {
		return 0
	}
	for {
		p.Rolls++
		h := sha256.Sum256([]byte(fmt.Sprintf("%s:%d", p.Seed, p.Rolls)))
		v := binary.LittleEndian.Uint64(h[:8])
		limit := ^uint64(0) - (^uint64(0) % uint64(n))
		if v < limit {
			return int(v % uint64(n))
		}
	}
}
func gear(p *State, id string) *Equipment {
	for i := range p.Equipment {
		if p.Equipment[i].ID == id {
			return &p.Equipment[i]
		}
	}
	return nil
}
func has(a []string, id string) bool {
	for _, x := range a {
		if x == id {
			return true
		}
	}
	return false
}
func elemental(id string) bool { return has([]string{"metal", "wood", "water", "fire", "earth"}, id) }
func stats(p *State) battle.Stats {
	v := battle.Stats{HP: 80 + 12*p.Dimensions["physique"].Level, MP: 30 + 8*p.Dimensions["mind"].Level, Physical: float64(8 + 3*p.Dimensions["attack"].Level), Magic: float64(8 + 3*p.Dimensions["mind"].Level), Defense: float64(4 + 2*p.Dimensions["guard"].Level), Accuracy: 10 + .4*float64(p.Dimensions["attack"].Level) + .2*float64(p.Dimensions["mind"].Level), Evasion: 10 + .35*float64(p.Dimensions["physique"].Level) + .15*float64(p.Dimensions["guard"].Level), Resists: map[string]float64{}}
	for slot, id := range p.Equipped {
		g := gear(p, id)
		if g == nil {
			continue
		}
		it := Catalog.Items[g.ItemID]
		mult := 1 + .02*float64(g.Enhance)
		v.HP += it.HP
		v.MP += it.MP
		v.Physical += float64(it.Attack) * mult
		v.Magic += float64(it.Magic) * mult
		v.Defense += float64(it.Defense) * mult
		if slot == "armor" && elemental(g.Element) {
			v.Resists[g.Element] += it.Power
		}
	}
	for _, id := range p.Passives {
		switch Catalog.Techniques[id].Effect {
		case "accuracy_4":
			v.Accuracy += 4
		case "evasion_4":
			v.Evasion += 4
		case "defense_8":
			v.Defense += 8
		case "mp_40":
			v.MP += 40
		}
	}
	if p.FoodCharges > 0 {
		v.HP += Catalog.Items[p.Food].HP
	}
	return v
}
func Refresh(p *State) {
	v := stats(p)
	p.MaxHP = v.HP
	p.MaxMP = v.MP
	p.HP = min(p.HP, p.MaxHP)
	p.MP = min(p.MP, p.MaxMP)
}
func masteryBonus(p *State, id string) float64 {
	seconds := p.Mastery[id]
	level := 0
	for seconds >= int64(100+25*level) {
		seconds -= int64(100 + 25*level)
		level++
	}
	if level >= 50 {
		return .08
	}
	if level >= 25 {
		return .05
	}
	if level >= 10 {
		return .02
	}
	return 0
}
func tea(p *State, typ string) float64 {
	slot := "tea_" + typ
	id := p.Consumables[slot]
	it := Catalog.Items[id]
	if id == "" || it.Effect != slot {
		return 0
	}
	if p.TeaCharges[slot] <= 0 {
		if p.Inventory[id] <= 0 {
			return 0
		}
		p.Inventory[id]--
		p.TeaCharges[slot] = it.Charges
	}
	p.TeaCharges[slot]--
	return it.Power
}
func duration(p *State, a content.Action, speedTea float64) int64 {
	tool := 0.0
	if g := gear(p, p.Equipped["tool"]); g != nil {
		it := Catalog.Items[g.ItemID]
		if it.Branch == a.Skill {
			tool = it.Speed
		}
	}
	reduce := (1 - speedTea) * (1 - masteryBonus(p, a.ID)) / (1 + .01*float64(max(0, p.Skills[a.Skill].Level-a.Level)))
	return int64(max(1, math.Ceil(float64(a.Seconds)/(1+tool)*math.Max(.5, reduce)))) * 1000
}
func check(p *State, j Job) error {
	a, ok := actions[j.ActionID]
	if !ok || j.Count < 0 || j.Count > 100000 {
		return Invalid
	}
	if a.Kind != "combat" && a.Kind != "boss" && a.Kind != "meditate" && a.Kind != "point" && a.Kind != "enhance" && p.Skills[a.Skill].Level < a.Level {
		return fmt.Errorf("需要 %s 达到 %d 级", a.Skill, a.Level)
	}
	if a.Kind == "meditate" && !p.BossWins[a.Zone] {
		return errors.New("先击败该区域首领，解锁吐纳")
	}
	if a.Kind == "boss" && p.WinProgress[a.Zone] < 10 {
		return errors.New("先在该区域取得十场普通战斗胜利")
	}
	if a.Kind == "enhance" {
		g := gear(p, j.TargetID)
		if g == nil || Catalog.Items[g.ItemID].Level != a.Level || g.Enhance >= 5 {
			return errors.New("请选择同档装备，祭炼上限为 +5")
		}
	}
	if j.TargetID != "" && a.Kind != "enhance" {
		return errors.New("该行动不需要目标装备")
	}
	return nil
}
func begin(p *State, j Job) error {
	if err := check(p, j); err != nil {
		return err
	}
	a := actions[j.ActionID]
	c := &Current{Job: j, Phase: "working", Reserved: map[string]int64{}}
	if a.Kind == "combat" || a.Kind == "boss" {
		c.Phase = "preparing"
		c.DurationMS = int64(a.Seconds) * 1000
		c.RemainingMS = c.DurationMS
		p.Current = c
		return nil
	}
	for id, n := range a.Inputs {
		if p.Inventory[id] < n {
			return fmt.Errorf("材料不足：%s", Catalog.Items[id].Name)
		}
	}
	if p.Stones < a.Cost {
		return errors.New("灵石不足")
	}
	for id, n := range a.Inputs {
		p.Inventory[id] -= n
		c.Reserved[id] = n
	}
	p.Stones -= a.Cost
	c.Cost = a.Cost
	p.Remainders["round_xp"] = tea(p, "xp") + homesteadXPBonus(p, a)
	p.Remainders["round_yield"] = tea(p, "yield")
	c.DurationMS = duration(p, a, tea(p, "speed"))
	c.RemainingMS = c.DurationMS
	p.Current = c
	return nil
}
func refund(p *State) {
	if c := p.Current; c != nil {
		for id, n := range c.Reserved {
			p.Inventory[id] += n
		}
		p.Stones += c.Cost
	}
	p.Current = nil
}
func produce(p *State, id string, n int) {
	it := Catalog.Items[id]
	if it.Slot != "" {
		for i := 0; i < n; i++ {
			p.Serial++
			p.Equipment = append(p.Equipment, Equipment{ID: fmt.Sprintf("eq_%d", p.Serial), ItemID: id, Element: it.Element})
		}
	} else {
		p.Inventory[id] += int64(n)
	}
}
func complete(p *State) {
	before := captureReward(p)
	outcome := "success"
	actionID := p.Current.ActionID
	defer func() { recordReward(p, actionID, outcome, before) }()
	c := p.Current
	a := actions[c.ActionID]
	success := true
	if a.Kind == "point" || a.Kind == "enhance" {
		cap := .99
		if a.Kind == "enhance" {
			cap = .95
		}
		chance := math.Min(cap, a.Chance+.0025*float64(p.Skills[a.Skill].Level-1))
		success = p.roll(10000) < int(chance*10000)
	}
	xp := a.XP
	if !success {
		outcome = "failure"
		xp = (xp + 1) / 2
		log(p, a.Name+"失败，投入材料已消耗")
	} else {
		output := a.Output
		if len(a.RandomOutputs) > 0 {
			output = a.RandomOutputs[p.roll(len(a.RandomOutputs))]
		}
		if output != "" {
			n := a.Min + p.roll(a.Max-a.Min+1)
			extra := p.Remainders["yield:"+a.ID] + float64(n)*p.Remainders["round_yield"]
			n += int(extra)
			p.Remainders["yield:"+a.ID] = extra - math.Floor(extra)
			produce(p, output, n)
			log(p, fmt.Sprintf("%s完成：%s ×%d", a.Name, Catalog.Items[output].Name, n))
		}
		if a.Kind == "enhance" {
			gear(p, c.TargetID).Enhance++
			log(p, "祭炼成功 +1")
		}
		p.Cultivation += a.Cultivation
		if a.Kind == "meditate" {
			tier := 0
			for i, l := range []int{1, 10, 20, 35, 50, 65, 80} {
				if a.Level == l {
					tier = i
				}
			}
			add(p.Dimensions, p.MeditationDimension, []int64{6, 30, 120, 440, 1400, 3600, 9000}[tier])
		}
		p.Completed[a.ID]++
		if a.BonusEvery > 0 && p.Completed[a.ID]%a.BonusEvery == 0 {
			produce(p, a.BonusItem, 1)
		}
	}
	extra := float64(xp)*p.Remainders["round_xp"] + p.Remainders["xp:"+a.Skill]
	// Keep decimal percentage bonuses stable at whole-XP boundaries.
	extra = math.Round(extra*1e9) / 1e9
	add(p.Skills, a.Skill, xp+int64(extra))
	p.Remainders["xp:"+a.Skill] = extra - math.Floor(extra)
	p.Mastery[a.ID] += c.DurationMS / 1000
	Refresh(p)
	c.Reserved = nil
	c.Cost = 0
	next(p)
}
func next(p *State) {
	j := p.Current.Job
	p.Current = nil
	if j.Count > 0 {
		j.Count--
		if j.Count == 0 {
			return
		}
	}
	p.Queue = append([]Job{j}, p.Queue...)
}
func startQueued(p *State) {
	for n := 0; n < 6 && p.Current == nil && len(p.Queue) > 0; n++ {
		j := p.Queue[0]
		p.Queue = p.Queue[1:]
		if err := begin(p, j); err != nil {
			if j.SkipMissing {
				log(p, "跳过："+err.Error())
				continue
			}
			p.Current = &Current{Job: j, Phase: "missing", BlockedReason: err.Error()}
			log(p, err.Error())
			return
		}
	}
}
func monster(id string) content.Monster {
	return Catalog.Monsters[strings.Replace(id, "combat_", "monster_", 1)]
}
func compatible(p *State, t content.Technique) bool {
	g := gear(p, p.Equipped["weapon"])
	if g == nil {
		return false
	}
	b := Catalog.Items[g.ItemID].Branch
	return t.Branch == b || (t.Branch == "arcane" && (b == "arcane" || elemental(b)))
}
func pruneLoadout(p *State) {
	out := []string{}
	for _, id := range p.Loadout {
		if compatible(p, Catalog.Techniques[id]) {
			out = append(out, id)
		}
	}
	p.Loadout = out
}
func combatStart(p *State) {
	c := p.Current
	m := monster(c.ActionID)
	if p.FoodCharges <= 0 {
		id := p.Consumables["food"]
		if p.Inventory[id] > 0 {
			p.Inventory[id]--
			p.Food = id
			p.FoodCharges = Catalog.Items[id].Charges
		}
	}
	Refresh(p)
	v := stats(p)
	pa := battle.Actor{Stats: v, CurrentHP: p.HP, CurrentMP: p.MP, Auto: battle.Attack{Name: "普通攻击", Power: 1, Element: "physical"}}
	if g := gear(p, p.Equipped["weapon"]); g != nil {
		it := Catalog.Items[g.ItemID]
		pa.Auto.Element = it.Element
		if pa.Auto.Element == "arcane" {
			pa.Auto.Element = "none"
		}
	}
	if p.FoodCharges > 0 {
		pa.FoodHeal = Catalog.Items[p.Food].Power
		p.FoodCharges--
	}
	for _, id := range p.Loadout {
		t := Catalog.Techniques[id]
		if !compatible(p, t) {
			continue
		}
		pa.Attacks = append(pa.Attacks, battle.Attack{ID: id, Name: t.Name, Element: normalizeElement(t.Element), Power: t.Power, MP: t.MP, Cooldown: t.Cooldown, Effect: normalize(t.Effect)})
	}
	ma := battle.Actor{Stats: battle.Stats{HP: m.HP, MP: m.MP, Physical: float64(m.Physical), Magic: float64(m.Magic), Defense: float64(m.Defense), Accuracy: m.Accuracy, Evasion: m.Evasion, Resists: m.Resists}, Auto: battle.Attack{Name: m.AutoName, Element: m.AutoElement, Power: m.AutoPower}, Attacks: []battle.Attack{{Name: m.SkillName, Element: m.SkillElement, Power: m.SkillPower, MP: m.SkillMP, Effect: normalize(m.Effect)}}}
	c.Fight = battle.New(pa, ma)
	id := p.Consumables["talisman"]
	if !currentTrialVow(c).NoTalisman && p.Inventory[id] > 0 {
		p.Inventory[id]--
		it := Catalog.Items[id]
		switch it.Effect {
		case "restore_mp":
			c.Fight.Player.Actor.CurrentMP = min(v.MP, pa.CurrentMP+int(it.Power))
		case "shield", "shield_mp":
			c.Fight.Player.TalismanShield = int(it.Power)
			if it.Effect == "shield_mp" {
				c.Fight.Player.Actor.CurrentMP = min(v.MP, pa.CurrentMP+200)
			}
		case "accuracy_down":
			c.Fight.Monster.Actor.Stats.Accuracy -= it.Power
		case "defense_down":
			c.Fight.Monster.Actor.Stats.Defense *= 1 - it.Power
		case "fire":
			c.Fight.Monster.Actor.CurrentHP = max(1, m.HP-battle.Damage(battle.Attack{Element: "fire", Power: it.Power}, v, ma.Stats))
		}
	}
	c.Phase = "fighting"
	c.BattleEvents = nil
	c.DurationMS = 1000
	c.RemainingMS = 1000
	c.PotionUsed = false
}
func normalizeElement(e string) string {
	if e == "arcane" {
		return "none"
	}
	return e
}
func normalize(e string) string {
	switch e {
	case "armor_break":
		return "armorbreak"
	case "pierce_20":
		return "pierce20"
	case "pierce_30":
		return "pierce30"
	case "restore_mp":
		return "restoremp"
	case "mist":
		return "evasiondebuff"
	}
	return e
}
func combatStep(p *State) {
	c := p.Current
	f := c.Fight
	if !currentTrialVow(c).NoPotion && !c.PotionUsed && f.Player.Actor.CurrentMP*100 <= f.Player.Actor.Stats.MP*30 {
		id := p.Consumables["potion"]
		if p.Inventory[id] > 0 {
			p.Inventory[id]--
			c.PotionUsed = true
			f.Player.Actor.CurrentMP = min(f.Player.Actor.Stats.MP, f.Player.Actor.CurrentMP+int(math.Ceil(float64(f.Player.Actor.Stats.MP)*Catalog.Items[id].Power)))
		}
	}
	r := battle.Step(f, p.roll)
	p.HP = r.PlayerHP
	p.MP = r.PlayerMP
	for _, e := range r.Events {
		log(p, e)
	}
	c.BattleEvents = append(c.BattleEvents, r.Events...)
	if len(c.BattleEvents) > 24 {
		c.BattleEvents = c.BattleEvents[len(c.BattleEvents)-24:]
	}
	if !r.Done {
		c.RemainingMS = 1000
		return
	}
	if c.Trial != nil {
		trialCombatResult(p, r)
		return
	}
	if r.Done {
		before := captureReward(p)
		actionID := c.ActionID
		outcome := "defeat"
		if r.Win {
			outcome = "success"
		} else if r.Retreat {
			outcome = "retreat"
		}
		defer func() { recordReward(p, actionID, outcome, before) }()
	}
	if r.Win {
		m := monster(c.ActionID)
		p.Stones += m.Stones
		p.Cultivation += m.Cultivation
		add(p.Skills, "combat", m.XP)
		for _, d := range dimensions {
			add(p.Dimensions, d, m.XP)
		}
		add(p.Branches, p.Branch, m.XP)
		p.WinProgress[m.Zone]++
		if !m.Boss {
			if p.CombatWins == nil {
				p.CombatWins = map[string]int64{}
			}
			if p.CombatWins[c.ActionID] < math.MaxInt64 {
				p.CombatWins[c.ActionID]++
			}
		}
		if m.Boss {
			p.BossWins[m.Zone] = true
		}
		for _, d := range m.Drops {
			if p.roll(1000000) < int(d.Chance*1000000) {
				n := d.Min + p.roll(d.Max-d.Min+1)
				produce(p, d.Item, n)
				log(p, fmt.Sprintf("掉落 %s ×%d", Catalog.Items[d.Item].Name, n))
			}
		}
		log(p, fmt.Sprintf("击败%s，获得 %d 经验、%d 灵石", m.Name, m.XP, m.Stones))
		Refresh(p)
		next(p)
	} else if r.Retreat {
		log(p, "战斗超过120回合，撤退后继续队列")
		next(p)
	} else {
		p.Deaths++
		log(p, "战败，180秒后复活并重试")
		c.Fight = nil
		c.Phase = "reviving"
		c.DurationMS = 180000
		c.RemainingMS = 180000
	}
}

// Advance is the single clock for online and offline settlement. Incomplete time is retained.
func Advance(p *State, now time.Time) {
	refreshCommissions(p, now)
	if ExpeditionActive(p) {
		if now.After(p.Last) {
			p.Last = now
		}
		return
	}
	if !now.After(p.Last) {
		return
	}
	elapsed := now.Sub(p.Last)
	if elapsed > 8*time.Hour {
		elapsed = 8 * time.Hour
		log(p, "离线收益最多结算8小时")
	}
	ms := elapsed.Milliseconds()
	p.Last = now
	for ms > 0 {
		startQueued(p)
		if p.Current == nil {
			regen(p, ms)
			break
		}
		c := p.Current
		if c.Phase == "missing" {
			j := c.Job
			p.Current = nil
			if err := begin(p, j); err != nil {
				c.BlockedReason = err.Error()
				p.Current = c
				regen(p, ms)
				break
			}
			c = p.Current
		}
		n := min(ms, c.RemainingMS)
		if c.Trial == nil && c.Phase != "fighting" && c.Phase != "reviving" {
			regen(p, n)
		}
		ms -= n
		c.RemainingMS -= n
		if c.RemainingMS > 0 {
			break
		}
		switch c.Phase {
		case "working":
			complete(p)
		case "preparing":
			combatStart(p)
		case "fighting":
			combatStep(p)
		case "reviving":
			Refresh(p)
			p.HP = p.MaxHP
			p.MP = p.MaxMP
			if c.Trial != nil {
				p.Current = nil
				break
			}
			c.Phase = "preparing"
			c.DurationMS = int64(actions[c.ActionID].Seconds) * 1000
			c.RemainingMS = c.DurationMS
		default:
			return
		}
	}
	startQueued(p)
}
func regen(p *State, ms int64) {
	p.Remainders["regen"] += float64(ms) / 1000
	n := int(p.Remainders["regen"])
	p.Remainders["regen"] -= float64(n)
	p.HP = min(p.MaxHP, p.HP+n*int(math.Ceil(float64(p.MaxHP)*.02)))
	p.MP = min(p.MaxMP, p.MP+n*int(math.Ceil(float64(p.MaxMP)*.03)))
}
func busy(p *State) bool {
	return p.Current != nil && (p.Current.Phase == "fighting" || p.Current.Phase == "preparing" || p.Current.Phase == "reviving")
}
func Command(p *State, c Cmd, now time.Time) error {
	Advance(p, now)
	if strings.HasPrefix(c.Type, "expedition_") {
		return commandExpedition(p, c, now)
	}
	if ExpeditionActive(p) {
		return errors.New("山海行进行中，请先结束本局再进行营地操作")
	}
	if (c.Type == "queue_remove" || c.Type == "queue_move" || c.Type == "queue_update") && c.ExpectedQueue != nil && !slices.Equal(c.ExpectedQueue, p.Queue) {
		return errors.New("队列已变化，请重新选择任务")
	}
	switch c.Type {
	case "homestead_upgrade", "homestead_focus":
		return commandHomestead(p, c)
	case "trial_start":
		return startTrial(p, c.TrialID, c.TrialVow)
	case "trial_claim":
		return claimTrial(p, c.TrialID, c.TrialVow)
	case "commission_accept", "commission_claim", "commission_abandon":
		if now.Before(p.Last) {
			now = p.Last
		}
		if err := commandCommission(p, c, now); err != nil {
			return err
		}
	case "journey_claim":
		if err := claimJourney(p, c.JourneyID); err != nil {
			return err
		}
	case "start", "enqueue":
		if p.Current != nil && p.Current.Trial != nil {
			return errors.New("试炼进行中，请先退出或等待恢复结束")
		}
		j := Job{ActionID: c.ActionID, Count: c.Count, SkipMissing: c.SkipMissing, TargetID: c.TargetID, Element: c.Element}
		if err := check(p, j); err != nil {
			return err
		}
		if c.Type == "start" {
			if busy(p) && p.Current.Phase == "reviving" {
				return errors.New("复活倒计时不能跳过")
			}
			refund(p)
			return begin(p, j)
		}
		if len(p.Queue)+func() int {
			if p.Current != nil {
				return 1
			}
			return 0
		}() >= 6 {
			return errors.New("队列已满")
		}
		p.Queue = append(p.Queue, j)
	case "stop":
		if p.Current != nil && p.Current.Phase == "reviving" {
			return errors.New("复活倒计时不能跳过")
		}
		if p.Current != nil && p.Current.Trial != nil {
			if p.Current.Fight != nil {
				p.Current.Trial.Ticks += p.Current.Fight.Tick
			}
			finishTrial(p, "abandoned")
		}
		refund(p)
		p.Queue = []Job{}
	case "queue_defer":
		if p.Current == nil || p.Current.Phase != "missing" {
			return errors.New("只有暂停的行动可以移至队尾")
		}
		if len(p.Queue) == 0 {
			return errors.New("请先加入采集或其他后续行动")
		}
		p.Queue = append(p.Queue, p.Current.Job)
		p.Current = nil
		startQueued(p)
	case "queue_update":
		if c.Index < 0 || c.Index >= len(p.Queue) {
			return Invalid
		}
		j := p.Queue[c.Index]
		if c.ExpectedJob != nil && j != *c.ExpectedJob {
			return errors.New("队列已变化，请重新打开任务编辑")
		}
		j.Count = c.Count
		j.SkipMissing = c.SkipMissing
		if err := check(p, j); err != nil {
			return err
		}
		p.Queue[c.Index] = j
	case "queue_remove":
		if c.Index < 0 || c.Index >= len(p.Queue) {
			return Invalid
		}
		p.Queue = append(p.Queue[:c.Index], p.Queue[c.Index+1:]...)
	case "queue_move":
		if c.Index < 0 || c.To < 0 || c.Index >= len(p.Queue) || c.To >= len(p.Queue) {
			return Invalid
		}
		p.Queue[c.Index], p.Queue[c.To] = p.Queue[c.To], p.Queue[c.Index]
	case "branch":
		if !has(branchIDs, c.Branch) || busy(p) {
			return Invalid
		}
		if g := gear(p, p.Equipped["weapon"]); g != nil && Catalog.Items[g.ItemID].Branch != c.Branch {
			return errors.New("先卸下当前武器，再切换流派")
		}
		p.Branch = c.Branch
	case "dimension":
		if !has(dimensions, c.Dimension) {
			return Invalid
		}
		p.MeditationDimension = c.Dimension
	case "equip":
		if busy(p) {
			return errors.New("战斗期间不能换装")
		}
		g := gear(p, c.TargetID)
		if g == nil {
			return Invalid
		}
		it := Catalog.Items[g.ItemID]
		if c.Slot != "" && it.Slot != c.Slot {
			return Invalid
		}
		if it.Slot == "weapon" && p.Branches[it.Branch].Level < it.Level {
			return errors.New("对应流派等级不足")
		}
		if it.Slot == "tool" && p.Skills[it.Branch].Level < it.Level {
			return errors.New("工具对应技艺等级不足")
		}
		if (it.Slot == "armor" || it.Slot == "charm") && p.Skills["combat"].Level < it.Level {
			return errors.New("历练技艺等级不足")
		}
		p.Equipped[it.Slot] = g.ID
		if it.Slot == "weapon" {
			p.Branch = it.Branch
		}
		if it.Slot == "armor" && elemental(c.Element) {
			g.Element = c.Element
		}
		pruneLoadout(p)
	case "unequip":
		if busy(p) {
			return Invalid
		}
		delete(p.Equipped, c.Slot)
		pruneLoadout(p)
	case "use":
		it, ok := Catalog.Items[c.ItemID]
		if !ok || it.Kind != "pill" || p.Inventory[c.ItemID] <= 0 {
			return Invalid
		}
		p.Inventory[c.ItemID]--
		p.Cultivation += it.Cultivation
		log(p, "服用"+it.Name)
	case "learn":
		t, ok := Catalog.Techniques[c.ItemID]
		if !ok || has(p.KnownTechniques, t.ID) {
			return Invalid
		}
		level := p.Branches[t.Branch].Level
		if t.Passive {
			dim := t.Requirement
			if dim == "body" {
				dim = "physique"
			}
			if dim == "spirit" {
				dim = "mind"
			}
			level = p.Dimensions[dim].Level
		}
		if level < t.Level {
			return errors.New("学习等级不足")
		}
		book := "book_" + t.ID
		if p.Inventory[book] <= 0 {
			return errors.New("需要对应功法书")
		}
		p.Inventory[book]--
		p.KnownTechniques = append(p.KnownTechniques, t.ID)
	case "loadout", "passives":
		if busy(p) {
			return Invalid
		}
		limit := 4
		if c.Type == "passives" {
			limit = 2
		}
		if len(c.IDs) > limit {
			return errors.New("携带数量超限")
		}
		seen := map[string]bool{}
		for _, id := range c.IDs {
			t, ok := Catalog.Techniques[id]
			if !ok || !has(p.KnownTechniques, id) || seen[id] || t.Passive != (c.Type == "passives") {
				return Invalid
			}
			if c.Type == "loadout" && !compatible(p, t) {
				return errors.New("功法与当前武器不相容，五行法杖可携带通用术法及本行功法")
			}
			seen[id] = true
		}
		if c.Type == "loadout" {
			p.Loadout = append([]string{}, c.IDs...)
		} else {
			p.Passives = append([]string{}, c.IDs...)
		}
	case "consumable":
		if busy(p) {
			return Invalid
		}
		if !has([]string{"food", "talisman", "potion", "tea_speed", "tea_xp", "tea_yield"}, c.Slot) {
			return Invalid
		}
		if c.ItemID != "" {
			it, ok := Catalog.Items[c.ItemID]
			valid := it.Kind == c.Slot || (it.Kind == "tea" && it.Effect == c.Slot) || (c.Slot == "potion" && it.Kind == "potion")
			if !ok || !valid {
				return Invalid
			}
		}
		if p.Consumables[c.Slot] != c.ItemID {
			p.TeaCharges[c.Slot] = 0
		}
		p.Consumables[c.Slot] = c.ItemID
	case "favorite_add", "favorite_remove":
		a, ok := actions[c.ActionID]
		if !ok || a.Kind != "craft" {
			return errors.New("只能收藏制作配方")
		}
		if c.Type == "favorite_add" {
			if has(p.FavoriteRecipes, c.ActionID) {
				return nil
			}
			if len(p.FavoriteRecipes) >= 24 {
				return errors.New("常用配方最多收藏24项")
			}
			p.FavoriteRecipes = append(p.FavoriteRecipes, c.ActionID)
		} else {
			for i, id := range p.FavoriteRecipes {
				if id == c.ActionID {
					p.FavoriteRecipes = append(p.FavoriteRecipes[:i], p.FavoriteRecipes[i+1:]...)
					break
				}
			}
		}
	case "plan_save":
		a, ok := actions[c.ActionID]
		if !ok || a.Kind != "craft" || c.Count < 1 || c.Count > 100000 {
			return errors.New("请选择制作配方和1至100000轮")
		}
		if p.ProductionPlans == nil {
			p.ProductionPlans = map[string]int{}
		}
		if _, exists := p.ProductionPlans[c.ActionID]; !exists && len(p.ProductionPlans) >= 12 {
			return errors.New("生产清单最多保存12项")
		}
		p.ProductionPlans[c.ActionID] = c.Count
	case "plan_remove":
		if _, ok := p.ProductionPlans[c.ActionID]; !ok {
			return Invalid
		}
		delete(p.ProductionPlans, c.ActionID)
	case "preset_save":
		if len(c.Name) == 0 || len(c.Name) > 48 {
			return Invalid
		}
		if _, exists := p.Presets[c.Name]; len(p.Presets) >= 10 && !exists {
			return errors.New("配装已满，最多保存10套；可使用已有名称覆盖")
		}
		eq := map[string]string{}
		for k, v := range p.Equipped {
			eq[k] = v
		}
		consumables := map[string]string{}
		for slot, itemID := range p.Consumables {
			consumables[slot] = itemID
		}
		p.Presets[c.Name] = Preset{Equipped: eq, Loadout: append([]string{}, p.Loadout...), Passives: append([]string{}, p.Passives...), Branch: p.Branch, Consumables: consumables}
	case "preset_load":
		if busy(p) {
			return Invalid
		}
		v, ok := p.Presets[c.Name]
		if !ok {
			return Invalid
		}
		for _, id := range v.Equipped {
			if gear(p, id) == nil {
				return errors.New("预设装备已不存在")
			}
		}
		p.Equipped = map[string]string{}
		for k, id := range v.Equipped {
			p.Equipped[k] = id
		}
		p.Loadout = append([]string{}, v.Loadout...)
		p.Passives = append([]string{}, v.Passives...)
		p.Branch = v.Branch
		if v.Consumables != nil {
			if p.TeaCharges == nil {
				p.TeaCharges = map[string]int{}
			}
			consumableSlots := []string{"food", "talisman", "potion", "tea_speed", "tea_xp", "tea_yield"}
			consumables := make(map[string]string, len(consumableSlots))
			for _, slot := range consumableSlots {
				if strings.HasPrefix(slot, "tea_") && p.Consumables[slot] != v.Consumables[slot] {
					p.TeaCharges[slot] = 0
				}
				consumables[slot] = v.Consumables[slot]
			}
			p.Consumables = consumables
		}
		pruneLoadout(p)
	default:
		return Invalid
	}
	Refresh(p)
	return nil
}
