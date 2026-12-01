package game

import (
	"fmt"
	"math/big"
	"os"
	"sort"
	"time"
	"xianxia-idle/internal/realm"
)

type WorldListing struct {
	ID         string           `json:"id"`
	SellerID   string           `json:"seller_id,omitempty"`
	SellerName string           `json:"seller_name"`
	ItemID     string           `json:"item_id"`
	Quantity   int64            `json:"quantity"`
	Price      int64            `json:"price"`
	Equipment  *realm.Equipment `json:"equipment"`
	Mine       bool             `json:"mine"`
}
type OfflineSummary struct {
	TrialClears int               `json:"trial_clears"`
	StartedAt   time.Time         `json:"started_at"`
	EndedAt     time.Time         `json:"ended_at"`
	Equipment   []realm.Equipment `json:"equipment"`
	Stones      int64             `json:"stones"`
	Cultivation int64             `json:"cultivation"`
	Phase       string            `json:"phase"`
	Seconds     int64             `json:"seconds"`
	Items       map[string]int64  `json:"items"`
	XP          map[string]string `json:"xp"`
	Wins        int               `json:"wins"`
	Deaths      int               `json:"deaths"`
	Reason      string            `json:"reason"`
}
type WorldView struct {
	Homestead   realm.HomesteadView            `json:"homestead"`
	Trials      map[string]realm.TrialStatus   `json:"trials"`
	Commissions realm.CommissionView           `json:"commissions"`
	Journeys    map[string]realm.JourneyStatus `json:"journeys"`
	LastOffline *OfflineSummary                `json:"last_offline_summary,omitempty"`
	Player      *realm.State                   `json:"player"`
	Events      []string                       `json:"events"`
	Listings    []WorldListing                 `json:"listings"`
	ServerTime  time.Time                      `json:"server_time"`
	Offline     OfflineSummary                 `json:"offline_summary"`
}

func cloneOfflineSummary(in *OfflineSummary) *OfflineSummary {
	if in == nil {
		return nil
	}
	out := *in
	out.Equipment = append([]realm.Equipment{}, in.Equipment...)
	out.Items = map[string]int64{}
	for k, v := range in.Items {
		out.Items[k] = v
	}
	out.XP = map[string]string{}
	for k, v := range in.XP {
		out.XP[k] = v
	}
	return &out
}
func (s *Store) migrate(next *state, now time.Time) error {
	if next.WorldListings == nil {
		next.WorldListings = map[string]*WorldListing{}
	}
	need := false
	for _, p := range next.Players {
		if p.World == nil {
			need = true
		}
	}
	if !need {
		return nil
	}
	if _, err := os.Stat(s.path + ".pre-world.bak"); os.IsNotExist(err) {
		if b, err := os.ReadFile(s.path); err == nil {
			if err = os.WriteFile(s.path+".pre-world.bak", b, 0600); err != nil {
				return err
			}
		}
	}
	for _, p := range next.Players {
		if p.World != nil {
			continue
		}
		settle(p, now)
		w := realm.New(p.Name, p.HarvestSeed, now)
		w.Stones = p.Stones
		w.Cultivation = p.XP
		w.Inventory["herb"] = p.Herbs
		w.Inventory["pill"] = p.Pills
		w.Inventory["core"] = p.Cores
		w.Skills["herb"] = realm.Progress(fmt.Sprint(p.HerbXP))
		p.World = w
		p.Activity = ""
		p.LastTick = now
	}
	for id, l := range next.Listings {
		next.WorldListings[id] = &WorldListing{ID: id, SellerID: l.SellerID, SellerName: l.SellerName, ItemID: l.Item, Quantity: l.Quantity, Price: l.Price}
		delete(next.Listings, id)
	}
	return nil
}
func worldView(next *state, token string, now time.Time, offline OfflineSummary) WorldView {
	p := next.Players[token].World
	v := WorldView{Player: realm.Public(p), Events: append([]string{}, p.Events...), Listings: []WorldListing{}, ServerTime: now, Offline: offline, LastOffline: cloneOfflineSummary(next.Players[token].LastOffline)}
	v.Journeys = realm.JourneyStatuses(p)
	v.Commissions = realm.CommissionStatuses(p)
	v.Trials = realm.TrialStatuses(p)
	v.Homestead = realm.HomesteadStatuses(p)
	for _, l := range next.WorldListings {
		c := *l
		c.Mine = c.SellerID == token
		c.SellerID = ""
		v.Listings = append(v.Listings, c)
	}
	sort.Slice(v.Listings, func(i, j int) bool { return v.Listings[i].ID < v.Listings[j].ID })
	return v
}
func advanceWorld(p *realm.State, now time.Time) OfflineSummary {
	o := OfflineSummary{Items: map[string]int64{}, XP: map[string]string{}, Equipment: []realm.Equipment{}, Phase: "idle", StartedAt: p.Last, EndedAt: now}
	beforeStones, beforeCultivation := p.Stones, p.Cultivation
	beforeDeaths := p.Deaths
	beforeTrials := map[string]int64{}
	for id, r := range p.Trials {
		beforeTrials[id] = r.Clears
	}
	gearIDs := map[string]bool{}
	for _, g := range p.Equipment {
		gearIDs[g.ID] = true
	}
	if now.Sub(p.Last) > 30*time.Second {
		o.Seconds = min(28800, int64(now.Sub(p.Last).Seconds()))
	}
	before := map[string]int64{}
	for k, v := range p.Inventory {
		before[k] = v
	}
	beforeXP := map[string]string{}
	for k, v := range p.Skills {
		beforeXP[k] = v.XP
	}
	for k, v := range p.Dimensions {
		beforeXP["dimension:"+k] = v.XP
	}
	for k, v := range p.Branches {
		beforeXP["branch:"+k] = v.XP
	}
	wins := 0
	for _, n := range p.WinProgress {
		wins += n
	}
	realm.Advance(p, now)
	for k, n := range p.Inventory {
		if n != before[k] {
			o.Items[k] = n - before[k]
		}
	}
	for _, n := range p.WinProgress {
		o.Wins += n
	}
	o.Wins -= wins
	o.Deaths = p.Deaths - beforeDeaths
	for id, r := range p.Trials {
		if r.Clears > beforeTrials[id] {
			o.TrialClears += int(r.Clears - beforeTrials[id])
		}
	}
	afterXP := map[string]string{}
	for k, v := range p.Skills {
		afterXP[k] = v.XP
	}
	for k, v := range p.Dimensions {
		afterXP["dimension:"+k] = v.XP
	}
	for k, v := range p.Branches {
		afterXP["branch:"+k] = v.XP
	}
	for k, xp := range afterXP {
		after, _ := new(big.Int).SetString(xp, 10)
		before, _ := new(big.Int).SetString(beforeXP[k], 10)
		o.XP[k] = new(big.Int).Sub(after, before).String()
	}
	o.Stones = p.Stones - beforeStones
	o.Cultivation = p.Cultivation - beforeCultivation
	for _, g := range p.Equipment {
		if !gearIDs[g.ID] {
			o.Equipment = append(o.Equipment, g)
		}
	}
	if p.Current != nil {
		o.Phase = p.Current.Phase
		o.Reason = p.Current.BlockedReason
	}
	return o
}
func (s *Store) World(token string) (WorldView, error) {
	var v WorldView
	err := s.update(func(next *state) (bool, error) {
		p, err := getPlayer(next, token)
		if err != nil {
			return false, err
		}
		now := s.now().UTC()
		if err = s.migrate(next, now); err != nil {
			return false, err
		}
		o := advanceWorld(p.World, now)
		if o.Seconds > 0 {
			p.LastOffline = cloneOfflineSummary(&o)
		}
		v = worldView(next, token, now, o)
		return true, nil
	})
	return v, err
}
func (s *Store) WorldCommand(token string, c realm.Cmd) (WorldView, error) {
	var v WorldView
	err := s.update(func(next *state) (bool, error) {
		p, err := getPlayer(next, token)
		if err != nil {
			return false, err
		}
		now := s.now().UTC()
		if err = s.migrate(next, now); err != nil {
			return false, err
		}
		w := p.World
		o := advanceWorld(w, now)
		if o.Seconds > 0 {
			p.LastOffline = cloneOfflineSummary(&o)
		}
		if c.Type == "list" || c.Type == "buy" || c.Type == "cancel" {
			if realm.ExpeditionActive(w) {
				return false, fmt.Errorf("%w: 山海行进行中，请先结束本局再交易", ErrInvalid)
			}
			err = worldMarket(next, token, c)
		} else {
			err = realm.Command(w, c, now)
		}
		if err != nil {
			return false, fmt.Errorf("%w: %v", ErrInvalid, err)
		}
		v = worldView(next, token, now, o)
		return true, nil
	})
	return v, err
}
func worldMarket(next *state, token string, c realm.Cmd) error {
	p := next.Players[token].World
	switch c.Type {
	case "list":
		if c.Price < 1 || c.Price > 100000 || c.Quantity < 1 || c.Quantity > 100000 {
			return ErrInvalid
		}
		id, err := randomID(8)
		if err != nil {
			return err
		}
		l := &WorldListing{ID: id, SellerID: token, SellerName: p.Name, ItemID: c.ItemID, Quantity: c.Quantity, Price: c.Price}
		if c.TargetID != "" {
			if c.Quantity != 1 {
				return ErrInvalid
			}
			for _, v := range p.Equipped {
				if v == c.TargetID {
					return fmt.Errorf("装备中，不能出售")
				}
			}
			if p.Current != nil && p.Current.TargetID == c.TargetID {
				return fmt.Errorf("装备正被祭炼")
			}
			idx := -1
			for i, g := range p.Equipment {
				if g.ID == c.TargetID {
					idx = i
					gg := g
					l.Equipment = &gg
					l.ItemID = g.ItemID
					break
				}
			}
			if idx < 0 {
				return ErrInvalid
			}
			p.Equipment = append(p.Equipment[:idx], p.Equipment[idx+1:]...)
		} else {
			if _, ok := realm.Catalog.Items[c.ItemID]; !ok || p.Inventory[c.ItemID] < c.Quantity {
				return fmt.Errorf("库存不足")
			}
			p.Inventory[c.ItemID] -= c.Quantity
		}
		next.WorldListings[id] = l
	case "buy", "cancel":
		l := next.WorldListings[c.ListingID]
		if l == nil {
			return ErrInvalid
		}
		if c.Type == "cancel" {
			if l.SellerID != token {
				return ErrInvalid
			}
			if l.Equipment != nil {
				p.Equipment = append(p.Equipment, *l.Equipment)
			} else {
				p.Inventory[l.ItemID] += l.Quantity
			}
			delete(next.WorldListings, l.ID)
			return nil
		}
		if l.SellerID == token || c.Quantity < 1 || c.Quantity > l.Quantity || c.Quantity > 100000 {
			return ErrInvalid
		}
		cost := l.Price * c.Quantity
		if p.Stones < cost {
			return fmt.Errorf("灵石不足")
		}
		seller := next.Players[l.SellerID]
		if seller == nil || seller.World == nil {
			return ErrInvalid
		}
		p.Stones -= cost
		seller.World.Stones += cost
		if l.Equipment != nil {
			if c.Quantity != 1 {
				return ErrInvalid
			}
			g := *l.Equipment
			p.Serial++
			g.ID = fmt.Sprintf("eq_%d", p.Serial)
			p.Equipment = append(p.Equipment, g)
		} else {
			p.Inventory[l.ItemID] += c.Quantity
		}
		l.Quantity -= c.Quantity
		if l.Quantity == 0 {
			delete(next.WorldListings, l.ID)
		}
	}
	return nil
}
