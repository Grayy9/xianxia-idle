package action

import (
	"encoding/json"
	"reflect"
	"testing"
)

func bossRun() *Run {
	r := fixture()
	r.Room = 5
	r.Landmark = nil
	r.Platforms = nil
	e := r.Templates[len(r.Templates)-1]
	e.X, e.HP, e.MaxHP, e.Facing = 600, e.Stats.HP, e.Stats.HP, -1
	r.Enemies = []Enemy{e}
	r.Player.X = 540
	return r
}

func TestBossAttackCycleIncludesFullSweepTelegraphAndRecovery(t *testing.T) {
	r := bossRun()
	r.Player.Invulnerable = 1000
	Step(r, Input{})
	for i, want := range []struct {
		windup, cycle int
		sweep         bool
	}{{18, 1, false}, {18, 2, false}, {26, 0, true}, {18, 1, false}} {
		e := &r.Enemies[0]
		if e.Windup != want.windup || e.BossAttacks != want.cycle || e.BossSweep != want.sweep {
			t.Fatalf("attack %d: windup=%d cycle=%d sweep=%v, want %+v", i+1, e.Windup, e.BossAttacks, e.BossSweep, want)
		}
		for range want.windup - 1 {
			Step(r, Input{})
		}
		if e.Windup != 1 || e.Cooldown != 0 {
			t.Fatal("attack resolved before its telegraph elapsed", *e)
		}
		Step(r, Input{})
		if e.Windup != 0 || e.BossSweep || e.Cooldown != 26 {
			t.Fatal("attack did not enter recovery", *e)
		}
		for range 25 {
			Step(r, Input{})
		}
		if e.Windup != 0 || e.Cooldown != 1 {
			t.Fatal("recovery ended early", *e)
		}
		Step(r, Input{})
	}
}

func TestBossSweepForwardRangeAndHeightBoundaries(t *testing.T) {
	for _, tc := range []struct {
		name   string
		dx, y  float64
		sweep  bool
		wantHP int
	}{{"sweep-at-200", -200, 0, true, 80}, {"sweep-at-259", -259, 0, true, 80},
		{"sweep-at-260", -260, 0, true, 100}, {"behind-tolerance", 24, 0, true, 80},
		{"behind-outside", 25, 0, true, 100}, {"below-height", -100, 54, true, 80},
		{"above-height", -100, 55, true, 100}, {"ordinary-reach", -200, 0, false, 100}} {
		t.Run(tc.name, func(t *testing.T) {
			r := bossRun()
			r.Player.X, r.Player.Y, r.Player.VY = 600+tc.dx, tc.y, 60
			r.Enemies[0].Windup, r.Enemies[0].BossSweep = 1, tc.sweep
			Step(r, Input{})
			if r.Player.HP != tc.wantHP {
				t.Fatalf("hp=%d, want %d", r.Player.HP, tc.wantHP)
			}
		})
	}
}

func TestBossSweepRealJumpAndDashAvoidContactInsideItsRange(t *testing.T) {
	for _, evade := range []string{"ground", "jump", "dash"} {
		t.Run(evade, func(t *testing.T) {
			r := bossRun()
			r.Enemies[0].Windup, r.Enemies[0].BossSweep = 2, true
			Step(r, Input{Jump: evade == "jump"})
			Step(r, Input{Dash: evade == "dash"})
			wantHP := 100
			if evade == "ground" {
				wantHP = 80
			}
			if r.Player.X < 340 || r.Player.X > 624 || r.Player.HP != wantHP {
				t.Fatalf("evasion %s: x=%v hp=%d, want hp=%d inside arc", evade, r.Player.X, r.Player.HP, wantHP)
			}
		})
	}
}

func TestBossSweepJSONReloadResolvesOnceAndPauseFreezes(t *testing.T) {
	r := bossRun()
	r.Enemies[0].BossAttacks = 2
	Step(r, Input{})
	for range 10 {
		Step(r, Input{})
	}
	// Outside ordinary reach: losing BossSweep during reload must change the result.
	r.Player.X = r.Enemies[0].X - 200
	raw, _ := json.Marshal(r)
	var restored Run
	if err := json.Unmarshal(raw, &restored); err != nil {
		t.Fatal(err)
	}
	restored.Paused = true
	for range 40 {
		Step(&restored, Input{})
	}
	restored.Paused = false
	for range 20 {
		Step(r, Input{})
		Step(&restored, Input{})
	}
	if !reflect.DeepEqual(r, &restored) || restored.Player.HP != 80 || restored.Enemies[0].BossSweep {
		t.Fatal("reload or pause changed one-time sweep resolution", restored.Player.HP)
	}
}

func TestBossSweepWaitsTheWholeTelegraphBeforeOneHit(t *testing.T) {
	r := bossRun()
	r.Enemies[0].BossAttacks = 2
	Step(r, Input{})
	r.Player.X = r.Enemies[0].X - 200
	for step := 1; step <= 25; step++ {
		Step(r, Input{})
		if r.Player.HP != 100 {
			t.Fatalf("damage during telegraph at step %d: hp=%d", step, r.Player.HP)
		}
	}
	Step(r, Input{})
	if r.Player.HP != 80 {
		t.Fatalf("26th step did not resolve sweep: hp=%d", r.Player.HP)
	}
	for range 25 {
		Step(r, Input{})
		if r.Player.HP != 80 {
			t.Fatal("recovery repeated sweep damage")
		}
	}
}

func TestBossAttackCycleSurvivesReloadBetweenOrdinaryAttacks(t *testing.T) {
	for _, cycle := range []int{1, 2} {
		r := bossRun()
		r.Player.Invulnerable = 1000
		r.Enemies[0].BossAttacks, r.Enemies[0].Cooldown = cycle, 1
		raw, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		var restored Run
		if err := json.Unmarshal(raw, &restored); err != nil {
			t.Fatal(err)
		}
		sawSweep := false
		for step := 0; step < 80; step++ {
			Step(r, Input{})
			Step(&restored, Input{})
			if !reflect.DeepEqual(r, &restored) {
				t.Fatalf("cycle %d reload diverged at step %d", cycle, step)
			}
			if r.Enemies[0].BossSweep {
				sawSweep = true
				break
			}
		}
		if !sawSweep {
			t.Fatalf("cycle %d never reached next sweep", cycle)
		}
	}
}

func TestOrdinaryEnemiesAndLegacyBossWindupKeepOriginalAttack(t *testing.T) {
	r := bossRun()
	r.Enemies[0].Boss = false
	for range 4 {
		r.Enemies[0].Cooldown, r.Enemies[0].Windup = 0, 0
		Step(r, Input{})
		if r.Enemies[0].Windup != 14 || r.Enemies[0].BossSweep || r.Enemies[0].BossAttacks != 0 {
			t.Fatal("ordinary enemy gained a boss cycle")
		}
	}
	r = bossRun()
	r.Enemies[0].Windup = 1
	Step(r, Input{})
	if r.Player.HP != 80 || r.Enemies[0].BossAttacks != 0 || r.Enemies[0].BossSweep {
		t.Fatal("legacy boss windup did not resolve as its ordinary attack")
	}
}
