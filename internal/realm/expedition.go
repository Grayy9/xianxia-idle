package realm

import (
	"errors"
	"fmt"
	"math"
	"time"
	"xianxia-idle/internal/action"
	"xianxia-idle/internal/battle"
)

type Expedition struct {
	Run       *action.Run `json:"run"`
	LastInput time.Time   `json:"last_input"`
}

func ExpeditionActive(p *State) bool {
	return p.Expedition != nil && action.Active(p.Expedition.Run)
}
func commandExpedition(p *State, c Cmd, now time.Time) error {
	if c.Type == "expedition_start" {
		return startExpedition(p, c.Level, now)
	}
	if p.Expedition == nil || p.Expedition.Run == nil {
		return errors.New("尚未进入山海行")
	}
	e := p.Expedition
	r := e.Run
	if c.Type == "expedition_input" {
		in := c.ActionInput
		if in == nil || in.RunID != r.ID || in.Seq <= r.Seq || in.Seq > math.MaxInt64-1 || in.Steps < 1 || in.Steps > 5 || in.Move < -1 || in.Move > 1 {
			return errors.New("战斗输入已过期或无效，请同步本局")
		}
		if r.Paused || r.Phase != "fighting" {
			return errors.New("本局已暂停或正在等待选择")
		}
		elapsed := min(int64(250), now.Sub(e.LastInput).Milliseconds())
		if elapsed < int64(in.Steps*action.StepMS) {
			return errors.New("战斗输入过快，请等待下一帧")
		}
		for i := 0; i < in.Steps; i++ {
			step := *in
			if i > 0 {
				step.Jump = false
				step.Dash = false
				step.Skill = false
				step.Interact = false
			}
			action.Step(r, step)
		}
		r.Seq = in.Seq
		e.LastInput = now.Add(-time.Duration(elapsed-int64(in.Steps*action.StepMS)) * time.Millisecond)
		return settleExpedition(p)
	}
	if c.RunID != r.ID {
		return errors.New("本局已变化，请刷新后操作")
	}
	switch c.Type {
	case "expedition_pause", "expedition_resume":
		if !ExpeditionActive(p) {
			return errors.New("本局已经结束")
		}
		r.Paused = c.Type == "expedition_pause"
		e.LastInput = now
	case "expedition_choose":
		if c.Room != r.Room {
			return errors.New("岔路已经变化，请重新选择")
		}
		if err := action.Choose(r, c.Blessing, c.Route); err != nil {
			return err
		}
		e.LastInput = now
	case "expedition_encounter":
		if c.Room != r.Room {
			return errors.New("境地已变化，请查看当前奇遇")
		}
		if err := action.ResolveEncounter(r, c.EncounterID, c.OptionID); err != nil {
			return err
		}
		e.LastInput = now
	case "expedition_leave":
		if !ExpeditionActive(p) {
			return errors.New("本局已经结束")
		}
		r.Phase = "abandoned"
		return settleExpedition(p)
	default:
		return Invalid
	}
	return nil
}
func startExpedition(p *State, level int, now time.Time) error {
	if ExpeditionActive(p) {
		return errors.New("请先完成或退出当前山海行")
	}
	if p.Current != nil || len(p.Queue) > 0 {
		return errors.New("请先停止当前行动并清空队列，再出发")
	}
	index := -1
	for i, v := range []int{1, 10, 20, 35, 50, 65, 80} {
		if level == v {
			index = i
		}
	}
	if index < 0 {
		return Invalid
	}
	Refresh(p)
	if p.HP <= 0 {
		return errors.New("气血不足，请先在营地恢复")
	}
	if p.Serial == math.MaxUint64 {
		return errors.New("角色序号已达上限")
	}
	v := stats(p)
	a := battle.Actor{Stats: v, CurrentHP: p.HP, CurrentMP: p.MP, Auto: battle.Attack{Name: "普通攻击", Power: 1, Element: "physical"}}
	if g := gear(p, p.Equipped["weapon"]); g != nil {
		a.Auto.Element = normalizeElement(Catalog.Items[g.ItemID].Element)
	}
	for _, id := range p.Loadout {
		t := Catalog.Techniques[id]
		if !compatible(p, t) {
			continue
		}
		a.Attacks = append(a.Attacks, battle.Attack{ID: id, Name: t.Name, Power: t.Power, MP: t.MP, Cooldown: t.Cooldown, Element: normalizeElement(t.Element), Effect: normalize(t.Effect)})
	}
	enemies := []action.Enemy{}
	for i := 1; i <= 5; i++ {
		id := fmt.Sprintf("monster_%d_%d", level, i)
		if i == 5 {
			id = fmt.Sprintf("boss_%d", level)
		}
		m, ok := Catalog.Monsters[id]
		if !ok {
			return errors.New("该区域怪物尚未就绪")
		}
		enemies = append(enemies, action.Enemy{ID: id, Name: m.Name, Boss: m.Boss, Ranged: i == 2 || i == 4, Stats: battle.Stats{HP: m.HP, MP: m.MP, Physical: float64(m.Physical), Magic: float64(m.Magic), Defense: float64(m.Defense), Resists: m.Resists}})
	}
	p.Serial++
	r := action.New(action.Config{ID: fmt.Sprintf("run_%d", p.Serial), Level: level, Seed: uint64(p.roll(1<<30) + 1), Player: a, Monsters: enemies})
	r.RewardStones = []int64{10, 25, 50, 100, 200, 400, 800}[index]
	r.RewardCultivation = []int64{5, 20, 60, 160, 400, 1000, 2400}[index]
	p.Expedition = &Expedition{Run: r, LastInput: now}
	log(p, fmt.Sprintf("进入山海行 · %d阶，五境一途", level))
	return nil
}
func settleExpedition(p *State) error {
	r := p.Expedition.Run
	if r.Settled || action.Active(r) {
		return nil
	}
	if r.Phase == "cleared" {
		stones := r.RewardStones * (100 + int64(r.Risks)*20) / 100
		if p.Stones > math.MaxInt64-stones || p.Cultivation > math.MaxInt64-r.RewardCultivation || p.ExpeditionClears == math.MaxInt64 {
			return errors.New("奖励资源已达上限，请先消耗后继续")
		}
		p.Stones += stones
		p.Cultivation += r.RewardCultivation
		p.ExpeditionClears++
		r.RewardStones = stones
		log(p, fmt.Sprintf("山海行通关：%d阶，灵石%d，修为%d", r.Level, stones, r.RewardCultivation))
	} else if r.Phase == "defeated" {
		if p.Deaths < math.MaxInt {
			p.Deaths++
		}
		log(p, "山海行战败，回营整备后可再战")
	} else {
		log(p, "离开山海行，本局祝福随风散去")
	}
	r.Settled = true
	return nil
}
