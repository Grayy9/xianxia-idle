package game

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unicode"
	"xianxia-idle/internal/realm"
)

const actionPeriod = 5 * time.Second
const maxOfflineTicks = 8 * 60 * 60 / 5

var ErrNoPlayer = errors.New("请先创建角色")
var ErrInvalid = errors.New("操作无效")

type PlayerView struct {
	Name          string   `json:"name"`
	XP            int64    `json:"xp"`
	Level         int      `json:"level"`
	HerbXP        int64    `json:"herb_xp"`
	Stones        int64    `json:"stones"`
	Herbs         int64    `json:"herbs"`
	Pills         int64    `json:"pills"`
	Cores         int64    `json:"cores"`
	Activity      string   `json:"activity"`
	SecondsToNext int      `json:"seconds_to_next"`
	Events        []string `json:"events"`
}

type Listing struct {
	ID         string `json:"id"`
	SellerID   string `json:"-"`
	SellerName string `json:"seller_name"`
	Item       string `json:"item"`
	Quantity   int64  `json:"quantity"`
	Price      int64  `json:"price"`
}

type Snapshot struct {
	Player     PlayerView `json:"player"`
	Listings   []Listing  `json:"listings"`
	MyListings []string   `json:"my_listings"`
	ServerTime time.Time  `json:"server_time"`
}

type playerState struct {
	LastOffline   *OfflineSummary `json:"last_offline_summary,omitempty"`
	World         *realm.State    `json:"world,omitempty"`
	Name          string          `json:"name"`
	XP            int64           `json:"xp"`
	HerbXP        int64           `json:"herb_xp"`
	Stones        int64           `json:"stones"`
	Herbs         int64           `json:"herbs"`
	Pills         int64           `json:"pills"`
	Cores         int64           `json:"cores"`
	Activity      string          `json:"activity"`
	LastTick      time.Time       `json:"last_tick"`
	CombatActions int64           `json:"combat_actions"`
	HarvestSeed   string          `json:"harvest_seed,omitempty"`
	HarvestRolls  uint64          `json:"harvest_rolls,omitempty"`
	Events        []string        `json:"events"`
}

type listingState struct {
	ID         string `json:"id"`
	SellerID   string `json:"seller_id"`
	SellerName string `json:"seller_name"`
	Item       string `json:"item"`
	Quantity   int64  `json:"quantity"`
	Price      int64  `json:"price"`
}

type state struct {
	WorldListings map[string]*WorldListing `json:"world_listings,omitempty"`
	Players       map[string]*playerState  `json:"players"`
	Listings      map[string]*listingState `json:"listings"`
}

type Store struct {
	mu    sync.Mutex
	path  string
	now   func() time.Time
	state state
}

func Open(path string, now func() time.Time) (*Store, error) {
	if now == nil {
		now = time.Now
	}
	s := &Store{path: path, now: now, state: state{
		Players: make(map[string]*playerState), Listings: make(map[string]*listingState),
	}}
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err == nil {
		if err := json.Unmarshal(data, &s.state); err != nil {
			return nil, fmt.Errorf("读取存档失败: %w", err)
		}
		if s.state.Players == nil || s.state.Listings == nil {
			return nil, errors.New("存档结构无效")
		}
	}
	for token, p := range s.state.Players {
		if p != nil && p.HarvestSeed == "" {
			p.HarvestSeed = harvestSeed(token)
		}
	}
	return s, nil
}

func randomID(size int) (string, error) {
	bytes := make([]byte, size)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}

func cloneState(from state) state {
	to := state{WorldListings: make(map[string]*WorldListing), Players: make(map[string]*playerState, len(from.Players)), Listings: make(map[string]*listingState, len(from.Listings))}
	for key, player := range from.Players {
		copy := *player
		copy.World = realm.Clone(player.World)
		copy.LastOffline = cloneOfflineSummary(player.LastOffline)
		copy.Events = append([]string(nil), player.Events...)
		to.Players[key] = &copy
	}
	for key, listing := range from.Listings {
		copy := *listing
		to.Listings[key] = &copy
	}
	for k, v := range from.WorldListings {
		c := *v
		if v.Equipment != nil {
			g := *v.Equipment
			c.Equipment = &g
		}
		to.WorldListings[k] = &c
	}
	return to
}

func (s *Store) save(next state) error {
	dir := filepath.Dir(s.path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	data, err := json.Marshal(next)
	if err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, "state-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	if err := file.Chmod(0600); err != nil {
		file.Close()
		return err
	}
	if _, err := file.Write(data); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return replaceStateFile(file.Name(), s.path)
}

func (s *Store) update(fn func(*state) (bool, error)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	next := cloneState(s.state)
	changed, err := fn(&next)
	if err != nil {
		return err
	}
	if !changed {
		return nil
	}
	if err := s.save(next); err != nil {
		return err
	}
	s.state = next
	return nil
}

func validName(name string) bool {
	if name != strings.TrimSpace(name) {
		return false
	}
	count := 0
	for _, char := range name {
		count++
		if !unicode.IsLetter(char) && !unicode.IsDigit(char) {
			return false
		}
	}
	return count >= 2 && count <= 16
}

func (s *Store) CreatePlayer(name string) (string, error) {
	if !validName(name) {
		return "", fmt.Errorf("%w: 昵称需为 2–16 个汉字、字母或数字", ErrInvalid)
	}
	token, err := randomID(32)
	if err != nil {
		return "", err
	}
	err = s.update(func(next *state) (bool, error) {
		for _, existing := range next.Players {
			if strings.EqualFold(existing.Name, name) {
				return false, fmt.Errorf("%w: 昵称已被使用", ErrInvalid)
			}
		}
		next.Players[token] = &playerState{Name: name, HarvestSeed: harvestSeed(token), Stones: 20, LastTick: s.now().UTC(), Events: []string{"踏入仙途，获得 20 灵石"}}
		return true, nil
	})
	return token, err
}

func getPlayer(next *state, token string) (*playerState, error) {
	p := next.Players[token]
	if p == nil {
		return nil, ErrNoPlayer
	}
	return p, nil
}

func event(p *playerState, text string) {
	p.Events = append([]string{text}, p.Events...)
	if len(p.Events) > 5 {
		p.Events = p.Events[:5]
	}
}

func settle(p *playerState, now time.Time) bool {
	if p.World != nil {
		return false
	}
	if p.Activity == "" || !now.After(p.LastTick) {
		return false
	}
	elapsed := now.Sub(p.LastTick)
	ticks := int64(elapsed / actionPeriod)
	if ticks == 0 {
		return false
	}
	if ticks > maxOfflineTicks {
		ticks = maxOfflineTicks
		p.LastTick = now
	} else {
		p.LastTick = p.LastTick.Add(time.Duration(ticks) * actionPeriod)
	}
	switch p.Activity {
	case "herb":
		var herbs int64
		for i := int64(0); i < ticks; i++ {
			herbs += harvestYield(p)
		}
		p.Herbs += herbs
		p.HerbXP += ticks
		event(p, fmt.Sprintf("采药完成 %d 次，获得 %d 灵草（每轮 3～6 件）", ticks, herbs))
	case "meditate":
		p.XP += ticks * 2
		event(p, fmt.Sprintf("打坐完成 %d 次，获得 %d 修为", ticks, ticks*2))
	case "combat":
		p.XP += ticks * 2
		p.Stones += ticks * 2
		old := p.CombatActions
		p.CombatActions += ticks
		p.Cores += p.CombatActions/5 - old/5
		event(p, fmt.Sprintf("秘境历练 %d 次，获得修为与灵石", ticks))
	}
	return true
}

func level(xp int64) int {
	result := 1
	for xp >= int64(result)*100 {
		xp -= int64(result) * 100
		result++
	}
	return result
}

func view(p *playerState, now time.Time) PlayerView {
	seconds := 0
	if p.Activity != "" {
		remaining := actionPeriod - now.Sub(p.LastTick)
		if remaining < 0 {
			remaining = 0
		}
		seconds = int((remaining + time.Second - 1) / time.Second)
	}
	return PlayerView{
		Name: p.Name, XP: p.XP, Level: level(p.XP), HerbXP: p.HerbXP,
		Stones: p.Stones, Herbs: p.Herbs, Pills: p.Pills, Cores: p.Cores,
		Activity: p.Activity, SecondsToNext: seconds,
		Events: append([]string{}, p.Events...),
	}
}

func (s *Store) Snapshot(token string) (Snapshot, error) {
	var result Snapshot
	err := s.update(func(next *state) (bool, error) {
		p, err := getPlayer(next, token)
		if err != nil {
			return false, err
		}
		now := s.now().UTC()
		changed := settle(p, now)
		result = Snapshot{Player: view(p, now), Listings: []Listing{}, MyListings: []string{}, ServerTime: now}
		for _, l := range next.Listings {
			result.Listings = append(result.Listings, Listing{ID: l.ID, SellerName: l.SellerName, Item: l.Item, Quantity: l.Quantity, Price: l.Price})
			if l.SellerID == token {
				result.MyListings = append(result.MyListings, l.ID)
			}
		}
		return changed, nil
	})
	return result, err
}

func (s *Store) SetActivity(token, activity string) error {
	if activity != "herb" && activity != "meditate" && activity != "combat" {
		return ErrInvalid
	}
	return s.update(func(next *state) (bool, error) {
		p, err := getPlayer(next, token)
		if err != nil {
			return false, err
		}
		if p.World != nil {
			return false, fmt.Errorf("%w: 请使用新版修行接口", ErrInvalid)
		}
		now := s.now().UTC()
		changed := settle(p, now)
		if p.Activity == activity {
			return changed, nil
		}
		p.Activity = activity
		p.LastTick = now
		event(p, "开始"+map[string]string{"herb": "采药", "meditate": "打坐", "combat": "秘境历练"}[activity])
		return true, nil
	})
}

func (s *Store) CraftPill(token string) error {
	return s.update(func(next *state) (bool, error) {
		p, err := getPlayer(next, token)
		if err != nil {
			return false, err
		}
		if p.World != nil {
			return false, fmt.Errorf("%w: 请使用新版修行接口", ErrInvalid)
		}
		settle(p, s.now().UTC())
		if p.Herbs < 3 || p.Stones < 2 {
			return false, fmt.Errorf("%w: 需要 3 灵草和 2 灵石", ErrInvalid)
		}
		p.Herbs -= 3
		p.Stones -= 2
		p.Pills++
		event(p, "炼成 1 枚聚气丹")
		return true, nil
	})
}

func (s *Store) UsePill(token string) error {
	return s.update(func(next *state) (bool, error) {
		p, err := getPlayer(next, token)
		if err != nil {
			return false, err
		}
		if p.World != nil {
			return false, fmt.Errorf("%w: 请使用新版修行接口", ErrInvalid)
		}
		settle(p, s.now().UTC())
		if p.Pills < 1 {
			return false, fmt.Errorf("%w: 没有聚气丹", ErrInvalid)
		}
		p.Pills--
		p.XP += 20
		event(p, "服用聚气丹，获得 20 修为")
		return true, nil
	})
}

func inventory(p *playerState, item string) *int64 {
	switch item {
	case "herb":
		return &p.Herbs
	case "pill":
		return &p.Pills
	case "core":
		return &p.Cores
	default:
		return nil
	}
}

func (s *Store) ListItem(token, item string, quantity, price int64) (Listing, error) {
	var result Listing
	if quantity < 1 || quantity > 100000 || price < 1 || price > 100000 ||
		(item != "herb" && item != "pill" && item != "core") {
		return result, ErrInvalid
	}
	id, err := randomID(8)
	if err != nil {
		return result, err
	}
	err = s.update(func(next *state) (bool, error) {
		p, err := getPlayer(next, token)
		if err != nil {
			return false, err
		}
		if p.World != nil {
			return false, fmt.Errorf("%w: 请使用新版修行接口", ErrInvalid)
		}
		settle(p, s.now().UTC())
		stock := inventory(p, item)
		if *stock < quantity {
			return false, fmt.Errorf("%w: 库存不足", ErrInvalid)
		}
		*stock -= quantity
		l := &listingState{ID: id, SellerID: token, SellerName: p.Name, Item: item, Quantity: quantity, Price: price}
		next.Listings[id] = l
		result = Listing{ID: id, SellerName: p.Name, Item: item, Quantity: quantity, Price: price}
		event(p, "已挂单出售物品")
		return true, nil
	})
	return result, err
}

func (s *Store) Buy(token, listingID string, quantity int64) error {
	if quantity < 1 || quantity > 100000 {
		return ErrInvalid
	}
	return s.update(func(next *state) (bool, error) {
		buyer, err := getPlayer(next, token)
		if err != nil {
			return false, err
		}
		if buyer.World != nil {
			return false, fmt.Errorf("%w: 请使用新版修行接口", ErrInvalid)
		}
		listing := next.Listings[listingID]
		if listing == nil || quantity > listing.Quantity || listing.SellerID == token {
			return false, ErrInvalid
		}
		cost := quantity * listing.Price
		if buyer.Stones < cost {
			return false, fmt.Errorf("%w: 灵石不足", ErrInvalid)
		}
		seller := next.Players[listing.SellerID]
		if seller == nil {
			return false, errors.New("挂单卖家不存在")
		}
		buyer.Stones -= cost
		*inventory(buyer, listing.Item) += quantity
		seller.Stones += cost
		listing.Quantity -= quantity
		if listing.Quantity == 0 {
			delete(next.Listings, listingID)
		}
		event(buyer, "市场购买成功")
		event(seller, "市场出售成功，获得灵石")
		return true, nil
	})
}

func (s *Store) Cancel(token, listingID string) error {
	return s.update(func(next *state) (bool, error) {
		p, err := getPlayer(next, token)
		if err != nil {
			return false, err
		}
		if p.World != nil {
			return false, fmt.Errorf("%w: 请使用新版修行接口", ErrInvalid)
		}
		listing := next.Listings[listingID]
		if listing == nil || listing.SellerID != token {
			return false, ErrInvalid
		}
		*inventory(p, listing.Item) += listing.Quantity
		delete(next.Listings, listingID)
		event(p, "已撤销挂单，物品返还背包")
		return true, nil
	})
}
