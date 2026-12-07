package adventure

import (
	"bytes"
	"encoding/json"
	"maps"
	"os"
	"strings"
	"testing"

	data "github.com/Silenem/AI-Dungeon-Master/backend/DataBase"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/domain"
	"github.com/Silenem/AI-Dungeon-Master/backend/internal/game"
)

func TestWorldFrameTracksCurrentSceneWithoutRevealingClues(t *testing.T) {
	first, err := os.ReadFile("../../DataBase/migrations/000004_scenarios.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile("../../DataBase/migrations/000005_aspen_world.up.sql")
	if err != nil {
		t.Fatal(err)
	}
	var base, patch map[string]json.RawMessage
	if err := json.Unmarshal(bytes.Split(first, []byte("$aspen$"))[1], &base); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(bytes.Split(second, []byte("$world$"))[1], &patch); err != nil {
		t.Fatal(err)
	}
	maps.Copy(base, patch)
	definition, err := json.Marshal(base)
	if err != nil {
		t.Fatal(err)
	}
	story, err := Load(&domain.Scenario{Definition: definition})
	if err != nil {
		t.Fatal(err)
	}
	id, snapshot := startTestStory(t, story, data.ClassMystic)
	world := func() WorldFrame {
		state, err := game.LoadState(id, snapshot)
		if err != nil {
			t.Fatal(err)
		}
		return story.PromptWorld(snapshot, state)
	}
	for _, action := range []string{"go_square", "go_well"} {
		snapshot, _ = runAction(t, story, id, snapshot, action, nil)
	}
	before := world()
	if len(before.Clues) != 0 || strings.Contains(strings.Join(before.Objects, ""), "Клим") ||
		len(before.NPCs) != 1 || !strings.Contains(before.NPCs[0], "Тина") {
		t.Fatalf("the frame leaked an unseen clue or actor: %+v", before)
	}
	for _, action := range []string{"inspect_well", "go_square", "go_gurda", "show_evidence", "take_clapper", "go_square"} {
		snapshot, _ = runAction(t, story, id, snapshot, action, nil)
	}
	after := world()
	if len(after.NPCs) != 0 || !strings.Contains(strings.Join(after.Objects, " "), "Кладовая у дома Гурды открыта") ||
		!strings.Contains(after.Hero, "язык колокола у героя") || len(after.Clues) != 2 {
		t.Fatalf("the frame omitted or contradicted current world facts: %+v", after)
	}
}
