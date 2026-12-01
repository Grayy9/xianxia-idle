package action

import (
	"encoding/json"
	"reflect"
	"testing"
	"xianxia-idle/internal/battle"
)

func fixture() *Run {
	return New(Config{ID: "run_1", Seed: 27, Player: battle.Actor{Stats: battle.Stats{HP: 100, MP: 40, Physical: 20, Magic: 20}, CurrentHP: 100, CurrentMP: 40}, Monsters: []Enemy{{Name: "山妖", Stats: battle.Stats{HP: 40, Physical: 12}}, {Name: "山主", Boss: true, Stats: battle.Stats{HP: 100, Physical: 20}}}})
}

func TestMovementGravityAndPlatformLanding(t *testing.T) {
	r := fixture()
	Step(r, Input{Move: 1, Jump: true})
	if r.Player.X <= 120 || r.Player.Y <= 0 {
		t.Fatal("jump did not move", r.Player)
	}
	for range 40 {
		Step(r, Input{})
	}
	if r.Player.Y != 0 || r.Player.VY != 0 {
		t.Fatal("gravity never landed", r.Player)
	}
	r.Player.X, r.Player.Y, r.Player.VY = 420, 150, -80
	for range 20 {
		Step(r, Input{})
	}
	if r.Player.Y != 100 {
		t.Fatal("fell through platform", r.Player)
	}
	for range 500 {
		Step(r, Input{Move: -1})
	}
	if r.Player.X < 24 {
		t.Fatal("escaped room")
	}
}

func TestAttackNeedsFacingRangeAndCooldown(t *testing.T) {
	r := fixture()
	r.Enemies = r.Enemies[:1]
	e := &r.Enemies[0]
	e.X = r.Player.X + 200
	Step(r, Input{Attack: true})
	if e.HP != 40 {
		t.Fatal("out of range attack hit")
	}
	r.Player.AttackCD = 0
	e.X = r.Player.X - 50
	Step(r, Input{Attack: true})
	if e.HP != 40 {
		t.Fatal("attack hit behind player")
	}
	r.Player.AttackCD = 0
	r.Player.Combo = 0 // Isolate facing/range from the third-swing damage bonus.
	Step(r, Input{Move: -1, Attack: true})
	if e.HP != 20 {
		t.Fatal("in range facing attack missed", e)
	}
	Step(r, Input{Attack: true})
	if e.HP != 20 {
		t.Fatal("attack bypassed cooldown")
	}
}

func TestTelegraphJumpAndDashAvoidRealHits(t *testing.T) {
	for _, evade := range []string{"none", "jump", "dash"} {
		t.Run(evade, func(t *testing.T) {
			r := fixture()
			r.Enemies = r.Enemies[:1]
			r.Enemies[0].X = 180
			r.Enemies[0].Windup = 1
			r.Enemies[0].Facing = -1
			in := Input{}
			if evade == "jump" {
				r.Player.Y = 90
			}
			if evade == "dash" {
				in.Dash = true
			}
			Step(r, in)
			if evade == "none" && r.Player.HP != 88 {
				t.Fatal("telegraphed hit did not land", r.Player)
			}
			if evade != "none" && r.Player.HP != 100 {
				t.Fatal("evasion ignored", r.Player)
			}
		})
	}
}

func TestProjectileCollisionAndSkillResource(t *testing.T) {
	r := fixture()
	r.Projectiles = []Projectile{{X: 120, Y: 25, VX: 0, Damage: 9, Life: 10}}
	Step(r, Input{})
	if r.Player.HP != 91 {
		t.Fatal("projectile missed body")
	}
	r.Player.MP = 7
	Step(r, Input{Skill: true})
	if r.Player.SkillCD != 0 || r.Player.MP != 7 {
		t.Fatal("skill used without mana")
	}
	r.Player.MP = 40
	r.Enemies[0].X = 220
	Step(r, Input{Skill: true})
	if r.Player.MP != 32 || r.Enemies[0].HP >= 40 {
		t.Fatal("skill failed", r)
	}
}

func TestFiveRoomsChoicesAndTerminalFreeze(t *testing.T) {
	r := fixture()
	for room := 1; room <= 5; room++ {
		if r.Room != room {
			t.Fatal("wrong room", r.Room)
		}
		for i := range r.Enemies {
			r.Enemies[i].HP = 0
		}
		r.Player.X = 1850
		Step(r, Input{})
		if room < 5 {
			if r.Phase != "choice" || len(r.Offers) != 3 {
				t.Fatal("missing offers", r)
			}
			before := r.Player.Attack
			if err := Choose(r, "forged", "steady"); err == nil {
				t.Fatal("accepted forged blessing")
			}
			choice := r.Offers[0]
			if err := Choose(r, choice, "risk"); err != nil {
				t.Fatal(err)
			}
			if len(r.Blessings) != room || r.Risks != room || r.Player.Attack < before {
				t.Fatal("growth not applied", r)
			}
		} else if r.Phase != "cleared" {
			t.Fatal("no ending", r.Phase)
		}
	}
	b, _ := json.Marshal(r)
	Step(r, Input{Move: 1, Attack: true})
	after, _ := json.Marshal(r)
	if string(b) != string(after) {
		t.Fatal("terminal run advanced")
	}
}

func TestJSONResumeIsDeterministic(t *testing.T) {
	r := fixture()
	for range 35 {
		Step(r, Input{Move: 1, Attack: true})
	}
	b, _ := json.Marshal(r)
	var restored Run
	if err := json.Unmarshal(b, &restored); err != nil {
		t.Fatal(err)
	}
	for range 80 {
		in := Input{Attack: true}
		Step(r, in)
		Step(&restored, in)
	}
	if !reflect.DeepEqual(r, &restored) {
		t.Fatal("restart changed combat")
	}
}

func TestJumpCanActuallyReachTheHigherStonePlatforms(t *testing.T) {
	for _, height := range []float64{100, 120, 140} {
		r := fixture()
		r.Enemies = nil
		r.Platforms = []Platform{{X: 350, W: 230, Y: height}}
		r.Player.X = 420
		Step(r, Input{Jump: true})
		for range 30 {
			Step(r, Input{})
		}
		if r.Player.Y != height || r.Player.VY != 0 {
			t.Fatalf("ground jump cannot reach %.0fpx platform: y=%v", height, r.Player.Y)
		}
	}
}
