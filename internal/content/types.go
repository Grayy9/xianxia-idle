package content

type HerbSite struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Level       int      `json:"level"`
	Description string   `json:"description"`
	Herbs       []string `json:"herbs"`
}
type WoodSite struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Level       int      `json:"level"`
	Description string   `json:"description"`
	Woods       []string `json:"woods"`
}
type MineSite struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Level       int      `json:"level"`
	Description string   `json:"description"`
	Ores        []string `json:"ores"`
}

type HusbandryAnimal struct {
	Name    string `json:"name"`
	Product string `json:"product"`
}
type PastureSite struct {
	ID          string            `json:"id"`
	Name        string            `json:"name"`
	Level       int               `json:"level"`
	Description string            `json:"description"`
	Animals     []HusbandryAnimal `json:"animals"`
}

type Catalog struct {
	Facilities   []Facility           `json:"facilities"`
	TrialVows    []TrialVow           `json:"trial_vows"`
	Trials       []Trial              `json:"trials"`
	Commissions  []Commission         `json:"commissions"`
	Journeys     []Journey            `json:"journeys"`
	PastureSites []PastureSite        `json:"pasture_sites"`
	MineSites    []MineSite           `json:"mine_sites"`
	WoodSites    []WoodSite           `json:"wood_sites"`
	HerbSites    []HerbSite           `json:"herb_sites"`
	Items        map[string]Item      `json:"items"`
	Actions      []Action             `json:"actions"`
	Monsters     map[string]Monster   `json:"monsters"`
	Techniques   map[string]Technique `json:"techniques"`
}
type Item struct {
	Description string  `json:"description,omitempty"`
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Kind        string  `json:"kind"`
	Level       int     `json:"level"`
	Slot        string  `json:"slot"`
	Branch      string  `json:"branch"`
	Element     string  `json:"element"`
	Attack      int     `json:"attack"`
	Magic       int     `json:"magic"`
	Defense     int     `json:"defense"`
	HP          int     `json:"hp"`
	MP          int     `json:"mp"`
	Speed       float64 `json:"speed"`
	Cultivation int64   `json:"cultivation"`
	Effect      string  `json:"effect"`
	Charges     int     `json:"charges"`
	Power       float64 `json:"power"`
}
type Action struct {
	RandomOutputs []string         `json:"random_outputs,omitempty"`
	ID            string           `json:"id"`
	Name          string           `json:"name"`
	Skill         string           `json:"skill"`
	Kind          string           `json:"kind"`
	Level         int              `json:"level"`
	Seconds       int              `json:"seconds"`
	XP            int64            `json:"xp"`
	Inputs        map[string]int64 `json:"inputs"`
	Cost          int64            `json:"cost"`
	Output        string           `json:"output"`
	Min           int              `json:"min"`
	Max           int              `json:"max"`
	Zone          string           `json:"zone"`
	Chance        float64          `json:"chance"`
	Cultivation   int64            `json:"cultivation"`
	BonusItem     string           `json:"bonus_item"`
	BonusEvery    int              `json:"bonus_every"`
}
type Drop struct {
	Item   string  `json:"item"`
	Min    int     `json:"min"`
	Max    int     `json:"max"`
	Chance float64 `json:"chance"`
}
type Monster struct {
	Description  string             `json:"description,omitempty"`
	ID           string             `json:"id"`
	Name         string             `json:"name"`
	Zone         string             `json:"zone"`
	Level        int                `json:"level"`
	Boss         bool               `json:"boss"`
	HP           int                `json:"hp"`
	MP           int                `json:"mp"`
	Physical     int                `json:"physical"`
	Magic        int                `json:"magic"`
	Defense      int                `json:"defense"`
	Accuracy     float64            `json:"accuracy"`
	Evasion      float64            `json:"evasion"`
	Resists      map[string]float64 `json:"resists"`
	AutoElement  string             `json:"auto_element"`
	SkillElement string             `json:"skill_element"`
	AutoName     string             `json:"auto_name"`
	SkillName    string             `json:"skill_name"`
	Effect       string             `json:"effect"`
	AutoPower    float64            `json:"auto_power"`
	SkillPower   float64            `json:"skill_power"`
	SkillMP      int                `json:"skill_mp"`
	XP           int64              `json:"xp"`
	Stones       int64              `json:"stones"`
	Cultivation  int64              `json:"cultivation"`
	Drops        []Drop             `json:"drops"`
}
type Technique struct {
	Description string  `json:"description,omitempty"`
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Branch      string  `json:"branch"`
	Element     string  `json:"element"`
	Level       int     `json:"level"`
	MP          int     `json:"mp"`
	Cooldown    int     `json:"cooldown"`
	Power       float64 `json:"power"`
	Effect      string  `json:"effect"`
	Passive     bool    `json:"passive"`
	Requirement string  `json:"requirement,omitempty"`
}
