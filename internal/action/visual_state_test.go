package action

import (
	"encoding/json"
	"testing"
)

func TestSwingPresentationKindSurvivesReloadAndFollowsTheLatestAttack(t *testing.T) {
	r := fixture()
	Step(r, Input{Skill: true})
	if r.Player.Swing != 9 || r.Player.SwingKind != "skill" {
		t.Fatal("skill swing missing presentation identity", r.Player)
	}
	raw, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	var restored Run
	if err := json.Unmarshal(raw, &restored); err != nil {
		t.Fatal(err)
	}
	if restored.Player.SwingKind != "skill" {
		t.Fatal("reload lost skill presentation")
	}
	Step(&restored, Input{})
	Step(&restored, Input{})
	Step(&restored, Input{Attack: true})
	if restored.Player.SkillCD != 57 || restored.Player.Swing != 6 || restored.Player.SwingKind != "attack" {
		t.Fatal("ordinary swing three steps after skill was mistaken for skill", restored.Player)
	}
	for range 6 {
		Step(&restored, Input{})
	}
	if restored.Player.Swing != 0 || restored.Player.SwingKind != "" {
		t.Fatal("expired swing retained a presentation identity")
	}
}
