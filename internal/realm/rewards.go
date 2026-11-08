package realm

// RoundResult is the authoritative reward of one completed action/encounter.
// Costs are reserved before the round, so they are never presented as rewards.
type RoundResult struct {
	ActionID    string            `json:"action_id"`
	Outcome     string            `json:"outcome"`
	Items       map[string]int64  `json:"items"`
	XP          map[string]string `json:"xp"`
	Stones      int64             `json:"stones"`
	Cultivation int64             `json:"cultivation"`
}
type rewardSnapshot struct {
	items               map[string]int64
	xp                  map[string]string
	stones, cultivation int64
}

func captureReward(p *State) rewardSnapshot {
	b := rewardSnapshot{map[string]int64{}, map[string]string{}, p.Stones, p.Cultivation}
	for id, n := range p.Inventory {
		b.items[id] = n
	}
	for _, e := range p.Equipment {
		b.items[e.ItemID]++
	}
	for id, t := range p.Skills {
		b.xp[id] = t.XP
	}
	for id, t := range p.Dimensions {
		b.xp["dimension:"+id] = t.XP
	}
	for id, t := range p.Branches {
		b.xp["branch:"+id] = t.XP
	}
	return b
}
func recordReward(p *State, actionID, outcome string, b rewardSnapshot) {
	a := captureReward(p)
	r := RoundResult{ActionID: actionID, Outcome: outcome, Items: map[string]int64{}, XP: map[string]string{}, Stones: a.stones - b.stones, Cultivation: a.cultivation - b.cultivation}
	for id, n := range a.items {
		if n > b.items[id] {
			r.Items[id] = n - b.items[id]
		}
	}
	for id, x := range a.xp {
		n := number(x)
		n.Sub(n, number(b.xp[id]))
		if n.Sign() > 0 {
			r.XP[id] = n.String()
		}
	}
	p.RoundResults = append([]RoundResult{r}, p.RoundResults...)
	if len(p.RoundResults) > 8 {
		p.RoundResults = p.RoundResults[:8]
	}
}
